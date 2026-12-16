package apidoc

import (
	"context"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

/// Agent:::TestServeListener host generated docs until cancellation
func TestServeListener(t *testing.T) {
	root := t.TempDir()
	writeTestFiles(t, root, map[string]string{
		"index.html": "<!doctype html><title>docs</title><p>hello docs</p>",
		"style.css":  "body{color:red}",
	})
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- serveListener(ctx, listener, root, io.Discard)
	}()
	response, err := http.Get("http://" + listener.Addr().String() + "/")
	if err != nil {
		cancel()
		t.Fatalf("GET docs: %v", err)
	}
	body, err := io.ReadAll(response.Body)
	response.Body.Close()
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusOK || !strings.Contains(string(body), "hello docs") {
		cancel()
		t.Fatalf("unexpected response: %d %q", response.StatusCode, body)
	}
	response, err = http.Get("http://" + listener.Addr().String() + "/style.css")
	if err != nil {
		cancel()
		t.Fatalf("GET style.css: %v", err)
	}
	_, _ = io.Copy(io.Discard, response.Body)
	response.Body.Close()
	if response.StatusCode != http.StatusOK {
		cancel()
		t.Fatalf("style status = %d", response.StatusCode)
	}
	missing, err := http.Get("http://" + listener.Addr().String() + "/missing")
	if err != nil {
		cancel()
		t.Fatalf("GET missing: %v", err)
	}
	_, _ = io.Copy(io.Discard, missing.Body)
	missing.Body.Close()
	if missing.StatusCode != http.StatusNotFound {
		cancel()
		t.Fatalf("missing status = %d", missing.StatusCode)
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatalf("serveListener returned %v", err)
	}
}

/// Agent:::TestServingLine make terminal links clickable with OSC 8
func TestServingLine(t *testing.T) {
	const url = "http://127.0.0.1:3080/"
	if got := servingLine(url, false); got != "serving API docs at "+url {
		t.Fatalf("plain line = %q", got)
	}
	want := "serving API docs at \x1b]8;;" + url + "\x1b\\" + url + "\x1b]8;;\x1b\\"
	if got := servingLine(url, true); got != want {
		t.Fatalf("clickable line = %q, want %q", got, want)
	}
}

/// Agent:::TestListenForDocsIncrementsOccupiedPort skip occupied ports
func TestListenForDocsIncrementsOccupiedPort(t *testing.T) {
	occupied, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer occupied.Close()
	_, portText, err := net.SplitHostPort(occupied.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		t.Fatal(err)
	}
	if port >= 65535 {
		t.Skip("no higher port available")
	}
	listener, err := listenForDocs(occupied.Addr().String())
	if err != nil {
		t.Fatalf("listenForDocs: %v", err)
	}
	defer listener.Close()
	actualPort := listener.Addr().(*net.TCPAddr).Port
	if actualPort <= port {
		t.Fatalf("incremented port = %d, want greater than occupied port %d", actualPort, port)
	}
}

/// Agent:::TestServeHTTPServesGeneratedDirectory serve through the public helper
func TestServeHTTPServesGeneratedDirectory(t *testing.T) {
	root := t.TempDir()
	content := []byte("<!doctype html><p>hello</p>")
	if err := os.WriteFile(filepath.Join(root, "index.html"), content, 0o644); err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- Serve(ctx, address, root, io.Discard)
	}()
	var response *http.Response
	for attempt := 0; attempt < 50; attempt++ {
		response, err = http.Get("http://" + address + "/")
		if err == nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err != nil {
		cancel()
		t.Fatalf("GET docs: %v", err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusOK {
		cancel()
		t.Fatalf("status = %d", response.StatusCode)
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatalf("Serve returned %v", err)
	}
}
