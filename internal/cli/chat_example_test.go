package cli

import (
	"bufio"
	"bytes"
	"fmt"
	"net"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type chatTestClient struct {
	connection net.Conn
	reader     *bufio.Reader
}

/// Agent:::newChatTestClient connect a test client to the chat room
func newChatTestClient(t *testing.T, address string) *chatTestClient {
	t.Helper()
	connection, err := net.DialTimeout("tcp", address, 3*time.Second)
	if err != nil {
		t.Fatalf("dial %s: %v", address, err)
	}
	t.Cleanup(func() { _ = connection.Close() })
	return &chatTestClient{connection: connection, reader: bufio.NewReader(connection)}
}

/// Agent:::send write one raw line to the chat server
func (client *chatTestClient) send(t *testing.T, line string) {
	t.Helper()
	if err := client.connection.SetWriteDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := client.connection.Write([]byte(line + "\n")); err != nil {
		t.Fatalf("write %q: %v", line, err)
	}
}

/// Agent:::readLine read one line from the chat server
func (client *chatTestClient) readLine(t *testing.T) string {
	t.Helper()
	if err := client.connection.SetReadDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	line, err := client.reader.ReadString('\n')
	if err != nil {
		t.Fatalf("read line: %v", err)
	}
	return strings.TrimSuffix(line, "\n")
}

/// Agent:::TestChatRoomExample run invite validation and UTF-8 chat end to end
func TestChatRoomExample(t *testing.T) {
	t.Setenv("GOCACHE", filepath.Join(t.TempDir(), "gocache"))
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	root := copyChatRoomProject(t, repoRoot)
	address := freeLoopbackAddress(t)
	_, port, err := net.SplitHostPort(address)
	if err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(t.TempDir(), "fgo-chat")
	code, stdout, stderr := runCli(t, "build", "-o", binary)
	if code != 0 {
		t.Fatalf("fgo build exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	var serverOutput bytes.Buffer
	server := exec.Command(binary, "serve", port, "secret")
	server.Dir = root
	server.Stdout = &serverOutput
	server.Stderr = &serverOutput
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	stopped := false
	stop := func() {
		if stopped {
			return
		}
		_ = server.Process.Kill()
		_ = server.Wait()
		stopped = true
	}
	defer stop()
	deadline := time.Now().Add(10 * time.Second)
	for {
		connection, dialErr := net.DialTimeout("tcp", address, 200*time.Millisecond)
		if dialErr == nil {
			_ = connection.Close()
			break
		}
		if time.Now().After(deadline) {
			stop()
			t.Fatalf("chat server did not start: %v\noutput:\n%s", dialErr, serverOutput.String())
		}
		time.Sleep(50 * time.Millisecond)
	}

	wrong := newChatTestClient(t, address)
	wrong.send(t, "JOIN wrong alice")
	if got := wrong.readLine(t); got != "ERR invalid invite code" {
		t.Fatalf("wrong invite response = %q", got)
	}

	badName := newChatTestClient(t, address)
	badName.send(t, "JOIN secret "+string([]byte{0xff}))
	if got := badName.readLine(t); got != "ERR invalid name" {
		t.Fatalf("invalid UTF-8 name response = %q", got)
	}

	alice := newChatTestClient(t, address)
	alice.send(t, "JOIN secret alice")
	if got := alice.readLine(t); got != "OK joined as alice" {
		t.Fatalf("alice join response = %q", got)
	}
	if got := alice.readLine(t); got != "[alice] joined" {
		t.Fatalf("alice join broadcast = %q", got)
	}

	bob := newChatTestClient(t, address)
	bob.send(t, "JOIN secret \u5c0f\u660e")
	if got := bob.readLine(t); got != "OK joined as \u5c0f\u660e" {
		t.Fatalf("bob join response = %q", got)
	}
	if got := bob.readLine(t); got != "[\u5c0f\u660e] joined" {
		t.Fatalf("bob join broadcast = %q", got)
	}
	if got := alice.readLine(t); got != "[\u5c0f\u660e] joined" {
		t.Fatalf("alice sees bob join = %q", got)
	}

	duplicate := newChatTestClient(t, address)
	duplicate.send(t, "JOIN secret alice")
	if got := duplicate.readLine(t); got != "ERR name already taken" {
		t.Fatalf("duplicate name response = %q", got)
	}

	alice.send(t, "\u4f60\u597d\uff0c\u4e16\u754c\uff01")
	wantAliceMessage := "[alice] \u4f60\u597d\uff0c\u4e16\u754c\uff01"
	if got := alice.readLine(t); got != wantAliceMessage {
		t.Fatalf("alice own message = %q", got)
	}
	if got := bob.readLine(t); got != wantAliceMessage {
		t.Fatalf("bob sees alice message = %q", got)
	}
	bob.send(t, "\u3053\u3093\u306b\u3061\u306f")
	wantBobMessage := "[\u5c0f\u660e] \u3053\u3093\u306b\u3061\u306f"
	if got := alice.readLine(t); got != wantBobMessage {
		t.Fatalf("alice sees bob message = %q", got)
	}
	if got := bob.readLine(t); got != wantBobMessage {
		t.Fatalf("bob own message = %q", got)
	}

	_ = alice.connection.Close()
	if got := bob.readLine(t); got != "[alice] left" {
		t.Fatalf("bob sees alice leave = %q", got)
	}
	_ = bob.connection.Close()

	client := exec.Command(binary, "join", address, "secret", "carol")
	client.Dir = root
	stdin, err := client.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdoutPipe, err := client.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	var clientErr bytes.Buffer
	client.Stderr = &clientErr
	if err := client.Start(); err != nil {
		t.Fatal(err)
	}
	lines := make(chan string, 16)
	go func() {
		scanner := bufio.NewScanner(stdoutPipe)
		for scanner.Scan() {
			lines <- scanner.Text()
		}
		close(lines)
	}()
	if _, err := fmt.Fprintln(stdin, "hello from cli"); err != nil {
		t.Fatal(err)
	}
	wantLines := []string{"OK joined as carol", "[carol] joined", "[carol] hello from cli"}
	lineDeadline := time.After(5 * time.Second)
	for _, want := range wantLines {
		for {
			select {
			case got, ok := <-lines:
				if !ok {
					t.Fatalf("client stdout closed before %q; stderr:\n%s", want, clientErr.String())
				}
				if got == want {
					goto nextWant
				}
			case <-lineDeadline:
				_ = client.Process.Kill()
				t.Fatalf("client did not print %q; stderr:\n%s", want, clientErr.String())
			}
		}
	nextWant:
	}
	if _, err := fmt.Fprintln(stdin, "/quit"); err != nil {
		t.Fatal(err)
	}
	if err := stdin.Close(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- client.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("chat client exited with error: %v\nstderr:\n%s", err, clientErr.String())
		}
	case <-time.After(5 * time.Second):
		_ = client.Process.Kill()
		t.Fatal("chat client did not exit after /quit")
	}
	stop()
	if !strings.Contains(serverOutput.String(), "chat server listening on 0.0.0.0:"+port) {
		t.Fatalf("unexpected server output:\n%s", serverOutput.String())
	}
}
