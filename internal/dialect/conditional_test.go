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
	text, _ := prepareAndParseGo(t, "main.fgo", source)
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
	if countLines(source) != countLines([]byte(text)) {
		t.Errorf("line count changed: %d -> %d", countLines(source), countLines([]byte(text)))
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
	text, _ := prepareAndParseGo(t, "main.fgo", source)
	for _, expected := range []string{
		`if isN { label = "b" } else { label = "c" }`,
		`if flag { count = compute(1, 2) } else { count = 0 }`,
		`var items []int; if ok { items = []int{1, 2} } else { items = nil }`,
	} {
		if !strings.Contains(text, expected) {
			t.Errorf("prepared source does not contain %q\n%s", expected, text)
		}
	}
	if strings.Contains(text, "?") {
		t.Errorf("ternary syntax leaked into prepared source:\n%s", text)
	}
	if countLines(source) != countLines([]byte(text)) {
		t.Errorf("line count changed: %d -> %d", countLines(source), countLines([]byte(text)))
	}
}

/// Agent:::TestTernaryAssignmentAndCoalesceReassignment support typed declarations then reassignment
func TestTernaryAssignmentAndCoalesceReassignment(t *testing.T) {
	source := []byte(`package main

function main() {
    var string label
    label = isN ? "b" : "c"
    var values: int[] = null
    values = values ?? int[]{1}
    var count: int
    count = flag ? compute(1, 2) : 0
}
`)
	text, _ := prepareAndParseGo(t, "main.fgo", source)
	for _, expected := range []string{
		`if isN { label = "b" } else { label = "c" }`,
		`values = values; if values == nil { values = []int{1} }`,
		`if flag { count = compute(1, 2) } else { count = 0 }`,
	} {
		if !strings.Contains(text, expected) {
			t.Errorf("prepared source does not contain %q\n%s", expected, text)
		}
	}
	if countLines(source) != countLines([]byte(text)) {
		t.Errorf("line count changed: %d -> %d", countLines(source), countLines([]byte(text)))
	}
}

/// Agent:::TestTernarySelectorAssignment use temp values for selector targets
func TestTernarySelectorAssignment(t *testing.T) {
	source := []byte(`package main

type Box struct {
    Value: string
}

function main() {
    let box = Box{}
    box.Value = isN ? "b" : "c"
    box.Value = flag ? "x" : "y"
}
`)
	text, _ := prepareAndParseGo(t, "main.fgo", source)
	for _, expected := range []string{
		`___temp_variable_pick_teritary_1 := box.Value; if isN { ___temp_variable_pick_teritary_1 = "b" } else { ___temp_variable_pick_teritary_1 = "c" }; box.Value = ___temp_variable_pick_teritary_1`,
		`___temp_variable_pick_teritary_2 := box.Value; if flag { ___temp_variable_pick_teritary_2 = "x" } else { ___temp_variable_pick_teritary_2 = "y" }; box.Value = ___temp_variable_pick_teritary_2`,
	} {
		if !strings.Contains(text, expected) {
			t.Errorf("prepared source does not contain %q\n%s", expected, text)
		}
	}
	if countLines(source) != countLines([]byte(text)) {
		t.Errorf("line count changed: %d -> %d", countLines(source), countLines([]byte(text)))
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
		{"ternary-call-receiver", "package main\nfunc main() {\n    get().field = cond ? a : b\n}\n"},
		{"ternary-blank-lhs", "package main\nfunc main() {\n    _ = cond ? a : b\n}\n"},
		{"coalesce-const", "package main\nfunc main() {\n    const string x = a ?? b\n}\n"},
		{"ternary-const", "package main\nfunc main() {\n    const string x = cond ? a : b\n}\n"},
		{"ternary-const-colon", "package main\nfunc main() {\n    const x: string = cond ? a : b\n}\n"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if _, err := Prepare("main.fgo", []byte(testCase.source)); err == nil {
				t.Fatalf("Prepare accepted invalid conditional syntax %q", testCase.name)
			}
		})
	}
}
