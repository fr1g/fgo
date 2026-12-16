package dialect

import (
	"strings"
	"testing"
)

/// Agent:::TestCatchAfterReassignment rewrite catch following x = call()
func TestCatchAfterReassignment(t *testing.T) {
	source := []byte(`package main

function read(ok: bool) returns (value: string) throws err {
    if !ok {
        return "fallback", null
    }
    return "ok"
}

function main() {
    var string input
    input = read(true)
    catch input as inputErr1 {
        Format.PrintLine(inputErr1)
    }
    input = read(false)
    catch input as inputErr2 {
        Format.PrintLine(inputErr2)
    }
}
`)
	text, _ := prepareAndParseGo(t, "main.fgo", source)
	if !strings.Contains(text, "var ___temp_err error; input, ___temp_err = read(true)") {
		t.Fatalf("reassignment catch did not use hidden temp variable:\n%s", text)
	}
	if !strings.Contains(text, "if inputErr1 := ___temp_err; inputErr1 != nil {") || !strings.Contains(text, "if inputErr2 := ___temp_err_2; inputErr2 != nil {") {
		t.Fatalf("reassignment catch header was not rewritten:\n%s", text)
	}
	if strings.Contains(text, "var inputErr1 error") || strings.Contains(text, "var inputErr2 error") {
		t.Fatalf("reassignment catch declared user error variable in outer scope:\n%s", text)
	}
	if countLines(source) != countLines([]byte(text)) {
		t.Fatalf("line count changed: %d -> %d", countLines(source), countLines([]byte(text)))
	}
}

/// Agent:::TestCatchAfterReassignmentErrors reject mismatched reassignment catch
func TestCatchAfterReassignmentErrors(t *testing.T) {
	cases := []string{
		"package main\nfunction main() {\n    input = f()\n    catch other as err {\n    }\n}\n",
		"package main\nfunction main() {\n    input = f()\n    catch input as input {\n    }\n}\n",
	}
	for _, source := range cases {
		if _, err := Prepare("main.fgo", []byte(source)); err == nil {
			t.Fatalf("invalid reassignment catch accepted:\n%s", source)
		}
	}
}

/// Agent:::TestCatchAfterReassignmentMultiValue rewrite multi-value reassignment catch
func TestCatchAfterReassignmentMultiValue(t *testing.T) {
	source := []byte(`package main

function multi() returns (a: string, b: int) throws err {
    return "ok", 1
}

function main() {
    var string a
    var int b
    a, b = multi()
    catch a as err {
        Format.PrintLine(err)
    }
    Format.PrintLine(a, b)
}
`)
	text, _ := prepareAndParseGo(t, "main.fgo", source)
	if !strings.Contains(text, "var ___temp_err error; a, b, ___temp_err = multi()") {
		t.Fatalf("multi-value reassignment catch did not append hidden temp:\n%s", text)
	}
	if !strings.Contains(text, "if err := ___temp_err; err != nil {") {
		t.Fatalf("multi-value reassignment catch header was not rewritten:\n%s", text)
	}
}

/// Agent:::TestCatchAfterReassignmentUsesHiddenTemps isolate error variable in catch scope
func TestCatchAfterReassignmentUsesHiddenTemps(t *testing.T) {
	source := []byte(`package main

function first() returns (value: string) throws err {
    return "a"
}

function second() returns (value: string) throws err {
    return "b"
}

function main() {
    var string a
    var string b
    a = first()
    catch a as err {
        Format.PrintLine(err)
    }
    b = second()
    catch b as err {
        Format.PrintLine(err)
    }
}
`)
	text, _ := prepareAndParseGo(t, "main.fgo", source)
	if strings.Contains(text, "var err error") {
		t.Fatalf("reassignment catch declared err in outer scope:\n%s", text)
	}
	for _, expected := range []string{
		"var ___temp_err error; a, ___temp_err = first()",
		"if err := ___temp_err; err != nil {",
		"var ___temp_err_2 error; b, ___temp_err_2 = second()",
		"if err := ___temp_err_2; err != nil {",
	} {
		if !strings.Contains(text, expected) {
			t.Fatalf("prepared source missing %q:\n%s", expected, text)
		}
	}
}

/// Agent:::TestCatchAfterReassignmentAllowsUserErrVariable keep user err variable usable
func TestCatchAfterReassignmentAllowsUserErrVariable(t *testing.T) {
	source := []byte(`package main

function first() returns (value: string) throws err {
    return "a"
}

function main() {
    var string a
    var string err = "mine"
    Format.PrintLine(err)
    a = first()
    catch a as err {
        Format.PrintLine(err)
    }
    Format.PrintLine(err)
}
`)
	text, _ := prepareAndParseGo(t, "main.fgo", source)
	if strings.Contains(text, "var err error") {
		t.Fatalf("reassignment catch overwrote user err variable:\n%s", text)
	}
	if !strings.Contains(text, "var ___temp_err error; a, ___temp_err = first()") {
		t.Fatalf("reassignment catch did not use hidden temp variable:\n%s", text)
	}
	if !strings.Contains(text, "if err := ___temp_err; err != nil {") {
		t.Fatalf("reassignment catch did not scope error variable to catch block:\n%s", text)
	}
}
