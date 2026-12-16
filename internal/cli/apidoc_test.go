package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

/// Agent:::TestAPIDocEndToEnd generate API docs for a standalone project
func TestAPIDocEndToEnd(t *testing.T) {
	root := withTempProject(t, map[string]string{
		"go.mod":                       "module example.com/apidoccli\n\ngo 1.27\n",
		".fgo/itsmygo/strings.itsmygo": "ToUpper = Uppercase\n",
	})
	code, stdout, stderr := runCli(t, "apidoc", ".")
	if code != 0 {
		t.Fatalf("apidoc exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "generated API docs for 25 packages") {
		t.Fatalf("unexpected apidoc output:\n%s", stdout)
	}
	for _, notice := range []string{"请勿直接分发", "The Go Authors", "BSD-3-Clause"} {
		if !strings.Contains(stdout, notice) {
			t.Fatalf("apidoc output does not contain %q:\n%s", notice, stdout)
		}
	}
	index, err := os.ReadFile(filepath.Join(root, ".fgo", "docs", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(index), "packages/strings.html") || !strings.Contains(string(index), "packages/net/http.html") {
		t.Fatalf("index does not list package pages:\n%s", index)
	}
	page, err := os.ReadFile(filepath.Join(root, ".fgo", "docs", "packages", "strings.html"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(page)
	for _, expected := range []string{
		"<code>Uppercase</code>",
		".fgo/itsmygo/strings.itsmygo:1",
		"Go 官方文档",
		"同名声明（重载）",
	} {
		if !strings.Contains(text, expected) {
			t.Errorf("strings page does not contain %q", expected)
		}
	}
	if _, err := os.Stat(filepath.Join(root, ".fgo", "docs", "style.css")); err != nil {
		t.Fatal(err)
	}
	code, _, stderr = runCli(t, "apidoc", "not-a-project")
	if code == 0 || !strings.Contains(stderr, "usage: fgo apidoc [.] [--host [addr]]") {
		t.Fatalf("apidoc accepted an invalid argument: code=%d stderr=%s", code, stderr)
	}
}

/// Agent:::TestAPIDocEnglishLanguage use project language in generated docs
func TestAPIDocEnglishLanguage(t *testing.T) {
	root := withTempProject(t, map[string]string{
		"go.mod":                       "module example.com/apidocen\n\ngo 1.27\n",
		"fgo.json":                     "{\"mode\":\"pure\",\"userLanguage\":\"en\"}\n",
		".fgo/itsmygo/strings.itsmygo": "ToUpper = Uppercase\n",
	})
	code, stdout, stderr := runCli(t, "apidoc", ".")
	if code != 0 {
		t.Fatalf("apidoc exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "Do not redistribute the .fgo/docs output directly") {
		t.Fatalf("English apidoc notice is missing:\n%s", stdout)
	}
	index, err := os.ReadFile(filepath.Join(root, ".fgo", "docs", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(index), "FGO API Docs") || !strings.Contains(string(index), "Source note:") {
		t.Fatalf("English apidoc index is not localized:\n%s", index)
	}
	if !strings.Contains(string(index), `href="https://fgo.vot.moe/en/"`) {
		t.Fatalf("English apidoc index does not link to English docs:\n%s", index)
	}
	page, err := os.ReadFile(filepath.Join(root, ".fgo", "docs", "packages", "strings.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(page), "Package documentation") || strings.Contains(string(page), "包文档") {
		t.Fatalf("English apidoc package page is not localized:\n%s", page)
	}
}

/// Agent:::TestParseAPIDocArgs accept project marker and host options
func TestParseAPIDocArgs(t *testing.T) {
	cases := []struct {
		name     string
		args     []string
		wantHost bool
		wantAddr string
		wantErr  bool
	}{
		{"default", nil, false, defaultAPIDocHost, false},
		{"dot", []string{"."}, false, defaultAPIDocHost, false},
		{"host", []string{".", "--host"}, true, defaultAPIDocHost, false},
		{"host-before-dot", []string{"--host", "."}, true, defaultAPIDocHost, false},
		{"host-space-address", []string{"--host", "127.0.0.1:9000", "."}, true, "127.0.0.1:9000", false},
		{"host-equals", []string{".", "--host=:0"}, true, ":0", false},
		{"empty-equals", []string{"--host="}, true, "", true},
		{"unknown", []string{"other"}, false, "", true},
		{"duplicate-dot", []string{".", "."}, false, "", true},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			parsed, err := parseAPIDocArgs(testCase.args)
			if testCase.wantErr {
				if err == nil {
					t.Fatal("expected an argument error")
				}
				return
			}
			if err != nil {
				t.Fatalf("parseAPIDocArgs: %v", err)
			}
			if parsed.host != testCase.wantHost || parsed.hostAddr != testCase.wantAddr {
				t.Fatalf("parsed = %+v, want host=%v addr=%q", parsed, testCase.wantHost, testCase.wantAddr)
			}
		})
	}
}
