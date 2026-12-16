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

/// Agent:::TestThrowsReturnAutoError return or append the named error result
func TestThrowsReturnAutoError(t *testing.T) {
	source := []byte(`package main

function one() returns string throws err {
    return "123"
}

function pair() returns (int, string) throws ex {
    return 1, "one"
}

function onlyError() throws err {
    return null
}

function explicit() returns (value: int) throws err {
    return 1, err
}

function explicitNil() returns (value: int) throws err {
    return 1, null
}

function assigned() returns (value: int) throws err {
    err = null
    return 7
}

function namedNaked() returns (value: int) throws err {
    value = 5
    return
}

function nested() returns int throws err {
    let fn = func() returns int throws inner {
        return 2
    }
    _ = fn
    return 3
}

func native() int {
    return 4
}
`)
	preparedText, _ := prepareAndParseGo(t, "main.fgo", source)
	text := squashSpaces(preparedText)
	for _, fragment := range []string{
		`return "123", err`,
		`return 1, "one", ex`,
		"return nil",
		"return 1, err",
		"return 1, nil",
		"return 7, err",
		"value = 5 return",
		"return 2, inner",
		"return 3, err",
		"return 4",
	} {
		if !strings.Contains(text, fragment) {
			t.Errorf("prepared source does not contain %q\n%s", fragment, text)
		}
	}
	if countLines(source) != countLines([]byte(preparedText)) {
		t.Fatalf("line count changed: %d -> %d", countLines(source), countLines([]byte(preparedText)))
	}
}

/// Agent:::TestReturnFromPassthrough strip from and skip auto nil
func TestReturnFromPassthrough(t *testing.T) {
	source := []byte(`package main

function parse(text: string) returns int throws {
    return from Text.ToInteger(text)
}

function pair() returns (int, string) {
    return from makePair()
}

function auto() returns int throws {
    return 1
}
`)
	preparedText, _ := prepareAndParseGo(t, "main.fgo", source)
	text := squashSpaces(preparedText)
	for _, fragment := range []string{
		"return Text.ToInteger(text)",
		"return makePair()",
		"return 1, nil",
	} {
		if !strings.Contains(text, fragment) {
			t.Errorf("prepared source does not contain %q\n%s", fragment, text)
		}
	}
	if strings.Contains(text, "from Text.ToInteger") || strings.Contains(text, "from makePair") {
		t.Errorf("return from marker leaked into prepared source:\n%s", text)
	}
	if countLines(source) != countLines([]byte(preparedText)) {
		t.Fatalf("line count changed: %d -> %d", countLines(source), countLines([]byte(preparedText)))
	}
}

/// Agent:::TestReturnFromRequiresExpression reject empty return from
func TestReturnFromRequiresExpression(t *testing.T) {
	source := []byte("package main\nfunc f() throws {\n    return from\n}\n")
	if _, err := Prepare("main.fgo", source); err == nil {
		t.Fatal("return from without expression was accepted")
	} else if !strings.Contains(err.Error(), "return from requires an expression") {
		t.Fatalf("unexpected error: %v", err)
	}
}

/// Agent:::TestReturnFromRequiredForPassthrough reject implicit multi-value passthrough
func TestReturnFromRequiredForPassthrough(t *testing.T) {
	cases := []struct {
		name   string
		source string
		want   string
	}{
		{"nonthrows-passthrough", "package main\nfunc pair() returns (int, string) {\n    return makePair()\n}\n", "return from"},
		{"throws-passthrough", "package main\nfunc pair() returns (int, string) throws {\n    return makePair()\n}\n", "return from"},
		{"throws-extra-expressions", "package main\nfunc one() returns int throws {\n    return 1, null, null\n}\n", "throws return must provide"},
		{"throws-error-only-multiple", "package main\nfunc fail() throws {\n    return first, second\n}\n", "throws return must provide"},
		{"nonthrows-wrong-arity", "package main\nfunc pair() returns (int, string) {\n    return 1\n}\n", "return from"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if _, err := Prepare("main.fgo", []byte(testCase.source)); err == nil {
				t.Fatalf("Prepare accepted invalid return form %q", testCase.name)
			} else if !strings.Contains(err.Error(), testCase.want) {
				t.Fatalf("unexpected error for %s: %v", testCase.name, err)
			}
		})
	}
	valid := []byte(`package main

function pair() returns (int, string) {
    return from makePair()
}

function parse() returns int throws {
    return from parseCall()
}

function explicit() returns int throws {
    return 0, null
}

function normal() returns int throws {
    return 1
}
`)
	prepareAndParseGo(t, "main.fgo", valid)
}

/// Agent:::TestThrowsImplicitReturn append return for named throws functions
func TestThrowsImplicitReturn(t *testing.T) {
	source := []byte(`package main

function check(code: string) throws err {
    if code == "bad" {
        err = Errors.New("bad")
    }
}

function manual() returns (value: int) throws err {
    value = 1
    return
}
`)
	text, _ := prepareAndParseGo(t, "main.fgo", source)
	if !strings.Contains(text, "if code == \"bad\"") {
		t.Fatalf("unexpected prepared check body:\n%s", text)
	}
	if !strings.Contains(text, "}\nreturn }") {
		t.Errorf("implicit return was not appended to check:\n%s", text)
	}
	// manual already ends with naked return, ensure no duplicate return inserted before its brace.
	if strings.Contains(text, "return\nreturn }") || strings.Contains(text, "return return }") {
		t.Errorf("explicit return was duplicated:\n%s", text)
	}
	if countLines(source) != countLines([]byte(text)) {
		t.Errorf("line count changed: %d -> %d", countLines(source), countLines([]byte(text)))
	}
}
