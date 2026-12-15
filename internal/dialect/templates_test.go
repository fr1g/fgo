package dialect

import (
	"strings"
	"testing"
)

/// Agent:::TestTemplateLiteralExpansion replace declared variables and preserve unknowns
func TestTemplateLiteralExpansion(t *testing.T) {
	source := []byte("package main\n\nfunction greet(name: string, count: int, ok: bool) returns string {\n    let empty = $`keep ${} ${missing} ${ name } ${}`\n    _ = empty\n    return $`hello ${name}:${count}:${ok}!`\n}\n\nfunction scope() {\n    let outer = \"out\"\n    if true {\n        let inner = \"in\"\n        Format.PrintLine($`${outer}-${inner}`)\n    }\n    Format.PrintLine($`${outer}-${inner}`)\n    Format.PrintLine($`${later}`)\n    let later = \"late\"\n    _ = later\n}\n\nfunction multiline(value: int) returns string {\n    return $`line1\nline2 ${value}`\n}\n")
	text, _ := prepareAndParseGo(t, "main.fgo", source)
	for _, expected := range []string{
		"`keep ${} ${missing} ${ name } ${}`",
		"__fgo_template_fmt.Sprint(name) + `:` + __fgo_template_fmt.Sprint(count) + `:` + __fgo_template_fmt.Sprint(ok) + `!`",
		"__fgo_template_fmt.Sprint(outer) + `-` + __fgo_template_fmt.Sprint(inner)",
		"__fgo_template_fmt.Sprint(outer) + `-${inner}`",
		"`${later}`",
		"`line1\nline2 ` + __fgo_template_fmt.Sprint(value)",
	} {
		if !strings.Contains(text, expected) {
			t.Errorf("prepared source does not contain %q\n%s", expected, text)
		}
	}
	if countLines(source) != countLines([]byte(text)) {
		t.Fatalf("line count changed: %d -> %d", countLines(source), countLines([]byte(text)))
	}
	if !strings.Contains(text, `import __fgo_template_fmt "fmt"`) {
		t.Fatalf("template fmt import was not injected:\n%s", text)
	}
}

/// Agent:::TestTemplateLiteralKeepsCommentsAndStrings ignore $ outside templates
func TestTemplateLiteralKeepsCommentsAndStrings(t *testing.T) {
	source := []byte("package main\n\n// $`comment` and $`${x}`\nfunction main() {\n    let literal = \"$`string` ${x}\"\n    _ = literal\n    let plain = $`plain text`\n    _ = plain\n}\n")
	text, _ := prepareAndParseGo(t, "main.fgo", source)
	if !strings.Contains(text, "`plain text`") {
		t.Fatalf("plain template was not reduced to raw string:\n%s", text)
	}
	if strings.Contains(text, "__fgo_template_fmt") {
		t.Fatalf("plain template should not inject fmt import:\n%s", text)
	}
	if !strings.Contains(string(source), "$`comment`") {
		t.Fatal("fixture missing comment")
	}
}

/// Agent:::TestTemplateLiteralErrors reject malformed template markers
func TestTemplateLiteralErrors(t *testing.T) {
	if _, err := Prepare("main.fgo", []byte("package main\nfunc main() {\n    let x = $ `abc`\n}\n")); err == nil {
		t.Fatal("template with whitespace after $ was accepted")
	} else if !strings.Contains(err.Error(), "template string must start with $`") {
		t.Fatalf("unexpected error: %v", err)
	}
}

/// Agent:::TestTemplateLiteralRawBlockKeepsTemplate leave raw block content untouched
func TestTemplateLiteralRawBlockKeepsTemplate(t *testing.T) {
	source := []byte("package main\n\n@`\nvar raw = `$`\n`@\n\nfunc main() {}\n")
	prepared, err := Prepare("main.fgo", source)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	restored, err := prepared.Restore(prepared.Source)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(restored), "var raw = `$`") {
		t.Fatalf("raw block template marker was changed:\n%s", restored)
	}
}

/// Agent:::TestTemplateLiteralPackageVarAndCatchScope expand package vars and catch errors
func TestTemplateLiteralPackageVarAndCatchScope(t *testing.T) {
	source := []byte("package main\n\nvar global = \"G\"\n\nfunction failOnly() throws {\n    return null\n}\n\nfunction main() {\n    catch failOnly() as err {\n        Format.PrintLine($`${global}/${err}`)\n    }\n    Format.PrintLine($`${global}/${err}`)\n}\n")
	text, _ := prepareAndParseGo(t, "main.fgo", source)
	for _, expected := range []string{
		"__fgo_template_fmt.Sprint(global) + `/` + __fgo_template_fmt.Sprint(err)",
		"__fgo_template_fmt.Sprint(global) + `/${err}`",
	} {
		if !strings.Contains(text, expected) {
			t.Errorf("prepared source does not contain %q\n%s", expected, text)
		}
	}
}

/// Agent:::TestTemplateLiteralMethodCallTemp hoist method calls into temp variables
func TestTemplateLiteralMethodCallTemp(t *testing.T) {
	source := []byte("package main\n\nfunction main() {\n    let err = makeError()\n    Format.PrintLine($`msg=${err.Error()}`)\n    Format.PrintLine($`plain=${missing.Error()}`)\n}\n")
	text, _ := prepareAndParseGo(t, "main.fgo", source)
	if !strings.Contains(text, "___temp_string_insert_placement_1 := err.Error()") {
		t.Errorf("method call was not placed in temp variable:\n%s", text)
	}
	if !strings.Contains(text, "__fgo_template_fmt.Sprint(___temp_string_insert_placement_1)") {
		t.Errorf("temp variable was not inserted:\n%s", text)
	}
	if !strings.Contains(text, "`plain=${missing.Error()}`") {
		t.Errorf("undeclared method receiver expression was not preserved:\n%s", text)
	}
}
