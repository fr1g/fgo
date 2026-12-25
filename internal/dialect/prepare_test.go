package dialect

import (
	"bytes"
	"strings"
	"testing"
)

/// Agent:::TestPrepareLet rewrite let declarations
func TestPrepareLet(t *testing.T) {
	source := []byte(`package main

function main() {
    let x = 1
    let a, b = pair()
    if let value = g(); value > 0 {
        _ = value
    }
    for let index = 0; index < 3; index++ {
        _ = index
    }
    switch let choice = h(); choice {
    default:
    }
    _ = x
    _ = a
    _ = b
}
`)
	prepared, err := Prepare("main.fgo", source)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	text := string(prepared.Source)
	for _, expected := range []string{"x := 1", "a, b := pair()", "if value := g();", "for index := 0;", "switch choice := h();"} {
		if !strings.Contains(text, expected) {
			t.Errorf("prepared source does not contain %q\n%s", expected, text)
		}
	}
	if strings.Contains(text, "let ") {
		t.Errorf("prepared source still contains let:\n%s", text)
	}
	if countLines(source) != countLines(prepared.Source) {
		t.Errorf("line count changed: %d -> %d", countLines(source), countLines(prepared.Source))
	}
}

/// Agent:::TestPrepareRejectsDefine reject := outside raw blocks
func TestPrepareRejectsDefine(t *testing.T) {
	source := []byte("package main\n\nfunc main() {\n    x := 1\n    _ = x\n}\n")
	_, err := Prepare("main.fgo", source)
	if err == nil {
		t.Fatal("expected := error")
	}
	if !strings.Contains(err.Error(), "use let") {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(err.Error(), "main.fgo:4") {
		t.Fatalf("error has no line mapping: %v", err)
	}
}

/// Agent:::TestLetRejectsSelector reject let used as a selector
func TestLetRejectsSelector(t *testing.T) {
	source := []byte("package main\n\nfunc main() {\n    object.let = 1\n}\n")
	if _, err := Prepare("main.fgo", source); err == nil {
		t.Fatal("expected reserved-word error")
	}
}

/// Agent:::TestLetRejectsMalformed reject broken let statements
func TestLetRejectsMalformed(t *testing.T) {
	cases := []string{
		"package main\nfunc main() {\n    let x 1\n}\n",
		"package main\nfunc main() {\n    let = 1\n}\n",
		"package main\nfunc main() {\n    let x, = 1\n}\n",
		"package main\nfunc main() {\n    let x int = 1\n}\n",
	}
	for _, text := range cases {
		if _, err := Prepare("main.fgo", []byte(text)); err == nil {
			t.Errorf("Prepare accepted malformed let: %q", text)
		}
	}
}

/// Agent:::TestVerbatimBlocks preserve raw content exactly
func TestVerbatimBlocks(t *testing.T) {
	raw := "func raw() {\n    x := 1\n    _ = x\n}\n"
	source := []byte("package main\n\n@`\n" + raw + "`@\n\nfunction main() {\n    let value = 1\n    _ = value\n}\n")
	prepared, err := Prepare("main.fgo", source)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	if len(prepared.Blocks) != 1 {
		t.Fatalf("got %d blocks, want 1", len(prepared.Blocks))
	}
	if !strings.Contains(string(prepared.Source), "func main()") {
		t.Fatal("function keyword was not rewritten")
	}
	if strings.Contains(string(prepared.Source), "func raw()") {
		t.Fatal("raw content leaked into the preparsed source")
	}
	restored, err := prepared.Restore(prepared.Source)
	if err != nil {
		t.Fatalf("Restore: %v", err)
	}
	if !strings.Contains(string(restored), raw) {
		t.Fatalf("raw content was not preserved:\n%s", restored)
	}
	if strings.Contains(string(restored), "__FGO_RAW_") {
		t.Fatal("marker leaked into restored source")
	}
	if countLines(source) != countLines(restored) {
		t.Fatalf("restored line count changed: %d -> %d", countLines(source), countLines(restored))
	}
}

/// Agent:::TestVerbatimInStringsAndComments do not treat strings or comments as blocks
func TestVerbatimInStringsAndComments(t *testing.T) {
	source := []byte("package main\n\n// @`not a block`@\nvar text = \"@`not a block`@\"\nvar raw = `@`\n")
	prepared, err := Prepare("main.fgo", source)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	if len(prepared.Blocks) != 0 {
		t.Fatalf("got %d blocks, want 0", len(prepared.Blocks))
	}
	if string(prepared.Source) != string(source) {
		t.Fatalf("source changed unexpectedly:\n%s", prepared.Source)
	}
}

/// Agent:::TestUnclosedVerbatim reject missing closer
func TestUnclosedVerbatim(t *testing.T) {
	source := []byte("package main\n\n@`\nunterminated\n")
	_, err := Prepare("main.fgo", source)
	if err == nil {
		t.Fatal("expected unterminated error")
	}
	if !strings.Contains(err.Error(), "unterminated") {
		t.Fatalf("unexpected error: %v", err)
	}
}

/// Agent:::TestKeywordAliases rewrite function and channel
func TestKeywordAliases(t *testing.T) {
	source := []byte("package main\n\nfunction main() {\n    var ch: channel int = make(channel int)\n    _ = ch\n    _ = functionName\n}\n")
	prepared, err := Prepare("main.fgo", source)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	text := string(prepared.Source)
	if !strings.Contains(text, "func main()") {
		t.Fatalf("function not rewritten:\n%s", text)
	}
	if strings.Count(text, "chan int") != 2 {
		t.Fatalf("channel not rewritten:\n%s", text)
	}
	if !strings.Contains(text, "functionName") {
		t.Fatalf("longer identifier was changed:\n%s", text)
	}
}

/// Agent:::TestVerbatimPreservesIllegalUse allow := inside raw blocks
func TestVerbatimPreservesIllegalUse(t *testing.T) {
	source := []byte("package main\n\n@`\nfunc raw() {\n    x := 1\n    _ = x\n}\n`@\n")
	if _, err := Prepare("main.fgo", source); err != nil {
		t.Fatalf("raw block content should not be validated: %v", err)
	}
}

/// Agent:::TestMarkerNewlineCount keep line numbers stable
func TestMarkerNewlineCount(t *testing.T) {
	source := []byte("package main\n\n@`\na\nb\nc\n`@\n\nfunction main() {}\n")
	prepared, err := Prepare("main.fgo", source)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	if len(prepared.Blocks) != 1 {
		t.Fatalf("got %d blocks", len(prepared.Blocks))
	}
	markerLines := bytes.Count([]byte(prepared.Blocks[0].Marker), []byte{'\n'})
	if markerLines != 4 {
		t.Fatalf("marker has %d newlines, want 4", markerLines)
	}
}

/// Agent:::TestPrepareCatch rewrite catch blocks into if err != nil
func TestPrepareCatch(t *testing.T) {
	source := []byte(`package main

function main() {
    let value = f()
    catch value as err {
        panic(err)
    }
}
`)
	prepared, err := Prepare("main.fgo", source)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	text := string(prepared.Source)
	for _, expected := range []string{"func main()", "value, err := f()", "if err != nil {", "panic(err)"} {
		if !strings.Contains(text, expected) {
			t.Errorf("prepared source does not contain %q\n%s", expected, text)
		}
	}
	if strings.Contains(text, "catch ") || strings.Contains(text, "__fgo_catch_") {
		t.Errorf("catch syntax leaked into prepared source:\n%s", text)
	}
	if countLines(source) != countLines(prepared.Source) {
		t.Errorf("line count changed: %d -> %d", countLines(source), countLines(prepared.Source))
	}
}

/// Agent:::TestCatchExpressionErrorOnly catch error-only function calls
func TestCatchExpressionErrorOnly(t *testing.T) {
	source := []byte(`package main

function main() {
    catch useFunction(1, "x") as err {
        panic(err)
    }
    catch worker.Run() as runErr {
        _ = runErr
    }
}
`)
	text, _ := prepareAndParseGo(t, "main.fgo", source)
	for _, expected := range []string{
		`if err := useFunction(1, "x"); err != nil {`,
		`if runErr := worker.Run(); runErr != nil {`,
	} {
		if !strings.Contains(text, expected) {
			t.Errorf("prepared source does not contain %q\n%s", expected, text)
		}
	}
	if strings.Contains(text, "catch ") {
		t.Errorf("catch syntax leaked into prepared source:\n%s", text)
	}
	if countLines(source) != countLines([]byte(text)) {
		t.Errorf("line count changed: %d -> %d", countLines(source), countLines([]byte(text)))
	}
}

/// Agent:::TestCatchNestedAndCase support nested and case bodies
func TestCatchNestedAndCase(t *testing.T) {
	source := []byte(`package main

function main() {
    let outer = first()
    catch outer as outerErr {
        switch outer {
        case 1:
            let inner = second()
            catch inner as innerErr {
                panic(innerErr)
            }
        }
    }
}
`)
	prepared, err := Prepare("main.fgo", source)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	text := string(prepared.Source)
	if strings.Count(text, "!= nil {") != 2 {
		t.Fatalf("expected two catch conditions:\n%s", text)
	}
	if !strings.Contains(text, "inner, innerErr :=") {
		t.Fatalf("inner catch was not rewritten:\n%s", text)
	}
}

/// Agent:::TestCatchErrors reject invalid catch placements
func TestCatchErrors(t *testing.T) {
	cases := []struct {
		name   string
		source string
	}{
		{"mismatch", "package main\nfunc main() {\n    let value = f()\n    catch other as err {\n        panic(err)\n    }\n}\n"},
		{"notdirect", "package main\nfunc main() {\n    let value = f()\n    _ = value\n    catch value as err {\n        panic(err)\n    }\n}\n"},
		{"multicollision", "package main\nfunc main() {\n    let a, b = f()\n    catch a as b {\n        panic(b)\n    }\n}\n"},
		{"blankerror", "package main\nfunc main() {\n    let value = f()\n    catch value as _ {\n    }\n}\n"},
		{"same", "package main\nfunc main() {\n    let value = f()\n    catch value as value {\n    }\n}\n"},
		{"multilineheader", "package main\nfunc main() {\n    let value = f()\n    catch value as err\n    {\n        panic(err)\n    }\n}\n"},
		{"ifinit", "package main\nfunc main() {\n    if let value = f(); value != 0 {\n    }\n    catch value as err {\n        panic(err)\n    }\n}\n"},
		{"expressionblankerror", "package main\nfunc main() {\n    catch f() as _ {\n    }\n}\n"},
		{"expressionmultiline", "package main\nfunc main() {\n    catch f() as err\n    {\n    }\n}\n"},
		{"expressionmissing", "package main\nfunc main() {\n    catch as err {\n    }\n}\n"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if _, err := Prepare("main.fgo", []byte(testCase.source)); err == nil {
				t.Fatalf("Prepare accepted invalid catch %q", testCase.name)
			}
		})
	}
}

