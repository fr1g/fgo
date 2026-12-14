package dialect

import (
	"strings"
	"testing"
)

/// Agent:::TestFakeClass translate classes, constructors and commandspell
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
		return commandspell.Greet() + "!"
	}
}

function main() {
	let saber = NewSaber("Artoria", "King", 1)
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
		"func NewSaber(Name string, Title string, Rank int) *Saber",
		"var _ Greeter = (*Saber)(nil)",
	} {
		if !strings.Contains(text, fragment) {
			t.Errorf("prepared source does not contain %q:\n%s", fragment, text)
		}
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
