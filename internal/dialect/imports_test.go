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

/// Agent:::TestFormalImportAlias accept Package as Alias syntax
func TestFormalImportAlias(t *testing.T) {
	resolver := func(name string) (string, bool, error) {
		switch name {
		case "Format":
			return "fmt", true, nil
		case "BufferIO":
			return "bufio", true, nil
		default:
			return "", false, nil
		}
	}
	source := []byte(`package main

import {
	Format as F,
	BufferIO as Buffer,
}

func main() {}
`)
	prepared, err := PrepareWithResolver("main.fgo", source, resolver)
	if err != nil {
		t.Fatalf("Prepare alias import: %v", err)
	}
	text := string(prepared.Source)
	if !strings.Contains(text, `import (Buffer "bufio"; F "fmt")`) {
		t.Fatalf("alias import was not emitted correctly:\n%s", text)
	}
	if countLines(source) != countLines(prepared.Source) {
		t.Fatalf("line count changed: %d -> %d", countLines(source), countLines(prepared.Source))
	}
	single := []byte("package main\n\nimport { Format as F }\n")
	singlePrepared, err := PrepareWithResolver("main.fgo", single, resolver)
	if err != nil {
		t.Fatalf("Prepare single alias: %v", err)
	}
	if !strings.Contains(string(singlePrepared.Source), `import F "fmt"`) {
		t.Fatalf("single alias import was not emitted:\n%s", singlePrepared.Source)
	}
}

/// Agent:::TestFormalImportRequiresCommas enforce comma-separated import items
func TestFormalImportRequiresCommas(t *testing.T) {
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
	badSources := []string{
		"package main\n\nimport {\n    Format\n    String\n}\n",
		"package main\n\nimport { Format String }\n",
		"package main\n\nimport { Format; String }\n",
		"package main\n\nimport {\n    Format as F\n    String,\n}\n",
	}
	for _, source := range badSources {
		if _, err := PrepareWithResolver("main.fgo", []byte(source), resolver); err == nil {
			t.Fatalf("missing comma was accepted:\n%s", source)
		} else if !strings.Contains(err.Error(), "separated by commas") {
			t.Fatalf("unexpected missing comma error: %v", err)
		}
	}
	// Single item and trailing comma need no separator after the last item.
	for _, source := range []string{
		"package main\n\nimport { Format }\n",
		"package main\n\nimport {\n    Format,\n    String,\n}\n",
	} {
		if _, err := PrepareWithResolver("main.fgo", []byte(source), resolver); err != nil {
			t.Fatalf("valid comma import rejected: %v", err)
		}
	}
}

/// Agent:::TestFormalImportAliasErrors reject malformed aliases
func TestFormalImportAliasErrors(t *testing.T) {
	resolver := func(name string) (string, bool, error) {
		if name == "Format" {
			return "fmt", true, nil
		}
		return "", false, nil
	}
	for _, source := range []string{
		"package main\n\nimport { Format as }\n",
		"package main\n\nimport { Format as _ }\n",
		"package main\n\nimport { Format as func }\n",
		"package main\n\nimport { as F }\n",
	} {
		if _, err := PrepareWithResolver("main.fgo", []byte(source), resolver); err == nil {
			t.Fatalf("invalid import alias was accepted:\n%s", source)
		}
	}
}
