package dialect

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/fr1g/fgo/internal/fgoflags"
)

/// Agent:::TestFakeClass translate classes, constructors and base
func TestFakeClass(t *testing.T) {
	source := []byte(`package main

type Greeter interface {
	Greet() string
}

class Go {
	Name: string
	function Greet() returns (string) {
		return "hello " + self.Name
	}
}

class Mid servantof Go {
	Title: string
}

class Saber servantof Mid realize Greeter {
	Rank: int
	function Greet() returns (string) {
		return base.Greet() + "!"
	}
}

function main() {
	let saber = new Saber("Artoria", "King", 1)
	let number = new(int)
	_ = number
	_ = saber
}
`)
	prepared, err := Prepare("main.fgo", source)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	text := string(prepared.Source)
	for _, fragment := range []string{
		"type Go struct",
		"type Mid struct",
		"type Saber struct",
		"func (self *Go) Greet()",
		"self.Mid.Go.Greet()",
		"func ___ConstructorSaber(Name string, Title string, Rank int) *Saber",
		"___ConstructorSaber(\"Artoria\", \"King\", 1)",
		"new(int)",
		"var _ Greeter = (*Saber)(nil)",
	} {
		if !strings.Contains(text, fragment) {
			t.Errorf("prepared source does not contain %q:\n%s", fragment, text)
		}
	}
}

/// Agent:::TestClassReceiverKeywordsChooseByMode accept this and self by user mode
func TestClassReceiverKeywordsChooseByMode(t *testing.T) {
	source := []byte(`package main

class Greeter {
	Name: string

	function FromThis() returns (string) {
		return "this " + this.Name
	}

	function FromSelf() returns (string) {
		return "self " + self.Name
	}

	function Both() returns (string) {
		return $` + "`" + `${this.Name}/${self.Name}` + "`" + `
	}
}
`)
	for _, mode := range []fgoflags.Mode{fgoflags.ModeWild, fgoflags.ModeLearner} {
		t.Run(string(mode), func(t *testing.T) {
			prepared, err := PrepareWithOptions("main.fgo", source, PrepareOptions{Mode: mode})
			if err != nil {
				t.Fatalf("Prepare %s: %v", mode, err)
			}
			text := string(prepared.Source)
			for _, expected := range []string{
				"func (self *Greeter) FromThis()",
				"func (self *Greeter) FromSelf()",
				"self.Name",
			} {
				if !strings.Contains(text, expected) {
					t.Errorf("%s source does not contain %q:\n%s", mode, expected, text)
				}
			}
			if strings.Contains(text, "this.Name") {
				t.Errorf("%s source still contains this receiver reference:\n%s", mode, text)
			}
			if _, err := parser.ParseFile(token.NewFileSet(), "main.fgo", prepared.Source, 0); err != nil {
				t.Fatalf("%s generated Go does not parse: %v\n%s", mode, err, text)
			}
			if mode == fgoflags.ModeLearner {
				joined := strings.Join(prepared.Warnings, "\n")
				for _, expected := range []string{"self still refers", "inside a template"} {
					if !strings.Contains(joined, expected) {
						t.Errorf("learner warnings missing %q:\n%s", expected, joined)
					}
				}
			}
			if mode == fgoflags.ModeWild && len(prepared.Warnings) != 0 {
				t.Fatalf("wild mode warned: %v", prepared.Warnings)
			}
		})
	}
}

