package cli

import (
	"strings"
	"testing"
)

/// Agent:::TestClassNewLiteralEndToEnd construct class literal with new Type{...}
func TestClassNewLiteralEndToEnd(t *testing.T) {
	withTempProject(t, map[string]string{
		"go.mod": "module example.com/classliteral\n\ngo 1.27\n",
		"main.fgo": `package main

import {
	Format
}

class Counter {
	int Value
	string Name

	function Inc() {
		this.Value++
	}
}

function main() {
	let counter = new Counter{Value: 3}
	counter.Inc()
	Format.PrintLine(counter.Value, counter.Name == "")
}
`,
	})
	code, stdout, stderr := runCli(t, "run", ".")
	if code != 0 {
		t.Fatalf("fgo run exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "4 true") {
		t.Fatalf("unexpected output:\n%s", stdout)
	}
}
