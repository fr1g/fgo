package dialect

import (
	"strings"
	"testing"
)

/// Agent:::TestNullCoalesceAssignment rewrite let and simple assignment ??
func TestNullCoalesceAssignment(t *testing.T) {
	source := []byte(`package main

function main() {
    let value = first() ?? second(1)
    value = third ?? fourth
}
`)
	prepared, err := Prepare("main.fgo", source)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	text := string(prepared.Source)
	for _, expected := range []string{
		"value := first(); if value == nil { value = second(1) }",
		"value = third; if value == nil { value = fourth }",
	} {
		if !strings.Contains(text, expected) {
			t.Errorf("prepared source does not contain %q\n%s", expected, text)
		}
	}
	if strings.Contains(text, "??") {
		t.Errorf("?? leaked into prepared source:\n%s", text)
	}
	if countLines(source) != countLines(prepared.Source) {
		t.Errorf("line count changed: %d -> %d", countLines(source), countLines(prepared.Source))
	}
}

/// Agent:::TestTernaryVarDeclaration rewrite typed ternary declarations
func TestTernaryVarDeclaration(t *testing.T) {
	source := []byte(`package main

function main() {
    var string label = isN ? "b" : "c"
    var count: int = flag ? compute(1, 2) : 0
    var items: int[] = ok ? int[]{1, 2} : null
}
`)
	prepared, err := Prepare("main.fgo", source)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	text := string(prepared.Source)
	for _, expected := range []string{
		`var label string; if isN { label = "b" } else { label = "c" }`,
		`var count int; if flag { count = compute(1, 2) } else { count = 0 }`,
		`var items []int; if ok { items = []int{1, 2} } else { items = nil }`,
	} {
		if !strings.Contains(text, expected) {
			t.Errorf("prepared source does not contain %q\n%s", expected, text)
		}
	}
	if strings.Contains(text, "?") {
		t.Errorf("ternary syntax leaked into prepared source:\n%s", text)
	}
	if countLines(source) != countLines(prepared.Source) {
		t.Errorf("line count changed: %d -> %d", countLines(source), countLines(prepared.Source))
	}
}

/// Agent:::TestConditionalSyntaxKeepsLiterals leave strings comments and raw blocks intact
func TestConditionalSyntaxKeepsLiterals(t *testing.T) {
	source := []byte("package main\n\n@`\nvar raw = cond ? \"a\" : \"b\"\nvar coalesce = a ?? b\n`@\n\nfunction main() {\n    let text = \"a ?? b ? c : d\" // ?? ? : in comment\n    _ = text\n}\n")
	prepared, err := Prepare("main.fgo", source)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	restored, err := prepared.Restore(prepared.Source)
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{
		`var raw = cond ? "a" : "b"`,
		"var coalesce = a ?? b",
		`text := "a ?? b ? c : d"`,
	} {
		if !strings.Contains(string(restored), expected) {
			t.Errorf("restored source does not contain %q\n%s", expected, restored)
		}
	}
}

/// Agent:::TestConditionalSyntaxErrors reject unsupported ?? and ternary forms
func TestConditionalSyntaxErrors(t *testing.T) {
	cases := []struct {
		name   string
		source string
	}{
		{"coalesce-in-call", "package main\nfunc main() {\n    let x = f(a ?? b)\n}\n"},
		{"coalesce-in-return", "package main\nfunc main() {\n    return a ?? b\n}\n"},
		{"coalesce-var", "package main\nfunc main() {\n    var string x = a ?? b\n}\n"},
		{"coalesce-chained", "package main\nfunc main() {\n    let x = a ?? b ?? c\n}\n"},
		{"coalesce-multiline", "package main\nfunc main() {\n    let x = a ??\n        b\n}\n"},
		{"ternary-let", "package main\nfunc main() {\n    let x = cond ? a : b\n}\n"},
		{"ternary-no-type", "package main\nfunc main() {\n    var x = cond ? a : b\n}\n"},
		{"ternary-no-colon", "package main\nfunc main() {\n    var string x = cond ? a\n}\n"},
		{"ternary-nested", "package main\nfunc main() {\n    var string x = cond ? (other ? a : b) : c\n}\n"},
		{"ternary-empty", "package main\nfunc main() {\n    var string x = cond ? : c\n}\n"},
		{"ternary-not-first", "package main\nfunc main() {\n    f(); var string x = cond ? a : b\n}\n"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if _, err := Prepare("main.fgo", []byte(testCase.source)); err == nil {
				t.Fatalf("Prepare accepted invalid conditional syntax %q", testCase.name)
			}
		})
	}
}
