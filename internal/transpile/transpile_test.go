package transpile

import (
	"strings"
	"testing"

	"github.com/fr1g/fgo/internal/itsmygo"
)

/// Agent:::testContext build a transpile context with builtin tables
func testContext(t *testing.T) *Context {
	t.Helper()
	registry, err := itsmygo.Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return NewContext("example.com/app", registry)
}

/// Agent:::TestTranspileQualifiersAndMembers rewrite both spellings
func TestTranspileQualifiersAndMembers(t *testing.T) {
	source := []byte(`package main

import (
    "fmt"
    "strconv"
    "strings"
)

function main() {
    let a = Format.Println
    let b = fmt.Println
    let c = String.ToUpper
    let d = strings.ToUpper
    let e = Text.ToInteger
    let f = strconv.Atoi
    let g = strconv.ParseInt
    _ = a
    _ = b
    _ = c
    _ = d
    _ = e
    _ = f
    _ = g
}
`)
	result, err := testContext(t).Transpile("main.fgo", source, "../main.fgo")
	if err != nil {
		t.Fatalf("Transpile: %v", err)
	}
	text := string(result.Source)
	expected := []string{
		"fgo_fmt.PrintLine",
		"fgo_strings.ToUpper",
		"fgo_strconv.ToInteger",
		"fgo_strconv.ParseInt",
		`fgo_fmt "example.com/app/fgo_std/fmt"`,
		`fgo_strings "example.com/app/fgo_std/strings"`,
		`fgo_strconv "example.com/app/fgo_std/strconv"`,
		"//line ../main.fgo:1",
	}
	for _, fragment := range expected {
		if !strings.Contains(text, fragment) {
			t.Errorf("generated source does not contain %q\n%s", fragment, text)
		}
	}
	if strings.Contains(text, "let ") {
		t.Errorf("let remained in generated source:\n%s", text)
	}
	if strings.Contains(text, "Format.Println") || strings.Contains(text, "fmt.Println") {
		t.Errorf("old selector remained in generated source:\n%s", text)
	}
}

/// Agent:::TestTranspileAliasImport keep an alias as an accepted qualifier
func TestTranspileAliasImport(t *testing.T) {
	source := []byte(`package main

import f "fmt"

function main() {
    let a = f.Println
    let b = Format.PrintLine
    _ = a
    _ = b
}
`)
	result, err := testContext(t).Transpile("main.fgo", []byte(source), "main.fgo")
	if err != nil {
		t.Fatalf("Transpile: %v", err)
	}
	text := string(result.Source)
	if !strings.Contains(text, `fgo_fmt "example.com/app/fgo_std/fmt"`) {
		t.Fatalf("wrapper import missing:\n%s", text)
	}
	if strings.Count(text, "fgo_fmt.PrintLine") != 2 {
		t.Fatalf("alias qualifiers were not rewritten:\n%s", text)
	}
	if strings.Contains(text, `import f `) {
		t.Fatalf("old alias remained:\n%s", text)
	}
}

/// Agent:::TestTranspileRawBlock preserve content after rewriting
func TestTranspileRawBlock(t *testing.T) {
	raw := "// raw comment\nfunc rawHelper() {\n    value := 42\n    _ = value\n}\n"
	source := []byte("package main\n\n@`\n" + raw + "`@\n\nimport \"fmt\"\n\nfunction main() {\n    let value = 1\n    _ = value\n}\n")
	result, err := testContext(t).Transpile("main.fgo", source, "main.fgo")
	if err != nil {
		t.Fatalf("Transpile: %v", err)
	}
	text := string(result.Source)
	if !strings.Contains(text, raw) {
		t.Fatalf("raw block content changed:\n%s", text)
	}
	if strings.Contains(text, "__FGO_RAW_") {
		t.Fatalf("raw marker leaked:\n%s", text)
	}
	if !strings.Contains(text, "func main()") {
		t.Fatalf("function keyword was not rewritten:\n%s", text)
	}
	if !strings.Contains(text, "value := 1") {
		t.Fatalf("let was not rewritten:\n%s", text)
	}
}

/// Agent:::TestTranspileShadowedQualifier do not rewrite local declarations
func TestTranspileShadowedQualifier(t *testing.T) {
	source := []byte(`package main

import "fmt"

function main() {
    _ = fmt.Println
    let Format = struct{ Println: int }{}
    _ = Format.Println
}
`)
	result, err := testContext(t).Transpile("main.fgo", source, "main.fgo")
	if err != nil {
		t.Fatalf("Transpile: %v", err)
	}
	text := string(result.Source)
	if !strings.Contains(text, "fgo_fmt.PrintLine") {
		t.Fatalf("package qualifier was not rewritten:\n%s", text)
	}
	if !strings.Contains(text, "Format.Println") {
		t.Fatalf("local selector was incorrectly rewritten:\n%s", text)
	}
}

