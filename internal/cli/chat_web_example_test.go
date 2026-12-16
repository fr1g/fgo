package cli

import (
	"bufio"
	"bytes"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type chatWebClient struct {
	connection net.Conn
	reader     *bufio.Reader
}

/// Agent:::buildChatWebProject build one chat web subproject
func buildChatWebProject(t *testing.T, root, binary string) {
	t.Helper()
	previous, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(previous) }()
	code, stdout, stderr := runCli(t, "build", "-o", binary)
	if code != 0 {
		t.Fatalf("fgo build exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
}

/// Agent:::waitForHTTP wait until an HTTP endpoint responds
func waitForHTTP(t *testing.T, client *http.Client, url string, output *bytes.Buffer) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		response, err := client.Get(url)
		if err == nil {
			_, _ = io.Copy(io.Discard, response.Body)
			_ = response.Body.Close()
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("endpoint %s did not respond: %v\noutput:\n%s", url, err, output.String())
		}
		time.Sleep(50 * time.Millisecond)
	}
}

/// Agent:::postChatWebJSON send a JSON POST request to the backend
func postChatWebJSON(t *testing.T, client *http.Client, url, token, body string) (int, map[string]string, http.Header) {
	t.Helper()
	request, err := http.NewRequest(http.MethodPost, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/json")
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := client.Do(request)
	if err != nil {
		t.Fatalf("POST %s: %v", url, err)
	}
	defer response.Body.Close()
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	decoded := map[string]string{}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &decoded); err != nil {
			t.Fatalf("decode %s response %q: %v", url, raw, err)
		}
	}
	return response.StatusCode, decoded, response.Header
}

