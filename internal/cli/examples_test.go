package cli

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type exampleCase struct {
	name       string
	stdin      string
	wantOutput string
}

type serverCheck struct {
	path     string
	status   int
	contains string
}

type serverCase struct {
	name       string
	checks     []serverCheck
	wantOutput []string
}

/// Agent:::TestDocStartupExamples verify generated Go and behavior for every FGO example
func TestDocStartupExamples(t *testing.T) {
	t.Setenv("GOCACHE", filepath.Join(t.TempDir(), "gocache"))
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	cases := []exampleCase{
		{name: "01-hello-world", wantOutput: "Hello, FGO!\n"},
		{name: "02-standard-input", stdin: "Ada\n", wantOutput: "请输入你的名字：Hello, Ada!\n"},
		{name: "02-standard-input-scan", stdin: "Ada\n", wantOutput: "读取了 1 项： Ada\n"},
		{name: "03-functions", stdin: "Ada\n", wantOutput: "请输入你的名字：Hello, Ada!\n"},
		{name: "04-site-config", wantOutput: "站点地址：localhost:8080\n站点目录：web\n"},
		{name: "05-check-config", wantOutput: "正在提供目录 web：http://localhost:8080/\n"},
		{name: "06-http-server"},
		{name: "07-web-page"},
		{name: "08-final-server"},
	}
	known := make(map[string]bool, len(cases))
	for _, testCase := range cases {
		known[testCase.name] = true
	}
	matches, err := filepath.Glob(filepath.Join(repoRoot, "example", "doc-startup", "*", "main.fgo"))
	if err != nil {
		t.Fatal(err)
	}
	for _, match := range matches {
		name := filepath.Base(filepath.Dir(match))
		if !known[name] {
			t.Errorf("example %s is not covered by TestDocStartupExamples", name)
		}
	}
	goldenRoot := filepath.Join(repoRoot, "internal", "cli", "testdata", "examples")
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			root := copyExampleProject(t, repoRoot, testCase.name)
			code, stdout, stderr := runCli(t, "transpile")
			if code != 0 {
				t.Fatalf("fgo transpile exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
			}
			generated, err := os.ReadFile(filepath.Join(root, ".gengo", "main_fgo.go"))
			if err != nil {
				t.Fatal(err)
			}
			want, err := os.ReadFile(filepath.Join(goldenRoot, testCase.name, "main_fgo.go"))
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(generated, want) {
				t.Fatalf("generated Go mismatch for %s\ngot:\n%s\nwant:\n%s", testCase.name, generated, want)
			}
			checkExampleWrappers(t, root, testCase.name)
			checkExampleStaticFiles(t, root, testCase.name)
			if testCase.wantOutput == "" {
				return
			}
			withStdin(t, testCase.stdin)
			code, stdout, stderr = runCli(t, "run", ".")
			if code != 0 {
				t.Fatalf("fgo run exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
			}
			if stdout != testCase.wantOutput {
				t.Fatalf("stdout = %q, want %q", stdout, testCase.wantOutput)
			}
		})
	}
}

/// Agent:::TestDocStartupServers serve every server example and check HTTP responses
func TestDocStartupServers(t *testing.T) {
	t.Setenv("GOCACHE", filepath.Join(t.TempDir(), "gocache"))
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	cases := []serverCase{
		{
			name: "06-http-server",
			checks: []serverCheck{
				{path: "/", status: http.StatusOK, contains: "Hello, FGO!"},
				{path: "/app.js", status: http.StatusNotFound},
			},
		},
		{
			name: "07-web-page",
			checks: []serverCheck{
				{path: "/", status: http.StatusOK, contains: "@tailwindcss/browser@4"},
				{path: "/app.js", status: http.StatusOK, contains: "greet-button"},
				{path: "/style.css", status: http.StatusNotFound},
			},
		},
		{
			name: "08-final-server",
			checks: []serverCheck{
				{path: "/", status: http.StatusOK, contains: "@tailwindcss/browser@4"},
				{path: "/app.js", status: http.StatusOK, contains: "greet-button"},
				{path: "/style.css", status: http.StatusNotFound},
			},
			wantOutput: []string{"/index.html", "/app.js"},
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			root := copyExampleProject(t, repoRoot, testCase.name)
			address := freeLoopbackAddress(t)
			mainPath := filepath.Join(root, "main.fgo")
			source, err := os.ReadFile(mainPath)
			if err != nil {
				t.Fatal(err)
			}
			updated := strings.ReplaceAll(string(source), `"localhost:8080"`, `"`+address+`"`)
			if updated == string(source) {
				t.Fatal("example server address was not found in main.fgo")
			}
			if err := os.WriteFile(mainPath, []byte(updated), 0o644); err != nil {
				t.Fatal(err)
			}
			binary := filepath.Join(t.TempDir(), "server")
			code, stdout, stderr := runCli(t, "build", "-o", binary)
			if code != 0 {
				t.Fatalf("fgo build exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
			}
			var output bytes.Buffer
			command := exec.Command(binary)
			command.Dir = root
			command.Stdout = &output
			command.Stderr = &output
			if err := command.Start(); err != nil {
				t.Fatal(err)
			}
			stopped := false
			stop := func() {
				if stopped {
					return
				}
				_ = command.Process.Kill()
				_ = command.Wait()
				stopped = true
			}
			defer stop()
			baseURL := "http://" + address
			client := &http.Client{Timeout: 2 * time.Second}
			deadline := time.Now().Add(15 * time.Second)
			for {
				response, err := client.Get(baseURL + "/")
				if err == nil {
					_, _ = io.Copy(io.Discard, response.Body)
					_ = response.Body.Close()
					break
				}
				if time.Now().After(deadline) {
					stop()
					t.Fatalf("server did not start: %v\noutput:\n%s", err, output.String())
				}
				time.Sleep(50 * time.Millisecond)
			}
			for _, check := range testCase.checks {
				response, err := client.Get(baseURL + check.path)
				if err != nil {
					t.Fatalf("GET %s: %v", check.path, err)
				}
				body, readErr := io.ReadAll(response.Body)
				_ = response.Body.Close()
				if readErr != nil {
					t.Fatalf("read %s: %v", check.path, readErr)
				}
				if response.StatusCode != check.status {
					t.Fatalf("GET %s status = %d, want %d", check.path, response.StatusCode, check.status)
				}
				if check.contains != "" && !strings.Contains(string(body), check.contains) {
					t.Fatalf("GET %s body does not contain %q:\n%s", check.path, check.contains, body)
				}
			}
			stop()
			serverOutput := output.String()
			wants := append([]string{"正在提供目录 web：http://" + address + "/"}, testCase.wantOutput...)
			for _, want := range wants {
				if !strings.Contains(serverOutput, want) {
					t.Errorf("server output does not contain %q:\n%s", want, serverOutput)
				}
			}
		})
	}
}

