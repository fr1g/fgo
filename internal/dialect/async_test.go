package dialect

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

/// Agent:::TestDispatchCallsAndBlocks translate dispatch into Go statements
func TestDispatchCallsAndBlocks(t *testing.T) {
	source := []byte(`package main

function work() {}

function main() {
    dispatch work()
    dispatch {
        work()
    }
    let dispatch = 1
    _ = dispatch
}
`)
	prepared, err := Prepare("main.fgo", source)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	text := string(prepared.Source)
	for _, expected := range []string{
		"go work()",
		"go func() {",
		"}()",
		"dispatch := 1",
	} {
		if !strings.Contains(text, expected) {
			t.Errorf("prepared source does not contain %q:\n%s", expected, text)
		}
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "main.fgo", prepared.Source, 0); err != nil {
		t.Fatalf("generated Go does not parse: %v\n%s", err, text)
	}
}

/// Agent:::TestAsyncFunctionWrapping wrap bodies and expand callback parameters
func TestAsyncFunctionWrapping(t *testing.T) {
	source := []byte(`package main

async function plain(callback(string) done) {
    done("plain")
}

async function split(callback(int/[], string) done) {
    dispatch {
        done(int/[]{1}, "one")
    }
    dispatch {
        done(int/[]{2}, "two")
    }
}

function main() {
    _ = plain
    _ = split
}
`)
	prepared, err := Prepare("main.fgo", source)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	text := string(prepared.Source)
	for _, expected := range []string{
		"func plain(done func(string)) { go func() {",
		"func split(done func([]int, string)) {",
	} {
		if !strings.Contains(text, expected) {
			t.Errorf("prepared source does not contain %q:\n%s", expected, text)
		}
	}
	if strings.Contains(text, "async") {
		t.Errorf("async keyword remained in generated source:\n%s", text)
	}
	if count := strings.Count(text, "go func() {"); count != 3 {
		t.Errorf("generated source has %d go func blocks, want 3:\n%s", count, text)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "main.fgo", prepared.Source, 0); err != nil {
		t.Fatalf("generated Go does not parse: %v\n%s", err, text)
	}
}

/// Agent:::TestAsyncClassMethod wrap a method while preserving its receiver
func TestAsyncClassMethod(t *testing.T) {
	source := []byte(`package main

class Worker {
    Label: string

    async function Run(callback(string) done) {
        dispatch {
            done(this.Label)
        }
    }
}
`)
	prepared, err := Prepare("main.fgo", source)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	text := string(prepared.Source)
	for _, expected := range []string{
		"func (self *Worker) Run(done func(string)) {",
		"go func() {",
		"done(self.Label)",
	} {
		if !strings.Contains(text, expected) {
			t.Errorf("prepared source does not contain %q:\n%s", expected, text)
		}
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "main.fgo", prepared.Source, 0); err != nil {
		t.Fatalf("generated Go does not parse: %v\n%s", err, text)
	}
}

/// Agent:::TestAsyncFunctionRejectsResultClauses reject returns and throws
func TestAsyncFunctionRejectsResultClauses(t *testing.T) {
	for name, source := range map[string]string{
		"returns": "package main\n\nasync function bad(callback() done) returns (int) {\n    return 1\n}\n",
		"throws":  "package main\n\nasync function bad(callback() done) throws {\n}\n",
	} {
		t.Run(name, func(t *testing.T) {
			_, err := Prepare("main.fgo", []byte(source))
			if err == nil {
				t.Fatalf("async function with %s was accepted", name)
			}
			if !strings.Contains(err.Error(), "async function cannot declare returns or throws") {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

/// Agent:::TestDispatchKeepsCatchAndReturnHandling resolve errors inside dispatch blocks
func TestDispatchKeepsCatchAndReturnHandling(t *testing.T) {
	source := []byte(`package main

function read(ok: bool) returns (value: string) throws {
    if !ok {
        return "", null
    }
    return "ok"
}

function main() {
    dispatch {
        let value = read(true)
        catch value as readErr {
            Format.PrintLine(readErr)
            return
        }
        Format.PrintLine(value)
    }
}
`)
	prepared, err := Prepare("main.fgo", source)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	text := string(prepared.Source)
	if !strings.Contains(text, "go func() {") || !strings.Contains(text, "if readErr != nil") {
		t.Errorf("dispatch block lost error handling:\n%s", text)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "main.fgo", prepared.Source, 0); err != nil {
		t.Fatalf("generated Go does not parse: %v\n%s", err, text)
	}
}

/// Agent:::TestAlikeConstraintSyntax translate alike to tilde and keep old syntax
func TestAlikeConstraintSyntax(t *testing.T) {
	source := []byte(`package main

type Slice interface {
    alike int/[] | alike string/[]
}

type Number interface {
    alike int | alike float64
}

function same<T: alike int | alike string>(value: T) returns (T) {
    return value
}

function old<T: ~int>(value: T) returns (T) {
    return value
}
`)
	prepared, err := Prepare("main.fgo", source)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	text := string(prepared.Source)
	for _, expected := range []string{
		"~[]int | ~[]string",
		"~int | ~float64",
		"func same[T ~int | ~string](value T)",
		"func old[T ~int](value T)",
	} {
		if !strings.Contains(text, expected) {
			t.Errorf("prepared source does not contain %q:\n%s", expected, text)
		}
	}
	if strings.Contains(text, "alike") {
		t.Errorf("alike remained in generated source:\n%s", text)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "main.fgo", prepared.Source, 0); err != nil {
		t.Fatalf("generated Go does not parse: %v\n%s", err, text)
	}
}
