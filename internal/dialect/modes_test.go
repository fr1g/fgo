package dialect

import (
	"strings"
	"testing"

	"github.com/fr1g/fgo/internal/fgoflags"
)

/// Agent:::TestPureModeRejectsNativeSyntax reject Go native syntax in pure mode
func TestPureModeRejectsNativeSyntax(t *testing.T) {
	cases := []struct {
		name   string
		source string
		want   string
	}{
		{"native-import", "package main\nimport \"fmt\"\nfunction main() {}\n", "native Go imports"},
		{"native-import-in-list", "package main\nimport { Format, @\"os\" }\nfunction main() {}\n", "native import paths"},
		{"go-func", "package main\nfunc helper() {}\nfunction main() {}\n", "function"},
		{"go-chan", "package main\nfunction main() {\n    var pipe: chan int\n    _ = pipe\n}\n", "channel"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := PrepareWithOptions("main.fgo", []byte(testCase.source), PrepareOptions{Mode: fgoflags.ModePure})
			if err == nil {
				t.Fatalf("pure mode accepted %q", testCase.name)
			}
			if !strings.Contains(err.Error(), "pure mode") || !strings.Contains(err.Error(), testCase.want) {
				t.Fatalf("unexpected pure error: %v", err)
			}
		})
	}
}

/// Agent:::TestPureModeRawBlockWarnsButPrepares warn only on raw blocks
func TestPureModeRawBlockWarnsButPrepares(t *testing.T) {
	source := []byte("package main\n\n@`\nfunc raw() int { return 1 }\n`@\n\nfunction main() {}\n")
	prepared, err := PrepareWithOptions("main.fgo", source, PrepareOptions{Mode: fgoflags.ModePure})
	if err != nil {
		t.Fatalf("Prepare pure raw block: %v", err)
	}
	if len(prepared.Warnings) == 0 || !strings.Contains(prepared.Warnings[0], "pure mode") || !strings.Contains(prepared.Warnings[0], "raw block") {
		t.Fatalf("unexpected pure warnings: %v", prepared.Warnings)
	}
	restored, err := prepared.Restore(prepared.Source)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(restored), "func raw() int { return 1 }") {
		t.Fatalf("raw block was not preserved:\n%s", restored)
	}
}

/// Agent:::TestLearnerModeCollectsWarnings report FGO fallbacks in learner mode
func TestLearnerModeCollectsWarnings(t *testing.T) {
	source := []byte("package main\n\nimport \"fmt\"\n\nfunction f() returns int throws err {\n    return 1\n}\n\nfunction main() {\n    let value = f()\n    catch value as err {\n        Format.PrintLine(err)\n    }\n    Format.PrintLine($`value=${value}`)\n    var string label\n    label = value > 0 ? \"a\" : \"b\"\n    Format.PrintLine(label)\n    var int target\n    collect(out target)\n}\n")
	prepared, err := PrepareWithOptions("main.fgo", source, PrepareOptions{Mode: fgoflags.ModeLearner})
	if err != nil {
		t.Fatalf("Prepare learner: %v", err)
	}
	joined := strings.Join(prepared.Warnings, "\n")
	for _, expected := range []string{"learner mode", "let is FGO sugar", "catch is FGO sugar", "template strings are FGO sugar", "Go requires every return value", "ternary/null-coalescing", "out is FGO sugar"} {
		if !strings.Contains(joined, expected) {
			t.Errorf("learner warnings missing %q:\n%s", expected, joined)
		}
	}
	if len(prepared.Warnings) == 0 {
		t.Fatal("learner mode produced no warnings")
	}
}

/// Agent:::TestWildModeHasNoModeWarnings keep wild mode unchanged
func TestWildModeHasNoModeWarnings(t *testing.T) {
	source := []byte("package main\n\nfunction main() {\n    let value = 1\n    _ = value\n}\n")
	prepared, err := PrepareWithOptions("main.fgo", source, PrepareOptions{Mode: fgoflags.ModeWild})
	if err != nil {
		t.Fatalf("Prepare wild: %v", err)
	}
	if len(prepared.Warnings) != 0 {
		t.Fatalf("wild mode produced warnings: %v", prepared.Warnings)
	}
}

/// Agent:::TestDialectErrorShowsSourceLine include full source line on errors
func TestDialectErrorShowsSourceLine(t *testing.T) {
	source := []byte("package main\n\nfunction main() {\n    x := 1\n}\n")
	_, err := Prepare("main.fgo", source)
	if err == nil {
		t.Fatal("expected dialect error")
	}
	if !strings.Contains(err.Error(), "x := 1") || !strings.Contains(err.Error(), "\n    ") {
		t.Fatalf("error does not show source line:\n%s", err.Error())
	}
}
