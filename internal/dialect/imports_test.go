package dialect

import (
	"errors"
	"strings"
	"testing"
)

/// Agent:::TestFormalImportList resolve FGO package names to paths
func TestFormalImportList(t *testing.T) {
	resolver := func(name string) (string, bool, error) {
		switch name {
		case "Format":
			return "fmt", true, nil
		case "String":
			return "strings", true, nil
		default:
			return "", false, nil
		}
	}
	source := []byte(`package main

import {
	Format,
	String,
}

func main() {}
`)
	prepared, err := PrepareWithResolver("main.fgo", source, resolver)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	text := string(prepared.Source)
	if !strings.Contains(text, `import ("fmt"; "strings")`) {
		t.Fatalf("formal import was not resolved:\n%s", text)
	}
	if countLines(source) != countLines(prepared.Source) {
		t.Fatalf("line count changed: %d -> %d", countLines(source), countLines(prepared.Source))
	}
}

/// Agent:::TestFormalImportListErrors reject unknown or missing resolver
func TestFormalImportListErrors(t *testing.T) {
	source := []byte("package main\n\nimport { Format }\n")
	if _, err := Prepare("main.fgo", source); err == nil {
		t.Fatal("formal import without resolver was accepted")
	}
	resolver := func(name string) (string, bool, error) {
		return "", false, errors.New("not found")
	}
	if _, err := PrepareWithResolver("main.fgo", source, resolver); err == nil {
		t.Fatal("resolver error was ignored")
	}
}

/// Agent:::TestMixedImportList mix FGO names and native paths
func TestMixedImportList(t *testing.T) {
	resolver := func(name string) (string, bool, error) {
		if name == "Format" {
			return "fmt", true, nil
		}
		return "", false, nil
	}
	source := []byte(`package main

import {
	Format,
	@"strconv",
	@"example.com/other/pkg",
}

func main() {}
`)
	prepared, err := PrepareWithResolver("main.fgo", source, resolver)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	text := string(prepared.Source)
	if !strings.Contains(text, `import ("example.com/other/pkg"; "fmt"; "strconv")`) {
		t.Fatalf("mixed import was not resolved:\n%s", text)
	}
	if strings.Contains(text, `@`) {
		t.Fatalf("native import marker remained:\n%s", text)
	}
}
