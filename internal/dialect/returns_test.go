package dialect

import (
	"strings"
	"testing"
)

/// Agent:::TestReturnsVariants translate all result clause forms
func TestReturnsVariants(t *testing.T) {
	source := []byte(`package main

function one() returns (int) throwable {
	return 1, null
}

function two() returns int {
	return 2
}

function three() returns int throwable {
	return 3, null
}

function pair() returns (int, string) throwable {
	return 4, "four", null
}

function empty() returns () throwable {
	return null
}

function emptyParens() returns () {
}

function onlyError() throwable {
	return null
}

function onlyErrorVoid() void throwable {
	return null
}

function onlyErrorReturns() returns throwable {
	return null
}

function onlyErrorReturnsVoid() returns void throwable {
	return null
}

function noResultVoid() void {
}

function noResultReturnsVoid() returns void {
}

function noResultReturns() returns {
}

func main() {}
`)
	prepared, err := Prepare("main.fgo", source)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	text := string(prepared.Source)
	expected := []string{
		"func one() (int, error)",
		"func two() int",
		"func three() (int, error)",
		"func pair() (int, string, error)",
		"func empty() (error)",
		"func emptyParens() ()",
		"func onlyError() error",
		"func onlyErrorVoid() error",
		"func onlyErrorReturns() error",
		"func onlyErrorReturnsVoid() error",
		"func noResultVoid()",
		"func noResultReturnsVoid()",
		"func noResultReturns()",
	}
	squashed := squashSpaces(text)
	for _, fragment := range expected {
		if !strings.Contains(squashed, squashSpaces(fragment)) {
			t.Errorf("prepared source does not contain %q\n%s", fragment, text)
		}
	}
	if countLines(source) != countLines(prepared.Source) {
		t.Fatalf("line count changed: %d -> %d", countLines(source), countLines(prepared.Source))
	}
}

/// Agent:::TestReturnsMethodsAndLiterals support methods, generics and types
func TestReturnsMethodsAndLiterals(t *testing.T) {
	source := []byte(`package main

type Box struct{ Value: int }

type factory func() returns (int) throwable

func (box: Box) Double() returns (int) throwable {
	return box.Value * 2, null
}

func identity<T: any>(value: T) returns (T) throwable {
	return value, null
}

func makeBox() returns struct{ Value: int } throwable {
	return struct{ Value: int }{Value: 7}, null
}

func makeFunc() returns func() int throwable {
	return func() int { return 9 }, null
}

func main() {
	let box = Box{Value: 1}
	let doubled, err = box.Double()
	if err != null { panic(err) }
	let same, err2 = from identity<int>(doubled)
	if err2 != null { panic(err2) }
	let literal, err3 = func() returns (int) throwable { return 3, null }()
	if err3 != null { panic(err3) }
	let fn, err4 = makeFunc()
	if err4 != null { panic(err4) }
	_, _, _, _ = same, literal, fn, makeBox
	_ = doubled
}
`)
	prepared, err := Prepare("main.fgo", source)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	text := string(prepared.Source)
	squashed := squashSpaces(text)
	for _, fragment := range []string{
		"type factory func() (int, error)",
		"func (box Box) Double() (int, error)",
		"func identity[T any](value T) (T, error)",
		"func makeBox() (struct{Value int}, error)",
		"func makeFunc() (func() int, error)",
		"func() (int, error) {",
	} {
		if !strings.Contains(squashed, squashSpaces(fragment)) {
			t.Errorf("prepared source does not contain %q\n%s", fragment, text)
		}
	}
}

/// Agent:::TestReturnsNativeSyntaxUnchanged normalize native signatures
func TestReturnsNativeSyntaxUnchanged(t *testing.T) {
	source := []byte(`package main

func nativePair() (int, error) { return 1, null }
func nativeOne() int { return 1 }
func nativeError() error { return null }
func nativeNamed() (value: int) { return 1 }
func nativeParams(value: int) (int, error) { return value, null }
`)
	prepared, err := Prepare("main.fgo", source)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	text := string(prepared.Source)
	for _, fragment := range []string{
		"func nativePair() (int, error)",
		"func nativeOne() int",
		"func nativeError() error",
		"func nativeNamed() (value int)",
		"func nativeParams(value int) (int, error)",
	} {
		if !strings.Contains(text, fragment) {
			t.Fatalf("prepared source does not contain %q:\n%s", fragment, source)
		}
	}
}

/// Agent:::TestReturnsComments preserve comments inside result types
func TestReturnsComments(t *testing.T) {
	source := []byte("package main\n\nfunc f() returns int /* type */ throwable { return 1, null }\n")
	prepared, err := Prepare("main.fgo", source)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	text := string(prepared.Source)
	if !strings.Contains(text, "/* type */, error)") {
		t.Fatalf("comment was not preserved in result type:\n%s", text)
	}
}

