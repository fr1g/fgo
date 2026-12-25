package cli

import (
	"testing"
)

/// Agent:::TestCatchInfersImportedResultTypes catch raw package method and function results
func TestCatchInfersImportedResultTypes(t *testing.T) {
	withTempProject(t, map[string]string{
		"go.mod": "module example.com/catchtypes\n\ngo 1.27\n",
		"lib/lib.go": `package lib

type Runner struct{}

func NewRunner() *Runner {
	return &Runner{}
}

func (r *Runner) Run() (string, error) {
	return "ok", nil
}

func Parse() (int, error) {
	return 42, nil
}
`,
		"main.fgo": `package main

import {
	@"example.com/catchtypes/lib" as Lib,
}

function main() {
	let runner = Lib.NewRunner()
	catch runner.Run() as err {
		panic(err)
	}
	catch Lib.Parse() as parseErr {
		panic(parseErr)
	}
}
`,
	})
	code, stdout, stderr := runCli(t, "run", ".")
	if code != 0 {
		t.Fatalf("fgo run exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
}