/// Agent:::TestTranspileUnknownMember reject unknown package members
func TestTranspileUnknownMember(t *testing.T) {
	source := []byte("package main\n\nimport \"fmt\"\n\nfunction main() {\n    Format.NoSuchMember()\n}\n")
	_, err := testContext(t).Transpile("main.fgo", source, "main.fgo")
	if err == nil {
		t.Fatal("expected unknown member error")
	}
	if !strings.Contains(err.Error(), "NoSuchMember") {
		t.Fatalf("unexpected error: %v", err)
	}
}

/// Agent:::TestTranspileDotAndBlankImports leave them unchanged
func TestTranspileDotAndBlankImports(t *testing.T) {
	source := []byte(`package main

import (
    . "fmt"
    _ "strings"
)

function main() {
    Println("dot import")
}
`)
	result, err := testContext(t).Transpile("main.fgo", source, "main.fgo")
	if err != nil {
		t.Fatalf("Transpile: %v", err)
	}
	text := string(result.Source)
	if !strings.Contains(text, `. "fmt"`) || !strings.Contains(text, `_ "strings"`) {
		t.Fatalf("dot or blank import was changed:\n%s", text)
	}
	if strings.Contains(text, "fgo_std") {
		t.Fatalf("dot/blank imports unexpectedly generated wrappers:\n%s", text)
	}
}

/// Agent:::TestTranspileRejectsDirectWrapperImport reject wrapper-path imports
func TestTranspileRejectsDirectWrapperImport(t *testing.T) {
	source := []byte("package main\n\nimport \"example.com/app/fgo_std/fmt\"\n\nfunction main() {}\n")
	if _, err := testContext(t).Transpile("main.fgo", source, "main.fgo"); err == nil {
		t.Fatal("expected direct wrapper import error")
	}
}

/// Agent:::TestTranspileAmbiguousOriginalQualifier handle shared Go package names
func TestTranspileAmbiguousOriginalQualifier(t *testing.T) {
	failing := []byte(`package main

import (
    "crypto/rand"
    "math/rand"
)

function main() {
    _ = rand.Intn(10)
}
`)
	if _, err := testContext(t).Transpile("main.fgo", failing, "main.fgo"); err == nil {
		t.Fatal("expected ambiguous qualifier error")
	} else if !strings.Contains(err.Error(), "ambiguous") {
		t.Fatalf("unexpected error: %v", err)
	}

	working := []byte(`package main

import (
    "crypto/rand"
    "math/rand"
)

function main() {
    _ = SecureRandom.Read
    _ = Random.Intn
}
`)
	result, err := testContext(t).Transpile("main.fgo", working, "main.fgo")
	if err != nil {
		t.Fatalf("Transpile with display names: %v", err)
	}
	text := string(result.Source)
	for _, fragment := range []string{"fgo_crypto_rand.Read", "fgo_math_rand.Intn"} {
		if !strings.Contains(text, fragment) {
			t.Errorf("generated source does not contain %q\n%s", fragment, text)
		}
	}
}

/// Agent:::TestTranspileRawOriginalImports keep original imports for raw Go
func TestTranspileRawOriginalImports(t *testing.T) {
	source := []byte(strings.Join([]string{
		"package main",
		"",
		`import "fmt"`,
		"",
		"function main() {",
		"\tlet message = \"hello\"",
		"\tFormat.PrintLine(message)",
		"\t@`",
		"\tfmt.Println(message + \" raw\")",
		"\t`@",
		"}",
		"",
	}, "\n"))
	result, err := testContext(t).Transpile("main.fgo", source, "main.fgo")
	if err != nil {
		t.Fatalf("Transpile: %v", err)
	}
	text := string(result.Source)
	for _, fragment := range []string{
		`fgo_fmt "example.com/app/fgo_std/fmt"`,
		`fmt "fmt"`,
		`fmt.Println(message + " raw")`,
		"var _ = fgo_fmt.",
		"var _ = fmt.",
	} {
		if !strings.Contains(text, fragment) {
			t.Errorf("generated source does not contain %q\n%s", fragment, text)
		}
	}
}