/// Agent:::TestReturnsErrors reject unparenthesized multiple types
func TestReturnsErrors(t *testing.T) {
	source := []byte("package main\n\nfunc f() returns int, string { return 1, \"\" }\n")
	if _, err := Prepare("main.fgo", source); err == nil {
		t.Fatal("unparenthesized multiple return types were accepted")
	} else if !strings.Contains(err.Error(), "parenthesized") {
		t.Fatalf("unexpected error: %v", err)
	}
}

/// Agent:::TestReturnsMultiline preserve line counts
func TestReturnsMultiline(t *testing.T) {
	source := []byte(`package main

func f() returns (
	int,
	string,
) throwable {
	return 1, "one", null
}
`)
	prepared, err := Prepare("main.fgo", source)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	if countLines(source) != countLines(prepared.Source) {
		t.Fatalf("line count changed: %d -> %d", countLines(source), countLines(prepared.Source))
	}
	if !strings.Contains(string(prepared.Source), "error)") {
		t.Fatalf("multiline result list was not completed:\n%s", prepared.Source)
	}
}

/// Agent:::squashSpaces normalize whitespace for fragment comparisons
func squashSpaces(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

/// Agent:::TestReturnsNamedThrowable name the appended error result
func TestReturnsNamedThrowable(t *testing.T) {
	source := []byte(`package main

func a() returns (string) throwable ex {}
func b() returns int throwable ex {}
func c() returns (int, string) throwable ex {}
func d() throwable ex {}
func e() void throwable ex {}
func f() returns throwable ex {}
func g() returns void throwable ex {}
func h() returns () throwable ex {}
func i() returns (value: string) throwable err {}
func j() returns (value: string) throwable {}
func k() returns (int,) throwable ex {}
func l() returns (value: int,) throwable err {}
func m() returns (x int) throwable err {}
func n() returns (int, string) throws ex {}
func o() returns int throws ___anonymous_return_value_1 {}
`)
	prepared, err := Prepare("main.fgo", source)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	text := squashSpaces(string(prepared.Source))
	for _, fragment := range []string{
		"func a() (___anonymous_return_value_1 string, ex error)",
		"func b() (___anonymous_return_value_1 int, ex error)",
		"func c() (___anonymous_return_value_1 int, ___anonymous_return_value_2 string, ex error)",
		"func d() (ex error)",
		"func e() (ex error)",
		"func f() (ex error)",
		"func g() (ex error)",
		"func h() (ex error)",
		"func i() (value string, err error)",
		"func j() (value string, _ error)",
		"func k() (___anonymous_return_value_1 int, ex error)",
		"func l() (value int, err error)",
		"func m() (x int, err error)",
		"func n() (___anonymous_return_value_1 int, ___anonymous_return_value_2 string, ex error)",
		"func o() (___anonymous_return_value_2 int, ___anonymous_return_value_1 error)",
	} {
		if !strings.Contains(text, fragment) {
			t.Errorf("prepared source does not contain %q\n%s", fragment, text)
		}
	}
	if countLines(source) != countLines(prepared.Source) {
		t.Fatalf("line count changed: %d -> %d", countLines(source), countLines(prepared.Source))
	}
}

/// Agent:::TestReturnsNamedThrowableErrors reject bad error names
func TestReturnsNamedThrowableErrors(t *testing.T) {
	cases := []string{
		"package main\nfunc f() returns (int) throwable _ {}\n",
		"package main\nfunc f() throwable error {}\n",
		"package main\nfunc f() returns (err string) throwable err {}\n",
	}
	for _, source := range cases {
		if _, err := Prepare("main.fgo", []byte(source)); err == nil {
			t.Errorf("Prepare accepted invalid named throwable: %q", source)
		}
	}
}

/// Agent:::TestThrowsAlias accept throws as a throwable alias
func TestThrowsAlias(t *testing.T) {
	source := []byte(`package main

func a() throws {}
func b() throws err {}
func c() void throws {}
func d() returns (int) throws ex {}
func e() returns (int, string) throws {}
func f() returns void throws fail {}
func g() returns () throws {}
`)
	prepared, err := Prepare("main.fgo", source)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	text := squashSpaces(string(prepared.Source))
	for _, fragment := range []string{
		"func a() error",
		"func b() (err error)",
		"func c() error",
		"func d() (___anonymous_return_value_1 int, ex error)",
		"func e() (int, string, error)",
		"func f() (fail error)",
		"func g() (error)",
	} {
		if !strings.Contains(text, fragment) {
			t.Errorf("prepared source does not contain %q\n%s", fragment, text)
		}
	}
}
