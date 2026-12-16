package cli

import (
	"strings"
	"testing"
)

/// Agent:::TestDispatchAsyncEndToEnd run async callback and dispatch in pure mode
func TestDispatchAsyncEndToEnd(t *testing.T) {
	mainSource := strings.Join([]string{
		"package main",
		"",
		"import {",
		"    Format,",
		"}",
		"",
		"function work(message: string) {",
		"    Format.PrintLine(message)",
		"}",
		"",
		"async function greet(name: string, callback(string) done) {",
		"    dispatch {",
		`        done("Hello, " + name)`,
		"    }",
		"}",
		"",
		"function main() {",
		"    dispatch work(\"direct\")",
		"    let result = make(channel string)",
		"    greet(\"FGO\", function(message: string) {",
		"        result <- message",
		"    })",
		"    Format.PrintLine(<- result)",
		"}",
		"",
	}, "\n")
	withTempProject(t, map[string]string{
		"go.mod":        "module example.com/asyncdispatch\n\ngo 1.27\n",
		".fgo/fgoflags": "{\"mode\":\"pure\"}\n",
		"main.fgo":      mainSource,
	})
	code, stdout, stderr := runCli(t, "run", ".")
	if code != 0 {
		t.Fatalf("fgo run exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "Hello, FGO") {
		t.Fatalf("async callback output missing:\n%s", stdout)
	}
}

/// Agent:::TestAlikeGenericEndToEnd compile and run alike constraints
func TestAlikeGenericEndToEnd(t *testing.T) {
	mainSource := strings.Join([]string{
		"package main",
		"",
		"import {",
		"    Format,",
		"}",
		"",
		"function same<T: alike int | alike string>(value: T) returns (T) {",
		"    return value",
		"}",
		"",
		"function main() {",
		"    Format.PrintLine(same(\"alike-ok\"))",
		"}",
		"",
	}, "\n")
	withTempProject(t, map[string]string{
		"go.mod":        "module example.com/alike\n\ngo 1.27\n",
		".fgo/fgoflags": "{\"mode\":\"pure\"}\n",
		"main.fgo":      mainSource,
	})
	code, stdout, stderr := runCli(t, "run", ".")
	if code != 0 {
		t.Fatalf("fgo run exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "alike-ok") {
		t.Fatalf("unexpected alike output:\n%s", stdout)
	}
}
