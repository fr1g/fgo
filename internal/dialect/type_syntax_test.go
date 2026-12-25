package dialect

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/fr1g/fgo/internal/fgoflags"
)

/// Agent:::TestTypeSyntax normalize new type declarations
func TestTypeSyntax(t *testing.T) {
	source := []byte(`package main

type Item struct {
	Name:  string
	Count: int
}

var total: int = 1
var int count = 2
const answer: int = 42
var values: int/[] = int/[]{1, 2}

function build() returns (items: Item/[]) {
	return Item/[]{Item{Name: "a", Count: 1}}
}

function pick(items: Item/[], index: int) returns (item: Item) throwable err {
	item = items[index]
	return
}

function main() {
	let fixed = int[2]{1, 2}
	let made = make(int/[], 2)
	_ = fixed
	_ = made
}
`)
	prepared, err := Prepare("main.fgo", source)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	text := squashSpaces(string(prepared.Source))
	for _, fragment := range []string{
		"type Item struct {Name string Count int }",
		"var total int = 1",
		"var count int = 2",
		"const answer int = 42",
		"var values []int = []int{1, 2}",
		"func build() (items []Item)",
		"func pick(items []Item, index int) (item Item, err error)",
		"fixed := [2]int{1, 2}",
		"made := make([]int, 2)",
	} {
		if !strings.Contains(text, fragment) {
			t.Errorf("prepared source does not contain %q:\n%s", fragment, text)
		}
	}
}

/// Agent:::TestTypeSyntaxRejectsOldForms reject old type forms
func TestTypeSyntaxRejectsOldForms(t *testing.T) {
	cases := []string{
		"package main\nvar value int\n",
		"package main\nfunc f(string first, last) {}\n",
		"package main\ntype X struct { Name string }\n",
		"package main\nfunction f(value: []int) {}\n",
	}
	for _, source := range cases {
		if _, err := Prepare("main.fgo", []byte(source)); err == nil {
			t.Errorf("Prepare accepted old type syntax: %s", source)
		}
	}
}

/// Agent:::TestVarColonOnlyB type a only the last name
func TestVarColonOnlyB(t *testing.T) {
	source := []byte("package main\nvar a, b: string = \"a\", \"b\"\n")
	prepared, err := Prepare("main.fgo", source)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	text := squashSpaces(string(prepared.Source))
	if !strings.Contains(text, "var a = \"a\"; var b string = \"b\"") {
		t.Fatalf("unexpected declaration:\n%s", text)
	}
}

/// Agent:::TestConstantArrayAndFrom allow const array lengths and from generics
func TestConstantArrayAndFrom(t *testing.T) {
	source := []byte(`package main

const Size: int = 3

var values: int[Size] = int[Size]{1, 2, 3}

function identity<T: any>(value: T) returns (out: T) {
	out = value
	return
}

function main() {
	let same = from identity<int>(values[0])
	_, _ = values, same
}
`)
	prepared, err := Prepare("main.fgo", source)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	text := string(prepared.Source)
	for _, fragment := range []string{
		"var values [Size]int = [Size]int{1, 2, 3}",
		"identity[int](values[0])",
	} {
		if !strings.Contains(text, fragment) {
			t.Errorf("prepared source does not contain %q:\n%s", fragment, text)
		}
	}
}

/// Agent:::TestVarConstGroupsAndAdjacency test groups, iota, name groups, multiline
func TestVarConstGroupsAndAdjacency(t *testing.T) {
	source := []byte(`package main

var (
	first: int = 1
	second: string = "two"
)

const (
	A: int = iota
	B
	C
)

var (left, right): string
var (single, another): int

function main() {
	left = "l"
	right = "r"
	single = 1
	another = 2
	var value: int =
		42
	_, _, _, _, _, _, _ = first, second, A, B, C, left, right
	_, _ = single, another
	_ = value
}
`)
	prepared, err := Prepare("main.fgo", source)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	text := string(prepared.Source)
	for _, fragment := range []string{
		"first int = 1",
		"second string",
		"A int = iota",
		"B; C",
		"var left, right string",
		"var single, another int",
		"var value int = 42",
	} {
		if !strings.Contains(text, fragment) {
			t.Errorf("prepared source does not contain %q:\n%s", fragment, text)
		}
	}
}

/// Agent:::TestVarTypeAdjacencyRejected reject shared type-first names
func TestVarTypeAdjacencyRejected(t *testing.T) {
	cases := []string{
		"package main\nvar string a, b\n",
		"package main\nvar (a, b): string = [\"a\", \"b\"]\n",
		"package main\nconst (a, b): string\n",
	}
	for _, source := range cases {
		if _, err := Prepare("main.fgo", []byte(source)); err == nil {
			t.Errorf("Prepare accepted invalid adjacency: %s", source)
		}
	}
}

/// Agent:::TestTypeFromDefinitions rewrite type definitions using from
func TestTypeFromDefinitions(t *testing.T) {
	source := []byte(`package main

import "time"

type Box<T: any> struct {
	Value: T
}

type TickMessage from time.Time
type Names from string/[]
type StringBox from Box<string>

type (
	Count from int
	Flag  from bool
)
`)
	text, _ := prepareAndParseGo(t, "main.fgo", source)
	for _, fragment := range []string{
		"type TickMessage time.Time",
		"type Names []string",
		"type StringBox Box[string]",
		"Count int",
		"Flag  bool",
	} {
		if !strings.Contains(text, fragment) {
			t.Errorf("prepared source does not contain %q:\n%s", fragment, text)
		}
	}
}

/// Agent:::TestTypeFromModes allow type from in pure and warn in learner
func TestTypeFromModes(t *testing.T) {
	source := []byte(`package main

type Base struct {
	Value: int
}

type TickMessage from Base

function main() {
	let value = TickMessage(Base{Value: 1})
	_ = value
}
`)
	pure, err := PrepareWithOptions("main.fgo", source, PrepareOptions{Mode: fgoflags.ModePure})
	if err != nil {
		t.Fatalf("Prepare pure: %v", err)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "main.fgo", pure.Source, 0); err != nil {
		t.Fatalf("pure generated Go does not parse: %v\n%s", err, pure.Source)
	}
	if !strings.Contains(string(pure.Source), "type TickMessage Base") {
		t.Fatalf("pure generated source does not contain type definition:\n%s", pure.Source)
	}
	learner, err := PrepareWithOptions("main.fgo", source, PrepareOptions{Mode: fgoflags.ModeLearner})
	if err != nil {
		t.Fatalf("Prepare learner: %v", err)
	}
	joined := strings.Join(learner.Warnings, "\n")
	if !strings.Contains(joined, "from in type definitions is FGO sugar") {
		t.Fatalf("learner warning missing type definition hint:\n%s", joined)
	}
}