/// Agent:::TestCatchMultiValueLet support multi-value let catch
func TestCatchMultiValueLet(t *testing.T) {
	source := []byte(`package main

function multi() returns (a: int, b: string) throws err {
    return 1, "x"
}

function main() {
    let a, b = multi()
    catch a as err {
        panic(err)
    }
    Format.PrintLine(a, b)
}
`)
	text, _ := prepareAndParseGo(t, "main.fgo", source)
	for _, expected := range []string{"a, b, err := multi()", "if err != nil {", "panic(err)"} {
		if !strings.Contains(text, expected) {
			t.Errorf("prepared source does not contain %q\n%s", expected, text)
		}
	}
}

/// Agent:::TestCatchExpressionMultiValue support multi-value pure catch
func TestCatchExpressionMultiValue(t *testing.T) {
	source := []byte(`package main

function multi() returns (a: int, b: string) throws err {
    return 1, "x"
}

function pair() returns (a: int) throws err {
    return 1
}

function main() {
    catch multi() as err {
        panic(err)
    }
    catch pair() as pairErr {
        panic(pairErr)
    }
}
`)
	text, _ := prepareAndParseGo(t, "main.fgo", source)
	for _, expected := range []string{
		"if _, _, err := multi(); err != nil {",
		"if _, pairErr := pair(); pairErr != nil {",
	} {
		if !strings.Contains(text, expected) {
			t.Errorf("prepared source does not contain %q\n%s", expected, text)
		}
	}
}

