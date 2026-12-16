package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

/// Agent:::TestRunNestedProjectTarget run a standalone module from its parent directory
func TestRunNestedProjectTarget(t *testing.T) {
	isolateHome(t)
	t.Setenv("GOCACHE", filepath.Join(t.TempDir(), "gocache"))
	parent := t.TempDir()
	child := filepath.Join(parent, "backend")
	if err := os.MkdirAll(filepath.Join(parent, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(parent, "docs", "broken.fgo"), []byte("this is not valid fgo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(child, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(child, "go.mod"), []byte("module example.com/nested\n\ngo 1.24\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(child, "fgo.json"), []byte("{\"mode\":\"wild\",\"userLanguage\":\"chs\"}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	source := `package main

import {
    Format,
    OS,
}

function main() {
    let cwd, getErr = OS.GetWorkingDirectory()
    if getErr != null {
        Format.PrintLine(getErr)
        return
    }
    Format.PrintLine(cwd)
    for (let index = 1; index < len(OS.Args); index++) {
        Format.PrintLine(OS.Args[index])
    }
}
`
	if err := os.WriteFile(filepath.Join(child, "main.fgo"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	previous, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(parent); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(previous) })
	code, stdout, stderr := runCli(t, "run", "./backend", "--", "alpha", "beta")
	if code != 0 {
		t.Fatalf("fgo run ./backend exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	lines := strings.Split(strings.TrimSpace(stdout), "\n")
	if len(lines) != 3 {
		t.Fatalf("unexpected output:\n%s", stdout)
	}
	wantRoot, err := filepath.EvalSymlinks(child)
	if err != nil {
		t.Fatal(err)
	}
	gotRoot, err := filepath.EvalSymlinks(lines[0])
	if err != nil {
		t.Fatal(err)
	}
	if gotRoot != wantRoot {
		t.Fatalf("program cwd = %q, want %q", gotRoot, wantRoot)
	}
	if lines[1] != "alpha" || lines[2] != "beta" {
		t.Fatalf("program args = %q", lines[1:])
	}
	if _, err := os.Stat(filepath.Join(child, ".gengo")); err != nil {
		t.Fatalf("nested project shadow directory missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(parent, ".gengo")); !os.IsNotExist(err) {
		t.Fatalf("unexpected parent shadow directory: %v", err)
	}
}
