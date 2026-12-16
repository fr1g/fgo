package apidoc

import (
	"html"
	"strings"
	"testing"
)

/// Agent:::TestHighlightGo highlight tokens while preserving source text
func TestHighlightGo(t *testing.T) {
	source := "func Greet(name string) string {\n\t// say hello\n\treturn \"hi \" + name\n}"
	got := string(highlightGo(source))
	for _, expected := range []string{
		`<span class="go-keyword">func</span>`,
		`<span class="go-builtin">string</span>`,
		`<span class="go-comment">// say hello</span>`,
		`<span class="go-string">` + html.EscapeString(`"hi "`) + `</span>`,
		"\n\t",
	} {
		if !strings.Contains(got, expected) {
			t.Errorf("highlighted code does not contain %q:\n%s", expected, got)
		}
	}
	plain := plainAPIDocText(got)
	if plain != source {
		t.Fatalf("highlighting changed source text:\ngot:  %q\nwant: %q", plain, source)
	}
	if got := string(highlightGo(`"<script>"`)); strings.Contains(got, "<script>") {
		t.Fatalf("highlighted code did not escape HTML: %s", got)
	}
}

/// Agent:::TestHighlightDocHTML highlight code blocks in Go doc HTML
func TestHighlightDocHTML(t *testing.T) {
	rendered := `<p>Docs</p><pre>func f() int { // c` + "\n\t" + `return 1 &lt; 3` + "\n}</pre>"
	got := string(highlightDocHTML(rendered))
	for _, expected := range []string{
		`<span class="go-keyword">func</span>`,
		`<span class="go-builtin">int</span>`,
		`<span class="go-comment">// c</span>`,
		`&lt;`,
	} {
		if !strings.Contains(got, expected) {
			t.Errorf("highlighted doc block does not contain %q:\n%s", expected, got)
		}
	}
}