/// Agent:::TestCatchAfterMultilineLet support multi-line let expressions
func TestCatchAfterMultilineLet(t *testing.T) {
	source := []byte(`package main

func main() {
	let value = combine(
		1,
		2,
	)
	catch value as err {
		panic(err)
	}
	_ = value
}
`)
	prepared, err := Prepare("main.fgo", source)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	text := string(prepared.Source)
	if !strings.Contains(text, "value, err := combine(") {
		t.Fatalf("multi-line let was not rewritten:\n%s", text)
	}
	if countLines(source) != countLines(prepared.Source) {
		t.Fatalf("line count changed: %d -> %d", countLines(source), countLines(prepared.Source))
	}
}

/// Agent:::TestCatchIsContextual allow catch as a normal identifier
func TestCatchIsContextual(t *testing.T) {
	source := []byte("package main\nfunc main() {\n    let catch = 1\n    _ = catch\n}\n")
	if _, err := Prepare("main.fgo", source); err != nil {
		t.Fatalf("catch as identifier was rejected: %v", err)
	}
}

/// Agent:::TestCatchInsideRawBlock leave raw catch text untouched
func TestCatchInsideRawBlock(t *testing.T) {
	raw := "let value = f()\ncatch value as err {\n    panic(err)\n}\n"
	source := []byte("package main\n\n@`\n" + raw + "`@\n\nfunc main() {}\n")
	prepared, err := Prepare("main.fgo", source)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	restored, err := prepared.Restore(prepared.Source)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(restored), raw) {
		t.Fatalf("raw catch content was changed:\n%s", restored)
	}
}