/// Agent:::TestTranspileRawAliasImport preserve the source import alias
func TestTranspileRawAliasImport(t *testing.T) {
	source := []byte(strings.Join([]string{
		"package main",
		"",
		`import f "fmt"`,
		"",
		"function main() {",
		"\tFormat.PrintLine(\"fgo\")",
		"\t@`",
		"\tf.Println(\"raw alias\")",
		"\t`@",
		"}",
		"",
	}, "\n"))
	result, err := testContext(t).Transpile("main.fgo", source, "main.fgo")
	if err != nil {
		t.Fatalf("Transpile: %v", err)
	}
	text := string(result.Source)
	for _, fragment := range []string{`f "fmt"`, `f.Println("raw alias")`, "var _ = f."} {
		if !strings.Contains(text, fragment) {
			t.Errorf("generated source does not contain %q\n%s", fragment, text)
		}
	}
}

/// Agent:::TestTranspileRawDuplicateOriginalNames reject ambiguous raw imports
func TestTranspileRawDuplicateOriginalNames(t *testing.T) {
	source := []byte(strings.Join([]string{
		"package main",
		"",
		"import (",
		`	"crypto/rand"`,
		`	"math/rand"`,
		")",
		"",
		"function main() {",
		"\t_ = Random.Intn",
		"\t_ = SecureRandom.Read",
		"\t@`",
		"\t_ = rand.Intn",
		"\t`@",
		"}",
		"",
	}, "\n"))
	if _, err := testContext(t).Transpile("main.fgo", source, "main.fgo"); err == nil {
		t.Fatal("expected duplicate original import name error")
	} else if !strings.Contains(err.Error(), "raw blocks need distinct original import names") {
		t.Fatalf("unexpected error: %v", err)
	}
}

/// Agent:::TestTranspileWildErrorCapture single assignment captures and prints error
func TestTranspileWildErrorCapture(t *testing.T) {
	source := []byte(`package main

import "fmt"

function read(ok: bool) returns (value: string) throws err {
    if !ok {
        return "fallback", Format.ErrorFormatted("bad read")
    }
    return "ok"
}

function main() {
    var string s
    s = read(true)
    Format.PrintLine(s)
    s = read(false)
    Format.PrintLine(s)
}
`)
	result, err := testContext(t).Transpile("main.fgo", source, "main.fgo")
	if err != nil {
		t.Fatalf("Transpile: %v", err)
	}
	text := string(result.Source)
	for _, fragment := range []string{
		"var ___temp_wild_error_1 error; s, ___temp_wild_error_1 = read(true); if ___temp_wild_error_1 != nil { fgo_fmt.PrintLine(___temp_wild_error_1) }",
		"var ___temp_wild_error_2 error; s, ___temp_wild_error_2 = read(false); if ___temp_wild_error_2 != nil { fgo_fmt.PrintLine(___temp_wild_error_2) }",
	} {
		if !strings.Contains(text, fragment) {
			t.Errorf("generated source does not contain %q\n%s", fragment, text)
		}
	}
}

/// Agent:::TestTranspileWildErrorInjectsFmt add fmt wrapper when missing
func TestTranspileWildErrorInjectsFmt(t *testing.T) {
	source := []byte(`package main

function read() returns (value: string) throws err {
    return "ok", null
}

function main() {
    var string s
    s = read()
    _ = s
}
`)
	result, err := testContext(t).Transpile("main.fgo", source, "main.fgo")
	if err != nil {
		t.Fatalf("Transpile: %v", err)
	}
	text := string(result.Source)
	if !strings.Contains(text, "___temp_wild_error_1") {
		t.Fatalf("wild error temp was not generated:\n%s", text)
	}
	if !strings.Contains(text, `import fgo_fmt "example.com/app/fgo_std/fmt"`) {
		t.Errorf("fmt wrapper import was not injected:\n%s", text)
	}
}

/// Agent:::TestTranspileErrorShowsSourceLine include source line on transpile errors
func TestTranspileErrorShowsSourceLine(t *testing.T) {
	source := []byte("package main\n\nimport { Format }\n\nfunction main() {\n    Format.NoSuchMember(\"x\")\n}\n")
	_, err := testContext(t).Transpile("main.fgo", source, "main.fgo")
	if err == nil {
		t.Fatal("expected transpile error")
	}
	if !strings.Contains(err.Error(), "Format.NoSuchMember") {
		t.Fatalf("transpile error does not show source line:\n%s", err.Error())
	}
}