/// Agent:::dialChatWebSocket open a raw WebSocket client to the backend
func dialChatWebSocket(t *testing.T, address, token, room string) *chatWebClient {
	t.Helper()
	connection, err := net.DialTimeout("tcp", address, 3*time.Second)
	if err != nil {
		t.Fatalf("dial websocket: %v", err)
	}
	t.Cleanup(func() { _ = connection.Close() })
	keyBytes := []byte("fgo-test-websocket-01")
	key := base64.StdEncoding.EncodeToString(keyBytes)
	request := fmt.Sprintf("GET /ws?token=%s&room=%s HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\n\r\n", token, room, address, key)
	if err := connection.SetWriteDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := connection.Write([]byte(request)); err != nil {
		t.Fatalf("write handshake: %v", err)
	}
	reader := bufio.NewReader(connection)
	statusLine, err := reader.ReadString('\n')
	if err != nil {
		t.Fatalf("read status line: %v", err)
	}
	if !strings.Contains(statusLine, "101 Switching Protocols") {
		t.Fatalf("unexpected websocket status: %q", statusLine)
	}
	accept := ""
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			t.Fatalf("read handshake headers: %v", err)
		}
		if line == "\r\n" {
			break
		}
		if strings.HasPrefix(strings.ToLower(line), "sec-websocket-accept:") {
			accept = strings.TrimSpace(strings.SplitN(line, ":", 2)[1])
		}
	}
	sum := sha1.Sum([]byte(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	if want := base64.StdEncoding.EncodeToString(sum[:]); accept != want {
		t.Fatalf("Sec-WebSocket-Accept = %q, want %q", accept, want)
	}
	return &chatWebClient{connection: connection, reader: reader}
}

/// Agent:::sendText send a masked client text WebSocket frame
func (client *chatWebClient) sendText(t *testing.T, text string) {
	t.Helper()
	payload := []byte(text)
	if len(payload) >= 126 {
		t.Fatalf("test frame too large: %d", len(payload))
	}
	mask := [4]byte{0x11, 0x22, 0x33, 0x44}
	frame := []byte{0x81, 0x80 | byte(len(payload))}
	frame = append(frame, mask[:]...)
	for index, value := range payload {
		frame = append(frame, value^mask[index%4])
	}
	if err := client.connection.SetWriteDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := client.connection.Write(frame); err != nil {
		t.Fatalf("write text frame: %v", err)
	}
}

/// Agent:::readText read an unmasked server text WebSocket frame
func (client *chatWebClient) readText(t *testing.T) string {
	t.Helper()
	if err := client.connection.SetReadDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	first, err := client.reader.ReadByte()
	if err != nil {
		t.Fatalf("read frame first byte: %v", err)
	}
	second, err := client.reader.ReadByte()
	if err != nil {
		t.Fatalf("read frame second byte: %v", err)
	}
	if first&0x0F != 0x1 {
		t.Fatalf("unexpected opcode: %d", first&0x0F)
	}
	length := int(second & 0x7F)
	if length == 126 {
		extended := make([]byte, 2)
		if _, err := io.ReadFull(client.reader, extended); err != nil {
			t.Fatal(err)
		}
		length = int(extended[0])<<8 | int(extended[1])
	} else if length == 127 {
		t.Fatal("unexpected 64-bit frame length")
	}
	payload := make([]byte, length)
	if _, err := io.ReadFull(client.reader, payload); err != nil {
		t.Fatal(err)
	}
	return string(payload)
}

/// Agent:::TestChatWebExample run REST auth join and WebSocket chat with page server
func TestChatWebExample(t *testing.T) {
	t.Setenv("GOCACHE", filepath.Join(t.TempDir(), "gocache"))
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	backendRoot := copyProjectFrom(t, filepath.Join(repoRoot, "example", "chat-web", "backend"))
	webRoot := copyProjectFrom(t, filepath.Join(repoRoot, "example", "chat-web", "web"))
	backendBinary := filepath.Join(t.TempDir(), "backend")
	webBinary := filepath.Join(t.TempDir(), "web")
	buildChatWebProject(t, backendRoot, backendBinary)
	buildChatWebProject(t, webRoot, webBinary)

	backendAddress := freeLoopbackAddress(t)
	_, backendPort, err := net.SplitHostPort(backendAddress)
	if err != nil {
		t.Fatal(err)
	}
	webAddress := freeLoopbackAddress(t)
	_, webPort, err := net.SplitHostPort(webAddress)
	if err != nil {
		t.Fatal(err)
	}

	var backendOutput bytes.Buffer
	backend := exec.Command(backendBinary, backendPort, "secret")
	backend.Dir = backendRoot
	backend.Stdout = &backendOutput
	backend.Stderr = &backendOutput
	if err := backend.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = backend.Process.Kill()
		_ = backend.Wait()
	}()
	var webOutput bytes.Buffer
	web := exec.Command(webBinary, webPort)
	web.Dir = webRoot
	web.Stdout = &webOutput
	web.Stderr = &webOutput
	if err := web.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = web.Process.Kill()
		_ = web.Wait()
	}()

	httpClient := &http.Client{Timeout: 3 * time.Second}
	waitForHTTP(t, httpClient, "http://"+webAddress+"/", &webOutput)
	waitForHTTP(t, httpClient, "http://"+backendAddress+"/api/login", &backendOutput)

	pageResponse, err := httpClient.Get("http://" + webAddress + "/")
	if err != nil {
		t.Fatal(err)
	}
	pageBody, err := io.ReadAll(pageResponse.Body)
	_ = pageResponse.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(pageBody), "FGO Web Chat") || !strings.Contains(string(pageBody), `id="server"`) {
		t.Fatalf("index page missing title or server address input:\n%s", pageBody)
	}
	scriptResponse, err := httpClient.Get("http://" + webAddress + "/app.js")
	if err != nil {
		t.Fatal(err)
	}
	scriptBody, err := io.ReadAll(scriptResponse.Body)
	_ = scriptResponse.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(scriptBody), "/api/login") || !strings.Contains(string(scriptBody), "/ws?token=") || !strings.Contains(string(scriptBody), "normalizeAPIBase") {
		t.Fatalf("frontend script missing REST, WebSocket, or server address handling:\n%s", scriptBody)
	}
	if strings.Contains(string(scriptBody), ":9000") {
		t.Fatalf("frontend script still hardcodes port 9000:\n%s", scriptBody)
	}

	loginURL := "http://" + backendAddress + "/api/login"
	joinURL := "http://" + backendAddress + "/api/join"
	status, body, headers := postChatWebJSON(t, httpClient, loginURL, "", `{"invite":"wrong","name":"alice"}`)
	if status != http.StatusUnauthorized || body["error"] != "invalid invite code" {
		t.Fatalf("wrong invite response = %d %v", status, body)
	}
	if headers.Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("missing CORS header: %v", headers)
	}
	status, _, _ = postChatWebJSON(t, httpClient, joinURL, "", `{"room":"lobby"}`)
	if status != http.StatusUnauthorized {
		t.Fatalf("join without token status = %d", status)
	}
	status, body, _ = postChatWebJSON(t, httpClient, loginURL, "", `{"invite":"secret","name":"alice"}`)
	if status != http.StatusOK || body["token"] == "" || body["name"] != "alice" {
		t.Fatalf("login response = %d %v", status, body)
	}
	aliceToken := body["token"]
	status, body, _ = postChatWebJSON(t, httpClient, joinURL, aliceToken, `{"room":"lobby"}`)
	if status != http.StatusOK || body["room"] != "lobby" {
		t.Fatalf("join response = %d %v", status, body)
	}
	status, body, _ = postChatWebJSON(t, httpClient, loginURL, "", `{"invite":"secret","name":"\u5c0f\u660e"}`)
	if status != http.StatusOK || body["token"] == "" {
		t.Fatalf("second login response = %d %v", status, body)
	}
	bobToken := body["token"]
	status, body, _ = postChatWebJSON(t, httpClient, joinURL, bobToken, `{"room":"lobby"}`)
	if status != http.StatusOK || body["name"] != "\u5c0f\u660e" {
		t.Fatalf("second join response = %d %v", status, body)
	}

	alice := dialChatWebSocket(t, backendAddress, aliceToken, "lobby")
	if got := alice.readText(t); got != "OK alice joined lobby" {
		t.Fatalf("alice websocket welcome = %q", got)
	}
	if got := alice.readText(t); got != "[alice] joined" {
		t.Fatalf("alice join broadcast = %q", got)
	}
	bob := dialChatWebSocket(t, backendAddress, bobToken, "lobby")
	if got := bob.readText(t); got != "OK \u5c0f\u660e joined lobby" {
		t.Fatalf("bob websocket welcome = %q", got)
	}
	if got := bob.readText(t); got != "[\u5c0f\u660e] joined" {
		t.Fatalf("bob join broadcast = %q", got)
	}
	if got := alice.readText(t); got != "[\u5c0f\u660e] joined" {
		t.Fatalf("alice sees bob join = %q", got)
	}
	alice.sendText(t, "\u4f60\u597d\uff0cWebSocket\uff01")
	wantMessage := "[alice] \u4f60\u597d\uff0cWebSocket\uff01"
	if got := alice.readText(t); got != wantMessage {
		t.Fatalf("alice websocket message = %q", got)
	}
	if got := bob.readText(t); got != wantMessage {
		t.Fatalf("bob sees alice message = %q", got)
	}
	bob.sendText(t, "\u3053\u3093\u306b\u3061\u306f")
	wantBobMessage := "[\u5c0f\u660e] \u3053\u3093\u306b\u3061\u306f"
	if got := alice.readText(t); got != wantBobMessage {
		t.Fatalf("alice sees bob message = %q", got)
	}
	if got := bob.readText(t); got != wantBobMessage {
		t.Fatalf("bob websocket message = %q", got)
	}
	_ = alice.connection.Close()
	if got := bob.readText(t); got != "[alice] left" {
		t.Fatalf("bob sees alice leave = %q", got)
	}
	_ = bob.connection.Close()
}
