package shadow

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/fr1g/fgo/internal/itsmygo"
)

/// Agent:::writeDependencyTestProject create a temporary project tree
func writeDependencyTestProject(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, content := range files {
		target := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

/// Agent:::TestMissingDependencies collect missing external imports
func TestMissingDependencies(t *testing.T) {
	root := writeDependencyTestProject(t, map[string]string{
		"go.mod": "module example.com/deps\n\ngo 1.27\n",
		"main.fgo": `package main

import {
	Format,
	@"example.com/alpha",
	@"example.com/beta/sub" as Beta,
	Mapped,
}

function main() {
	_ = Format.PrintLine
	_ = Beta.X
	_ = Mapped.Y
}
`,
		"helper.go": `package main

import (
	"fmt"
	"example.com/gamma"
)

var _ = fmt.Println
var _ = gamma.X
`,
		"nested/go.mod": "module example.com/nested\n\ngo 1.27\n",
		"nested/nested.fgo": `package nested
import "example.com/ignored"
`,
		".hidden/hidden.go": `package hidden
import "example.com/hidden"
`,
		".fgo/itsmygo/example.com/mapped.itsmygo": "mapped = Mapped\n",
	})
	registry, err := itsmygo.Load(filepath.Join(root, ".fgo", "itsmygo"))
	if err != nil {
		t.Fatalf("load registry: %v", err)
	}
	project, err := Discover(Options{Root: root})
	if err != nil {
		t.Fatalf("discover: %v", err)
	}
	missing, err := project.MissingDependencies(registry)
	if err != nil {
		t.Fatalf("MissingDependencies: %v", err)
	}
	expected := []string{"example.com/alpha", "example.com/beta/sub", "example.com/gamma", "example.com/mapped"}
	if !reflect.DeepEqual(missing, expected) {
		t.Fatalf("unexpected missing dependencies: %#v (want %#v)", missing, expected)
	}
}

/// Agent:::TestMissingDependenciesSkipRequiredAndLocalReplace skip required and local modules
func TestMissingDependenciesSkipRequiredAndLocalReplace(t *testing.T) {
	root := writeDependencyTestProject(t, map[string]string{
		"go.mod": "module example.com/deps\n\ngo 1.27\n\nrequire example.com/required v1.2.3\n\nreplace example.com/local => ./local\n",
		"main.fgo": `package main

import {
	Format,
	@"example.com/required/sub",
	@"example.com/local/pkg",
	@"example.com/deps/internal/helper",
}

function main() {
	_ = Format.PrintLine
}
`,
		"local/go.mod": "module example.com/local\n\ngo 1.27\n",
	})
	registry, err := itsmygo.Load("")
	if err != nil {
		t.Fatalf("load registry: %v", err)
	}
	project, err := Discover(Options{Root: root})
	if err != nil {
		t.Fatalf("discover: %v", err)
	}
	missing, err := project.MissingDependencies(registry)
	if err != nil {
		t.Fatalf("MissingDependencies: %v", err)
	}
	if len(missing) != 0 {
		t.Fatalf("unexpected missing dependencies: %s", strings.Join(missing, ", "))
	}
}