/// Agent:::TestControlHeaders rewrite while and strip loop parentheses
func TestControlHeaders(t *testing.T) {
	source := []byte(`package main

func main() {
	while (index < 3) {
		index = index + 1
	}
	for (let index = 0; index < 3; index++) {
	}
}
`)
	prepared, err := Prepare("main.fgo", source)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	text := squashSpaces(string(prepared.Source))
	if strings.Contains(text, "while") {
		t.Fatalf("while was not rewritten:\n%s", text)
	}
	for _, fragment := range []string{"for index < 3", "for index := 0; index < 3; index++"} {
		if !strings.Contains(text, fragment) {
			t.Errorf("prepared source does not contain %q:\n%s", fragment, text)
		}
	}
}

/// Agent:::TestControlHeadersWhileTrue lower while true to an unconditional for loop
func TestControlHeadersWhileTrue(t *testing.T) {
	source := []byte(`package main

func main() {
	while true {
		break
	}
	while (true) {
		break
	}
}
`)
	prepared, err := Prepare("main.fgo", source)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	text := squashSpaces(string(prepared.Source))
	if strings.Contains(text, "while") || strings.Contains(text, "true") {
		t.Fatalf("while true was not rewritten:\n%s", text)
	}
	if strings.Count(text, "for {") != 2 {
		t.Fatalf("while true was not lowered to unconditional for loops:\n%s", text)
	}
}

/// Agent:::TestExpressionSugar rewrite is assertions and if using
func TestExpressionSugar(t *testing.T) {
	source := []byte(`package main

func main() {
	let boxed = any("hello")
	if boxed is string {
		_ = boxed
	}
	let values = any([]int{1, 2})
	if values is int[] {
		_ = values
	}
	let ch = make(chan int, 1)
	if using (value, ok = <- ch) {
		_ = value
		_ = ok
	}
}
`)
	prepared, err := Prepare("main.fgo", source)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	text := string(prepared.Source)
	for _, fragment := range []string{"func() bool", ".(string)", ".([]int)", "value, ok := <- ch; ok"} {
		if !strings.Contains(text, fragment) {
			t.Errorf("prepared source does not contain %q:\n%s", fragment, text)
		}
	}
	if strings.Contains(text, "using") {
		t.Fatalf("using was not rewritten:\n%s", text)
	}
}

