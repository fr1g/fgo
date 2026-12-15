package dialect

import (
	"strings"
	"testing"
)

/// Agent:::TestOutArgumentRewritesToAddressOf translate out arguments into &
func TestOutArgumentRewritesToAddressOf(t *testing.T) {
	source := []byte("package main\n\nfunction main() {\n    var int n\n    var string text\n    let count, err = Format.CollectTextParsed(\"42 hello\", out n, out text)\n    if err != null {\n        panic(err)\n    }\n    Format.PrintLine(count, n, text)\n}\n")
	text, _ := prepareAndParseGo(t, "main.fgo", source)
	if strings.Contains(text, "out n") || strings.Contains(text, "out text") {
		t.Fatalf("out keyword remained in prepared source:\n%s", text)
	}
	if !strings.Contains(text, "CollectTextParsed(\"42 hello\", &") {
		t.Fatalf("out argument was not rewritten to address-of:\n%s", text)
	}
	if !strings.Contains(text, "&   n") || !strings.Contains(text, "&   text") {
		t.Fatalf("out targets were not preserved as addressable expressions:\n%s", text)
	}
}

/// Agent:::TestOutArgumentSupportsSelectorsAndIndexes rewrite addressable targets
func TestOutArgumentSupportsSelectorsAndIndexes(t *testing.T) {
	source := []byte("package main\n\nfunction main() {\n    var box: Box\n    var values: int[]\n    take(out box.Value, out values[0])\n}\n")
	text, _ := prepareAndParseGo(t, "main.fgo", source)
	if !strings.Contains(text, "&   box.Value") || !strings.Contains(text, "&   values[0]") {
		t.Fatalf("selector/index out targets were not rewritten:\n%s", text)
	}
}

/// Agent:::TestOutArgumentRejectsNonCallPositions reject out outside call arguments
func TestOutArgumentRejectsNonCallPositions(t *testing.T) {
	for _, source := range []string{
		"package main\n\nfunction main() {\n    let handler = out target\n}\n",
		"package main\n\nfunction main() {\n    target := out value\n}\n",
		"package main\n\nfunction main() {\n    handled = out target\n}\n",
	} {
		_, err := Prepare("main.fgo", []byte(source))
		if err == nil {
			t.Fatalf("out outside call argument position was accepted:\n%s", source)
		}
		if !strings.Contains(err.Error(), "out") {
			t.Fatalf("unexpected out error: %v", err)
		}
	}
}
