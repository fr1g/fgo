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
	if !strings.Contains(text, "var inputErr1 error; input, inputErr1 = read(true)") {
		t.Fatalf("reassignment catch did not declare and bind error variable:\n%s", text)
	}
	if !strings.Contains(text, "if inputErr1 != nil {") || !strings.Contains(text, "if inputErr2 != nil {") {
		t.Fatalf("reassignment catch header was not rewritten:\n%s", text)
	}
	if countLines(source) != countLines([]byte(text)) {
		t.Fatalf("line count changed: %d -> %d", countLines(source), countLines([]byte(text)))
	}
}

/// Agent:::TestCatchAfterReassignmentErrors reject mismatched reassignment catch
func TestCatchAfterReassignmentErrors(t *testing.T) {
	cases := []string{
		"package main\nfunction main() {\n    input = f()\n    catch other as err {\n    }\n}\n",
		"package main\nfunction main() {\n    a, b = f()\n    catch a as err {\n    }\n}\n",
		"package main\nfunction main() {\n    input = f()\n    catch input as input {\n    }\n}\n",
	}
	for _, source := range cases {
		if _, err := Prepare("main.fgo", []byte(source)); err == nil {
			t.Fatalf("invalid reassignment catch accepted:\n%s", source)
		}
	}
}
