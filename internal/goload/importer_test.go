package goload

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

/// Agent:::TestFreshCacheImporter import stdlib with an empty build cache
func TestFreshCacheImporter(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go command unavailable")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/importer\n\ngo 1.27\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOCACHE", filepath.Join(t.TempDir(), "gocache"))
	loader, err := New("", dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	fmtPkg, err := loader.Import("fmt")
	if err != nil {
		t.Fatalf("Import(fmt): %v", err)
	}
	if fmtPkg.Name() != "fmt" {
		t.Fatalf("fmt package name = %q", fmtPkg.Name())
	}
	if fmtPkg.Scope().Lookup("Println") == nil {
		t.Fatal("fmt.Println is missing")
	}
	httpPkg, err := loader.Import("net/http")
	if err != nil {
		t.Fatalf("Import(net/http): %v", err)
	}
	if httpPkg.Name() != "http" {
		t.Fatalf("net/http package name = %q", httpPkg.Name())
	}
}
