package itsmygo

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

/// Agent:::TestLoadProjectTablesUnderFgoDirectory scan every table below .fgo/itsmygo
func TestLoadProjectTablesUnderFgoDirectory(t *testing.T) {
	dir := t.TempDir()
	projectDir := filepath.Join(dir, ".fgo", "itsmygo")
	if err := os.MkdirAll(filepath.Join(projectDir, "net"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(projectDir, "net", "http.itsmygo"), []byte("ListenAndServe = Listen\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(projectDir, "strconv.itsmygo"), []byte("Atoi = AsInteger\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	registry, err := Load(projectDir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	httpTable := registry.TableFor("net/http")
	if httpTable == nil || len(httpTable.Rules) == 0 {
		t.Fatal("nested net/http project table was not loaded")
	}
	foundHTTPProject := false
	for _, rule := range httpTable.Rules {
		if rule.LHS.String() == "ListenAndServe" && rule.RHS.String() == "Listen" {
			if got := rule.Source(); got != ".fgo/itsmygo/net/http.itsmygo:1" {
				t.Fatalf("project rule source = %q", got)
			}
			foundHTTPProject = true
		}
	}
	if !foundHTTPProject {
		t.Fatal("nested net/http project rule was not loaded")
	}
	strconvTable := registry.TableFor("strconv")
	foundProject := false
	foundBuiltin := false
	if strconvTable != nil {
		for _, rule := range strconvTable.Rules {
			if rule.LHS.String() == "Atoi" && rule.RHS.String() == "AsInteger" {
				foundProject = true
			}
			if rule.LHS.String() == "Atoi" && rule.RHS.String() == "ToInteger" && strings.HasPrefix(rule.File, "builtin/") {
				foundBuiltin = true
			}
		}
	}
	if !foundProject {
		t.Fatal("project strconv table was not loaded")
	}
	if !foundBuiltin {
		t.Fatal("builtin strconv preset was changed by loading project tables")
	}
}
