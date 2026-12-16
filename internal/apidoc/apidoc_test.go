package apidoc

import (
	"context"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/fr1g/fgo/internal/fgoflags"
	"github.com/fr1g/fgo/internal/gotool"
	"github.com/fr1g/fgo/internal/itsmygo"
)

/// Agent:::writeTestFiles create files below one temp root
func writeTestFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		target := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

/// Agent:::TestGenerateEnglishInterface translate apidoc UI strings
func TestGenerateEnglishInterface(t *testing.T) {
	root := t.TempDir()
	writeTestFiles(t, root, map[string]string{
		"go.mod": "module example.com/apidocenglish\n\ngo 1.24\n",
		"demo/demo.go": `// Package demo demonstrates English API docs.
package demo

// Greet returns a greeting.
func Greet(name string) string { return "Hello, " + name }
`,
		".fgo/itsmygo/example.com/apidocenglish/demo.itsmygo": "demo = Demo\n",
	})
	registry, err := itsmygo.Load(filepath.Join(root, ".fgo", "itsmygo"))
	if err != nil {
		t.Fatalf("itsmygo.Load: %v", err)
	}
	onlyTable(t, registry, "example.com/apidocenglish/demo")
	result, err := Generate(context.Background(), Options{
		Root:             root,
		Registry:         registry,
		Runner:           testRunner(t),
		GeneratorVersion: "test",
		Language:         fgoflags.LanguageEnglish,
	})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if result.Packages != 1 {
		t.Fatalf("packages = %d", result.Packages)
	}
	index, err := os.ReadFile(filepath.Join(root, ".fgo", "docs", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile(filepath.Join(root, ".fgo", "docs", "packages", "example.com", "apidocenglish", "demo.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{
		`<html lang="en"`,
		"FGO API Docs",
		"Source note:",
		"FGO package",
		"Go import path",
		"Go source documentation",
		`href="https://fgo.vot.moe/en/"`,
	} {
		if !strings.Contains(string(index), expected) {
			t.Errorf("English index does not contain %q", expected)
		}
	}
	for _, expected := range []string{
		`<html lang="en"`,
		"FGO API Docs",
		"Go package",
		"Source note:",
		"Package documentation",
		"Functions",
		"Parameters",
		"Results",
		"Go declaration",
		"Go source documentation",
		`href="https://fgo.vot.moe/en/"`,
	} {
		if !strings.Contains(string(page), expected) {
			t.Errorf("English package page does not contain %q", expected)
		}
	}
	for _, unwanted := range []string{"来源说明", "包文档", "函数", "参数", "返回值", "Go 声明"} {
		if strings.Contains(string(page), unwanted) {
			t.Errorf("English package page still contains Chinese UI text %q", unwanted)
		}
	}
}

/// Agent:::testRunner create the local Go tool runner
func testRunner(t *testing.T) *gotool.Runner {
	t.Helper()
	runner, err := gotool.New()
	if err != nil {
		t.Fatalf("gotool.New: %v", err)
	}
	return runner
}

/// Agent:::onlyTable keep one package table for focused generation tests
func onlyTable(t *testing.T, registry *itsmygo.Registry, importPath string) {
	t.Helper()
	table := registry.Tables[importPath]
	if table == nil {
		t.Fatalf("missing registry table %s", importPath)
	}
	registry.Tables = map[string]*itsmygo.Table{importPath: table}
}

/// Agent:::TestGenerateLocalPackageDocumentation generate mapped local API docs
func TestGenerateLocalPackageDocumentation(t *testing.T) {
	root := t.TempDir()
	writeTestFiles(t, root, map[string]string{
		"go.mod": "module example.com/apidocdemo\n\ngo 1.24\n",
		"demo/demo.go": `// Package demo demonstrates API documentation.
//
// Example:
//
//	// Display a greeting.
//	value := NewGreeter("hi ")
package demo

// Greeter describes a speaker.
type Greeter struct {
	Prefix string
}

// NewGreeter creates a Greeter.
func NewGreeter(prefix string) *Greeter { return &Greeter{Prefix: prefix} }

// Greet builds a greeting such as <prefix><name>.
func (g *Greeter) Greet(name string, times int) (message string, count int) {
	return g.Prefix + name, times
}

// Describe returns a short description.
func (g *Greeter) Describe() string { return "greeter" }

// Robot is another documented type.
type Robot struct{}

// Describe returns robot information.
func (r *Robot) Describe() string { return "robot" }

// Join combines values.
func Join(values ...string) []string { return values }
`,
		"demo/example_test.go": `package demo

import "fmt"

func ExampleGreeter_Greet() {
	fmt.Println(NewGreeter("hi ").Greet("FGO", 1))
	// Output:
	// hi FGO 1
}
`,
		".fgo/itsmygo/example.com/apidocdemo/demo.itsmygo": "demo = Demo\nGreeter = Speaker\nJoin = Combine\n",
	})
	registry, err := itsmygo.Load(filepath.Join(root, ".fgo", "itsmygo"))
	if err != nil {
		t.Fatalf("itsmygo.Load: %v", err)
	}
	onlyTable(t, registry, "example.com/apidocdemo/demo")
	result, err := Generate(context.Background(), Options{
		Root:             root,
		Registry:         registry,
		Runner:           testRunner(t),
		GeneratorVersion: "test",
	})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if result.Packages != 1 {
		t.Fatalf("packages = %d", result.Packages)
	}
	pagePath := filepath.Join(root, ".fgo", "docs", "packages", "example.com", "apidocdemo", "demo.html")
	content, err := os.ReadFile(pagePath)
	if err != nil {
		t.Fatal(err)
	}
	text := string(content)
	plain := plainAPIDocText(text)
	for _, expected := range []string{
		"Demo",
		"Speaker",
		"Combine",
		"Greeter = Speaker",
		"Join = Combine",
		".fgo/itsmygo/example.com/apidocdemo/demo.itsmygo:3",
		"message",
		"count",
		"...string",
		"可变参数",
		"Go 源码文档（非标准库官方文档）",
		"itsmygo 当前只映射包级成员，方法名保持 Go 原名",
		"overload-describe",
		"hi FGO 1",
		"&lt;prefix&gt;&lt;name&gt;",
		`class="go-keyword"`,
		`class="go-builtin"`,
		`class="go-string"`,
		`class="go-number"`,
		`class="go-comment"`,
	} {
		if !strings.Contains(text, expected) {
			t.Errorf("generated page does not contain %q", expected)
		}
	}
	if strings.Contains(text, "Go 官方文档") {
		t.Errorf("project package page was marked as Go 官方文档")
	}
	projectName := filepath.Base(root)
	if !strings.Contains(text, "<title>"+projectName+" ") {
		t.Errorf("generated package page title does not contain project folder name %q", projectName)
	}
	if !strings.Contains(text, "所属："+projectName) {
		t.Errorf("generated package page navigation does not show project folder name %q", projectName)
	}
	if !strings.Contains(text, `href="https://fgo.vot.moe/"`) || !strings.Contains(text, `target="_blank"`) {
		t.Errorf("generated package page navigation does not link to the FGO syntax documentation")
	}
	if !strings.Contains(text, "underline underline-offset-2") || !strings.Contains(text, `aria-hidden="true"`) {
		t.Errorf("generated package page syntax link is not underlined with an external icon")
	}
	if !strings.Contains(text, "inline-flex shrink-0 items-center gap-1 whitespace-nowrap") {
		t.Errorf("generated package page syntax link can wrap its external icon")
	}
	if !strings.Contains(plain, "func (g *Greeter) Greet(name string, times int) (message string, count int)") {
		t.Errorf("generated package page does not preserve the Greet signature text")
	}
	if !strings.Contains(text, "fixed inset-x-0 top-0") {
		t.Errorf("generated package page does not have a fixed navigation bar")
	}
	styleContent, err := os.ReadFile(filepath.Join(root, ".fgo", "docs", "style.css"))
	if err != nil {
		t.Fatal(err)
	}
	styleText := string(styleContent)
	for _, expected := range []string{"tailwindcss", ".fixed{", "bg-fgo-header", "scroll-pt-20", "go-keyword", "go-string"} {
		if !strings.Contains(styleText, expected) {
			t.Errorf("generated style.css does not contain %q", expected)
		}
	}
	index, err := os.ReadFile(filepath.Join(root, ".fgo", "docs", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(index), "Demo") || !strings.Contains(string(index), "packages/example.com/apidocdemo/demo.html") {
		t.Fatalf("index does not link the local package page:\n%s", index)
	}
	if !strings.Contains(string(index), "<title>"+projectName+" ") {
		t.Errorf("generated index title does not contain project folder name %q", projectName)
	}
	if !strings.Contains(string(index), "所属："+projectName) {
		t.Errorf("generated index navigation does not show project folder name %q", projectName)
	}
	if !strings.Contains(string(index), `href="https://fgo.vot.moe/"`) || !strings.Contains(string(index), `target="_blank"`) {
		t.Errorf("generated index navigation does not link to the FGO syntax documentation")
	}
	licenseContent, err := os.ReadFile(filepath.Join(root, ".fgo", "docs", "LICENSE"))
	if err != nil {
		t.Fatal(err)
	}
	licenseText := string(licenseContent)
	for _, expected := range []string{
		"Copyright 2009 The Go Authors.",
		"TDesign Icons",
		"Copyright (c) 2021-present TDesign",
		"Tailwind CSS",
		"Copyright (c) Tailwind Labs, Inc.",
	} {
		if !strings.Contains(licenseText, expected) {
			t.Errorf("generated LICENSE does not contain %q", expected)
		}
	}
}

var apidocHTMLTagPattern = regexp.MustCompile(`<[^>]*>`)

/// Agent:::plainAPIDocText strip generated HTML tags for code text assertions
func plainAPIDocText(rendered string) string {
	return html.UnescapeString(apidocHTMLTagPattern.ReplaceAllString(rendered, ""))
}

/// Agent:::TestProjectTableOverridesBuiltinInDocs show project mappings in docs
func TestProjectTableOverridesBuiltinInDocs(t *testing.T) {
	root := t.TempDir()
	writeTestFiles(t, root, map[string]string{
		"go.mod":                       "module example.com/apidocoverride\n\ngo 1.24\n",
		".fgo/itsmygo/strings.itsmygo": "ToUpper = Uppercase\nToLower += Lowercase\n",
	})
	registry, err := itsmygo.Load(filepath.Join(root, ".fgo", "itsmygo"))
	if err != nil {
		t.Fatalf("itsmygo.Load: %v", err)
	}
	onlyTable(t, registry, "strings")
	output := filepath.Join(t.TempDir(), "docs")
	if _, err := Generate(context.Background(), Options{
		Root:             root,
		OutputDir:        output,
		Registry:         registry,
		Runner:           testRunner(t),
		GeneratorVersion: "test",
	}); err != nil {
		t.Fatalf("Generate: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(output, "packages", "strings.html"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(content)
	for _, expected := range []string{
		"<code>Uppercase</code>",
		"<code>ToUpper = Uppercase</code>",
		".fgo/itsmygo/strings.itsmygo:1",
		"<code>Lowercase</code>",
		"Go 官方文档",
	} {
		if !strings.Contains(text, expected) {
			t.Errorf("generated page does not contain %q", expected)
		}
	}
}

/// Agent:::TestGenerateFailureKeepsOldDocs do not replace docs on error
func TestGenerateFailureKeepsOldDocs(t *testing.T) {
	root := t.TempDir()
	writeTestFiles(t, root, map[string]string{"go.mod": "module example.com/apidocfail\n\ngo 1.24\n"})
	output := filepath.Join(root, ".fgo", "docs")
	writeTestFiles(t, root, map[string]string{".fgo/docs/index.html": "old docs"})
	rules, err := itsmygo.ParseTable("test", []byte("x = X\n"), 1, false)
	if err != nil {
		t.Fatal(err)
	}
	registry := &itsmygo.Registry{Tables: map[string]*itsmygo.Table{
		"example.com/missing/package": {ImportPath: "example.com/missing/package", Rules: rules},
	}}
	if _, err := Generate(context.Background(), Options{
		Root:             root,
		OutputDir:        output,
		Registry:         registry,
		Runner:           testRunner(t),
		GeneratorVersion: "test",
	}); err == nil {
		t.Fatal("Generate accepted an unavailable package")
	}
	content, err := os.ReadFile(filepath.Join(output, "index.html"))
	if err != nil || string(content) != "old docs" {
		t.Fatalf("old docs were not preserved: %v %q", err, content)
	}
}
