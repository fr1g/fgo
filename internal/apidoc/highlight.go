package apidoc

import (
	"go/scanner"
	"go/token"
	"html"
	"html/template"
	"regexp"
	"strings"
)

var goPredeclared = map[string]bool{
	"any":        true,
	"append":     true,
	"bool":       true,
	"byte":       true,
	"cap":        true,
	"clear":      true,
	"close":      true,
	"comparable": true,
	"complex":    true,
	"complex64":  true,
	"complex128": true,
	"copy":       true,
	"delete":     true,
	"error":      true,
	"false":      true,
	"float32":    true,
	"float64":    true,
	"imag":       true,
	"int":        true,
	"int8":       true,
	"int16":      true,
	"int32":      true,
	"int64":      true,
	"iota":       true,
	"len":        true,
	"make":       true,
	"max":        true,
	"min":        true,
	"new":        true,
	"nil":        true,
	"panic":      true,
	"print":      true,
	"println":    true,
	"real":       true,
	"recover":    true,
	"rune":       true,
	"string":     true,
	"true":       true,
	"uint":       true,
	"uint8":      true,
	"uint16":     true,
	"uint32":     true,
	"uint64":     true,
	"uintptr":    true,
}

var docCodeBlockPattern = regexp.MustCompile(`(?s)<pre>(.*?)</pre>`)

/// Agent:::highlightGo escape Go source and wrap syntax tokens in spans
func highlightGo(source string) template.HTML {
	fset := token.NewFileSet()
	file := fset.AddFile("", fset.Base(), len(source))
	var lexer scanner.Scanner
	lexer.Init(file, []byte(source), nil, scanner.ScanComments)
	var output strings.Builder
	last := 0
	for {
		position, kind, literal := lexer.Scan()
		if kind == token.EOF {
			break
		}
		offset := file.Offset(position)
		if kind == token.SEMICOLON && literal == "\n" {
			continue
		}
		width := len(literal)
		if width == 0 {
			width = len(kind.String())
		}
		end := offset + width
		if offset < last || offset > len(source) {
			continue
		}
		if end > len(source) {
			end = len(source)
		}
		if offset > last {
			output.WriteString(html.EscapeString(source[last:offset]))
		}
		chunk := source[offset:end]
		class := goTokenClass(kind, literal)
		if class == "" {
			output.WriteString(html.EscapeString(chunk))
		} else {
			output.WriteString(`<span class="`)
			output.WriteString(class)
			output.WriteString(`">`)
			output.WriteString(html.EscapeString(chunk))
			output.WriteString("</span>")
		}
		last = end
	}
	if last < len(source) {
		output.WriteString(html.EscapeString(source[last:]))
	}
	return template.HTML(output.String())
}

/// Agent:::goTokenClass classify one Go token for syntax highlighting
func goTokenClass(kind token.Token, literal string) string {
	switch kind {
	case token.COMMENT:
		return "go-comment"
	case token.STRING, token.CHAR:
		return "go-string"
	case token.INT, token.FLOAT, token.IMAG:
		return "go-number"
	}
	if kind.IsKeyword() {
		return "go-keyword"
	}
	if kind == token.IDENT && goPredeclared[literal] {
		return "go-builtin"
	}
	return ""
}

/// Agent:::highlightDocHTML highlight Go code blocks emitted by go/doc/comment
func highlightDocHTML(rendered string) template.HTML {
	if !strings.Contains(rendered, "<pre>") {
		return template.HTML(rendered)
	}
	highlighted := docCodeBlockPattern.ReplaceAllStringFunc(rendered, func(block string) string {
		inner := block[len("<pre>") : len(block)-len("</pre>")]
		return "<pre>" + string(highlightGo(html.UnescapeString(inner))) + "</pre>"
	})
	return template.HTML(highlighted)
}