/// Agent:::TestClassReceiverKeywordsPureMode allows only this
func TestClassReceiverKeywordsPureMode(t *testing.T) {
	valid := []byte(`package main

class Greeter {
	Name: string
	function Greet() returns (string) {
		return $` + "`" + `hello ${this.Name}` + "`" + `
	}
}
`)
	prepared, err := PrepareWithOptions("main.fgo", valid, PrepareOptions{Mode: fgoflags.ModePure})
	if err != nil {
		t.Fatalf("Prepare pure: %v", err)
	}
	text := string(prepared.Source)
	for _, expected := range []string{"func (this *Greeter) Greet()", "this.Name", "FormatValue"} {
		if !strings.Contains(text, expected) {
			t.Fatalf("pure generated source does not contain %q:\n%s", expected, text)
		}
	}
	if len(prepared.Warnings) != 0 {
		t.Fatalf("pure mode warned: %v", prepared.Warnings)
	}
	for name, source := range map[string]string{
		"body":     "package main\n\nclass Greeter {\n\tName: string\n\tfunction Greet() returns (string) {\n\t\treturn self.Name\n\t}\n}\n",
		"template": "package main\n\nclass Greeter {\n\tName: string\n\tfunction Greet() returns (string) {\n\t\treturn $`hello ${self.Name}`\n\t}\n}\n",
	} {
		t.Run(name, func(t *testing.T) {
			_, err := PrepareWithOptions("main.fgo", []byte(source), PrepareOptions{Mode: fgoflags.ModePure})
			if err == nil {
				t.Fatalf("pure mode accepted self in %s", name)
			}
			if !strings.Contains(err.Error(), "pure mode") || !strings.Contains(err.Error(), "self") {
				t.Fatalf("unexpected pure self error: %v", err)
			}
		})
	}
}

/// Agent:::TestDestructuringRestAndDefaults support rest and defaults
func TestDestructuringRestAndDefaults(t *testing.T) {
	source := []byte(`package main

function main() {
	let [a, b = 2] = [1]
	let [x, ...rest] = [1, 2, 3]
	let [p, ...q: int/[]] = [4, 5, 6]
	let [m, n] = [7]
	_, _, _, _, _, _, _, _ = a, b, x, rest, p, q, m, n
}
`)
	prepared, err := Prepare("main.fgo", source)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	text := string(prepared.Source)
	for _, fragment := range []string{
		"a := 1; b := 2",
		"x := 1; rest := []any{2, 3}",
		"p := 4; var q []int = []int{5, 6}",
		"m := 7; var n any = nil",
	} {
		if !strings.Contains(text, fragment) {
			t.Errorf("prepared source does not contain %q:\n%s", fragment, text)
		}
	}
}

/// Agent:::TestClassPreservesLineNumbers keep method lines aligned with source
func TestClassPreservesLineNumbers(t *testing.T) {
	source := []byte(`package main

class Model {
	string Name

	function First() returns (int) {
		return 1
	}

	function Second() returns (int) {
		let value = 2
		return value
	}
}
`)
	text, _ := prepareAndParseGo(t, "main.fgo", source)
	sourceLines := strings.Split(string(source), "\n")
	preparedLines := strings.Split(text, "\n")
	if len(sourceLines) != len(preparedLines) {
		t.Fatalf("line count changed: %d -> %d\n%s", len(sourceLines), len(preparedLines), text)
	}
	checks := map[string]string{
		"function First()":  "func (self *Model) First()",
		"return 1":          "return 1",
		"function Second()": "func (self *Model) Second()",
		"let value = 2":     "value := 2",
		"return value":      "return value",
	}
	for needle, expected := range checks {
		found := false
		for index, line := range sourceLines {
			if !strings.Contains(line, needle) {
				continue
			}
			found = true
			if !strings.Contains(preparedLines[index], expected) {
				t.Errorf("line %d mismatch: want %q, got %q", index+1, expected, preparedLines[index])
			}
			break
		}
		if !found {
			t.Errorf("source did not contain %q", needle)
		}
	}
}

/// Agent:::TestClassNewLiteralRewrites support partial composite literal construction
func TestClassNewLiteralRewrites(t *testing.T) {
	source := []byte(`package main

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
	_ = counter
}
`)
	text, _ := prepareAndParseGo(t, "main.fgo", source)
	for _, expected := range []string{
		"counter := &Counter{Value: 3}",
		"counter.Inc()",
		"func (self *Counter) Inc()",
	} {
		if !strings.Contains(text, expected) {
			t.Errorf("prepared source does not contain %q:\n%s", expected, text)
		}
	}
}