/// Agent:::copyExampleProject copy one example into a temporary module
func copyExampleProject(t *testing.T, repoRoot, name string) string {
	t.Helper()
	return copyProjectFrom(t, filepath.Join(repoRoot, "example", "doc-startup", name))
}

/// Agent:::copyChatRoomProject copy the chat room example into a temporary module
func copyChatRoomProject(t *testing.T, repoRoot string) string {
	t.Helper()
	return copyProjectFrom(t, filepath.Join(repoRoot, "example", "chat-room"))
}

/// Agent:::copyProjectFrom copy one example directory into a temporary module
func copyProjectFrom(t *testing.T, source string) string {
	t.Helper()
	isolateHome(t)
	target := t.TempDir()
	err := filepath.WalkDir(source, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relative, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		if relative == "." {
			return nil
		}
		if entry.IsDir() {
			if entry.Name() == ".gengo" {
				return filepath.SkipDir
			}
			return os.MkdirAll(filepath.Join(target, relative), 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if relative == "go.mod" {
			moduleLine := ""
			for _, line := range strings.Split(string(data), "\n") {
				trimmed := strings.TrimSpace(line)
				if strings.HasPrefix(trimmed, "module ") {
					moduleLine = trimmed
					break
				}
			}
			if moduleLine == "" {
				return fmt.Errorf("%s has no module declaration", path)
			}
			data = []byte(moduleLine + "\n\ngo 1.24\n")
		}
		return os.WriteFile(filepath.Join(target, relative), data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	previous, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(target); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(previous) })
	return target
}

/// Agent:::checkExampleWrappers verify generated itsmygo wrapper exports
func checkExampleWrappers(t *testing.T, root, name string) {
	t.Helper()
	formatWrapper := filepath.Join(root, ".gengo", "fgo_std", "fmt", "wrap.go")
	checkFileContains(t, formatWrapper, "var PrintLine = src.Println")
	switch name {
	case "02-standard-input-scan":
		checkFileContains(t, formatWrapper, "var Scan = src.Scan")
	case "06-http-server", "07-web-page", "08-final-server":
		httpWrapper := filepath.Join(root, ".gengo", "fgo_std", "net", "http", "wrap.go")
		checkFileContains(t, httpWrapper,
			"type Directory = src.Dir",
			"var ServeFiles = src.FileServer",
			"var Listen = src.ListenAndServe",
		)
	}
}

/// Agent:::checkExampleStaticFiles verify copied web asset contents
func checkExampleStaticFiles(t *testing.T, root, name string) {
	t.Helper()
	switch name {
	case "06-http-server":
		checkFileContains(t, filepath.Join(root, ".gengo", "web", "index.html"), "Hello, FGO!")
	case "07-web-page", "08-final-server":
		checkFileContains(t, filepath.Join(root, ".gengo", "web", "index.html"), "@tailwindcss/browser@4")
		checkFileContains(t, filepath.Join(root, ".gengo", "web", "app.js"), "greet-button")
		if _, err := os.Stat(filepath.Join(root, ".gengo", "web", "style.css")); !os.IsNotExist(err) {
			t.Errorf("unexpected generated web/style.css: %v", err)
		}
	}
}

/// Agent:::checkFileContains assert that a generated file contains expected text
func checkFileContains(t *testing.T, path string, fragments ...string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, fragment := range fragments {
		if !strings.Contains(text, fragment) {
			t.Errorf("%s does not contain %q:\n%s", path, fragment, text)
		}
	}
}

/// Agent:::freeLoopbackAddress reserve and return a free loopback address
func freeLoopbackAddress(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	return address
}