/// Agent:::TestUsingAndPredict generalize using and predict blocks
func TestUsingAndPredict(t *testing.T) {
	source := []byte(`package main

func main() {
	let values = map[string]int{"a": 1}
	if using (value, ok = values["a"]) {
		_ = value
		_ = ok
	}
	predict {
		if using (recovered = recover()) {
			_ = recovered
		}
	}
	panic("boom")
}
`)
	prepared, err := Prepare("main.fgo", source)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	text := string(prepared.Source)
	for _, fragment := range []string{
		`value, ok := values["a"]; ok`,
		"defer func()",
		"recovered := recover(); recovered != nil",
	} {
		if !strings.Contains(text, fragment) {
			t.Errorf("prepared source does not contain %q:\n%s", fragment, text)
		}
	}
	if strings.Contains(text, "using") || strings.Contains(text, "predict") {
		t.Fatalf("using/predict were not rewritten:\n%s", text)
	}
}

/// Agent:::TestDestructuring rewrite const/var/let bracket patterns
func TestDestructuring(t *testing.T) {
	source := []byte(`package main

const [left, right]: string = ["a", "b"]

function pair() returns (int, string) {
	return 1, "one"
}

function main() {
	let [first, second] = [10, "ten"]
	let [count, label: string] = [20, "twenty"]
	let [x: int, y: int] = [1, 2]
	var [p, q]: int = [3, 4]
	let [r, s] = pair()
	_, _, _, _, _, _, _, _, _, _, _ = left, right, first, second, count, label, x, y, p, q, r, s
}
`)
	prepared, err := Prepare("main.fgo", source)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	text := string(prepared.Source)
	for _, fragment := range []string{
		"const left string = \"a\"; const right string = \"b\"",
		"first, second := 10, \"ten\"",
		"var label string; count, label := 20, \"twenty\"",
		"var x int; var y int; x, y = 1, 2",
		"var p int = 3; var q int = 4",
		"r, s := pair()",
	} {
		if !strings.Contains(text, fragment) {
			t.Errorf("prepared source does not contain %q:\n%s", fragment, text)
		}
	}
	if strings.Contains(text, "let [") {
		t.Fatalf("destructuring pattern was not rewritten:\n%s", text)
	}
}

/// Agent:::TestTypeSwitchSugar rewrite switch oftype and typeof headers
func TestTypeSwitchSugar(t *testing.T) {
	source := []byte(`package main

type TickMessage from int

function update(message: any) returns (string) {
	switch oftype message {
	case TickMessage:
		return "tick"
	case null:
		return "nil"
	}
	return "other"
}

function kind(message: any) returns (string) {
	switch (typeof message) {
	case int:
		return "int"
	}
	return "other"
}
`)
	text, _ := prepareAndParseGo(t, "main.fgo", source)
	for _, expected := range []string{
		"switch message := message.(type) {",
		"switch message.(type) {",
	} {
		if !strings.Contains(text, expected) {
			t.Errorf("prepared source does not contain %q:\n%s", expected, text)
		}
	}
	if strings.Contains(text, "oftype") || strings.Contains(text, "typeof") {
		t.Fatalf("type switch sugar was not rewritten:\n%s", text)
	}
	for _, invalid := range []string{
		"package main\nfunction main() {\n\tswitch oftype {\n\t}\n}\n",
		"package main\nfunction main() {\n\tswitch oftype msg; msg > 0 {\n\t}\n}\n",
		"package main\nfunction main() {\n\tswitch typeof _ {\n\t}\n}\n",
	} {
		if _, err := Prepare("main.fgo", []byte(invalid)); err == nil {
			t.Errorf("Prepare accepted invalid type switch sugar: %s", invalid)
		}
	}
}
