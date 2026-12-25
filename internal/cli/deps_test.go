package cli

import (
	"archive/zip"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

/// Agent:::runCliWithStdin run the CLI with supplied standard input
func runCliWithStdin(t *testing.T, input string, args ...string) (int, string, string) {
	t.Helper()
	file, err := os.CreateTemp(t.TempDir(), "stdin-")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.WriteString(input); err != nil {
		t.Fatal(err)
	}
	if _, err := file.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	original := os.Stdin
	os.Stdin = file
	defer func() {
		os.Stdin = original
		_ = file.Close()
	}()
	return runCli(t, args...)
}

/// Agent:::writeTestModuleProxy create a local file module proxy
func writeTestModuleProxy(t *testing.T, root, modulePath, version string) {
	t.Helper()
	versionDir := filepath.Join(root, filepath.FromSlash(modulePath), "@v")
	if err := os.MkdirAll(versionDir, 0o755); err != nil {
		t.Fatal(err)
	}
	modText := "module " + modulePath + "\n\ngo 1.21\n"
	files := map[string]string{
		"list":            version + "\n",
		version + ".info": `{"Version":"` + version + `","Time":"2024-01-01T00:00:00Z"}`,
		version + ".mod":  modText,
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(versionDir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	archive, err := os.Create(filepath.Join(versionDir, version+".zip"))
	if err != nil {
		t.Fatal(err)
	}
	writer := zip.NewWriter(archive)
	prefix := modulePath + "@" + version + "/"
	entries := map[string]string{
		"go.mod": modText,
		"dep.go": "package dep\n\nconst Value = 42\n",
	}
	for name, content := range entries {
		entry, err := writer.Create(prefix + name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
}

/// Agent:::TestMissingDependenciesPromptDecline list and abort without installing
func TestMissingDependenciesPromptDecline(t *testing.T) {
	root := withTempProject(t, map[string]string{
		"go.mod": "module example.com/missingdeps\n\ngo 1.27\n",
		"main.fgo": `package main

import {
	@"example.com/alpha",
	@"github.com/charmbracelet/bubbletea" as Tea,
}

function main() {
	_ = alpha.Value
	_ = Tea.NewProgram
}
`,
	})
	code, stdout, stderr := runCliWithStdin(t, "n\n", "run", ".")
	if code == 0 {
		t.Fatal("run succeeded without installing missing dependencies")
	}
	for _, expected := range []string{
		"missing dependencies:",
		"example.com/alpha",
		"github.com/charmbracelet/bubbletea",
		"[y/N]",
	} {
		if !strings.Contains(stdout, expected) {
			t.Errorf("stdout missing %q:\n%s", expected, stdout)
		}
	}
	if !strings.Contains(stderr, "go get example.com/alpha@latest github.com/charmbracelet/bubbletea@latest") {
		t.Fatalf("stderr missing install hint:\n%s", stderr)
	}
	goMod, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(goMod), "example.com/alpha") || strings.Contains(string(goMod), "bubbletea") {
		t.Fatalf("declined install changed go.mod:\n%s", goMod)
	}
}

/// Agent:::TestMissingDependenciesPromptInstallOnce install and avoid later prompts
func TestMissingDependenciesPromptInstallOnce(t *testing.T) {
	proxyRoot := t.TempDir()
	const modulePath = "example.com/dep"
	writeTestModuleProxy(t, proxyRoot, modulePath, "v0.1.0")
	withTempProject(t, map[string]string{
		"go.mod": "module example.com/installonce\n\ngo 1.27\n",
		"main.fgo": `package main

import {
	@"example.com/dep",
}

function main() {
	_ = dep.Value
}
`,
	})
	proxyURL := "file://" + filepath.ToSlash(proxyRoot)
	if runtime.GOOS == "windows" {
		proxyURL = "file:///" + filepath.ToSlash(proxyRoot)
	}
	t.Setenv("GOPROXY", proxyURL)
	t.Setenv("GOSUMDB", "off")
	modCache := filepath.Join(t.TempDir(), "modcache")
	t.Setenv("GOMODCACHE", modCache)
	t.Cleanup(func() {
		_ = filepath.WalkDir(modCache, func(path string, entry os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if entry.IsDir() {
				_ = os.Chmod(path, 0o755)
			} else {
				_ = os.Chmod(path, 0o644)
			}
			return nil
		})
	})
	code, stdout, stderr := runCliWithStdin(t, "y\n", "run", ".")
	if code != 0 {
		t.Fatalf("first fgo run exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "missing dependencies:") || !strings.Contains(stdout, modulePath) || !strings.Contains(stdout, "[y/N]") {
		t.Fatalf("first run did not prompt for dependency:\n%s", stdout)
	}
	goMod, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(goMod), modulePath) {
		t.Fatalf("go get did not add dependency to go.mod:\n%s", goMod)
	}
	code, stdout, stderr = runCliWithStdin(t, "", "run", ".")
	if code != 0 {
		t.Fatalf("second fgo run exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if strings.Contains(stdout, "missing dependencies:") {
		t.Fatalf("second run prompted again:\n%s", stdout)
	}
}

/// Agent:::TestLocalReplacementDoesNotPrompt skip dependencies replaced locally
func TestLocalReplacementDoesNotPrompt(t *testing.T) {
	withTempProject(t, map[string]string{
		"go.mod": "module example.com/localapp\n\ngo 1.27\n\nrequire example.com/local v0.0.0\n\nreplace example.com/local => ./local\n",
		"main.fgo": `package main

import {
	@"example.com/local",
}

function main() {
	_ = local.Value
}
`,
		"local/go.mod":   "module example.com/local\n\ngo 1.27\n",
		"local/local.go": "package local\n\nconst Value = 1\n",
	})
	code, stdout, stderr := runCliWithStdin(t, "", "run", ".")
	if code != 0 {
		t.Fatalf("fgo run exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if strings.Contains(stdout, "missing dependencies:") {
		t.Fatalf("local replacement prompted for install:\n%s", stdout)
	}
}
