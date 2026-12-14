package dialect

import (
	"strings"
	"testing"
)

/// Agent:::TestFromNullGeneric normalize from, null and generic parameters
func TestFromNullGeneric(t *testing.T) {
	source := []byte(`package main

type Box<T: any> struct {
	Value: T
}

function identity<T: any>(value: T) returns (out: T) {
	out = value
	return
}

function main() {
	let same = from identity<int>(1)
	let box = from Box<int>{Value: same}
	var empty: any = null
	_ = box
	_ = empty
}
`)
	prepared, err := Prepare("main.fgo", source)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	text := string(prepared.Source)
	for _, fragment := range []string{
		"type Box[T any] struct",
		"func identity[T any](value T)",
		"identity[int](1)",
		"Box[int]{Value: same}",
		"var empty any = nil",
	} {
		if !strings.Contains(text, fragment) {
			t.Errorf("prepared source does not contain %q:\n%s", fragment, text)
		}
	}
}

/// Agent:::TestNullRejected reject nil in FGO source
func TestNullRejected(t *testing.T) {
	if _, err := Prepare("main.fgo", []byte("package main\nvar value: any = nil\n")); err == nil {
		t.Fatal("nil was accepted in FGO source")
	}
}

/// Agent:::TestInterfaceAndGenericParams normalize interface and type params
func TestInterfaceAndGenericParams(t *testing.T) {
	source := []byte(`package main

type Reader interface {
	Read(data: byte/[]) (count: int, err: error)
	Close() error
}

type Box<T: any> struct {
	Value: T
}
`)
	prepared, err := Prepare("main.fgo", source)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	text := string(prepared.Source)
	for _, fragment := range []string{
		"Read(data []byte) (count int, err error)",
		"Close() error",
		"type Box[T any] struct",
	} {
		if !strings.Contains(text, fragment) {
			t.Errorf("prepared source does not contain %q:\n%s", fragment, text)
		}
	}
}

/// Agent:::TestSharedParamsRejected reject shared parameter type names
func TestSharedParamsRejected(t *testing.T) {
	cases := []string{
		"package main\nfunc f(string first, last) {}\n",
		"package main\ntype I interface { M(string first, last) }\n",
		"package main\ntype Box[T any] struct{}\n",
	}
	for _, source := range cases {
		if _, err := Prepare("main.fgo", []byte(source)); err == nil {
			t.Errorf("Prepare accepted shared type name list: %s", source)
		}
	}
}

/// Agent:::TestNestedGenerics parenthesized nested generic arguments
func TestNestedGenerics(t *testing.T) {
	source := []byte(`package main

type Box<T: any> struct {
	Value: T
}

type Holder<T: (Box<int>)> struct {
	Value: T
}

function main() {
	let inner = from Box<int>{Value: 1}
	let outer = from Box<(Box<int>)>{Value: inner}
	let holder = from Holder<(Box<int>)>{Value: inner}
	_, _, _ = inner, outer, holder
}
`)
	prepared, err := Prepare("main.fgo", source)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	text := string(prepared.Source)
	for _, fragment := range []string{
		"type Holder[T Box[int]] struct",
		"Box[Box[int]]",
		"Holder[Box[int]]",
	} {
		if !strings.Contains(text, fragment) {
			t.Errorf("prepared source does not contain %q:\n%s", fragment, text)
		}
	}
}

/// Agent:::TestNestedGenericsRejected reject unparenthesized nesting
func TestNestedGenericsRejected(t *testing.T) {
	cases := []string{
		"package main\ntype Box<T: any> struct{}\nvar value: from Box<Box<int>>\n",
		"package main\ntype Box<T: any> struct{}\ntype Holder<T: Box<int>> struct{}\n",
	}
	for _, source := range cases {
		if _, err := Prepare("main.fgo", []byte(source)); err == nil {
			t.Errorf("Prepare accepted unparenthesized nested generic: %s", source)
		}
	}
}
