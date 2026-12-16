package cli

import (
	"embed"
	"fmt"
	"go/token"
	"io/fs"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"text/template"
	"unicode"

	"github.com/fr1g/fgo/internal/fgoflags"
)

//go:embed all:templates
var templateFS embed.FS

// projectTemplate describes one built-in fgo init template.
type projectTemplate struct {
	Name        string
	Description string
	Gitignore   []string
	NextHint    string
}

// projectTemplates lists built-in templates in display order.
var projectTemplates = []projectTemplate{
	{
		Name:        "minimal",
		Description: "minimal executable FGO program",
		Gitignore:   []string{".gengo/", "/app", ".fgo/*", "!.fgo/itsmygo/"},
		NextHint:    "next: cd into the project and run fgo run dev",
	},
	{
		Name:        "library",
		Description: "reusable FGO package with tests",
		Gitignore:   []string{".gengo/", ".fgo/*", "!.fgo/itsmygo/"},
		NextHint:    "next: cd into the project and run fgo run test",
	},
}

// templateData is passed to every built-in template file.
type templateData struct {
	Module       string
	Package      string
	Mode         string
	UserLanguage string
}

/// Agent:::findProjectTemplate look up one built-in template by name
func findProjectTemplate(name string) (projectTemplate, bool) {
	for _, item := range projectTemplates {
		if item.Name == name {
			return item, true
		}
	}
	return projectTemplate{}, false
}

/// Agent:::listProjectTemplateNames return available template names in order
func listProjectTemplateNames() []string {
	names := make([]string, 0, len(projectTemplates))
	for _, item := range projectTemplates {
		names = append(names, item.Name)
	}
	return names
}

/// Agent:::renderProjectTemplate render every file of one built-in template
func renderProjectTemplate(name, module, packageName string, defaults fgoflags.Config) (map[string][]byte, error) {
	root := path.Join("templates", name)
	rendered := make(map[string][]byte)
	err := fs.WalkDir(templateFS, root, func(current string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		relative, err := filepath.Rel(filepath.FromSlash(root), filepath.FromSlash(current))
		if err != nil {
			return err
		}
		relative = strings.TrimSuffix(relative, ".tmpl")
		content, err := templateFS.ReadFile(current)
		if err != nil {
			return err
		}
		parsed, err := template.New(name + "/" + filepath.ToSlash(relative)).Parse(string(content))
		if err != nil {
			return fmt.Errorf("parse template %s: %w", current, err)
		}
		var output strings.Builder
		if err := parsed.Execute(&output, templateData{Module: module, Package: packageName, Mode: string(defaults.Mode), UserLanguage: string(defaults.Language)}); err != nil { // render placeholders
			return fmt.Errorf("render template %s: %w", current, err)
		}
		rendered[relative] = []byte(output.String())
		return nil
	})
	if err != nil {
		return nil, err
	}
	return rendered, nil
}

/// Agent:::templatePackageName derive a valid package identifier from the module
func templatePackageName(modulePath, directory string) string {
	base := path.Base(modulePath)
	if base == "." || base == "/" || base == "" {
		base = filepath.Base(directory)
	}
	var builder strings.Builder
	for _, char := range base {
		if unicode.IsLetter(char) || unicode.IsDigit(char) || char == '_' {
			builder.WriteRune(char)
		} else {
			builder.WriteRune('_')
		}
	}
	name := builder.String()
	if name == "" || name == "." || name == "/" || name == "_" {
		name = "fgoapp"
	}
	if first, _ := utf8FirstRune(name); unicode.IsDigit(first) {
		name = "pkg" + name
	}
	if token.Lookup(name).IsKeyword() {
		name = "pkg" + name
	}
	return name
}

/// Agent:::utf8FirstRune return the first rune of a non-empty string
func utf8FirstRune(value string) (rune, int) {
	for _, char := range value {
		return char, len(string(char))
	}
	return 0, 0
}

/// Agent:::sortedTemplatePaths return rendered template paths in stable order
func sortedTemplatePaths(files map[string][]byte) []string {
	paths := make([]string, 0, len(files))
	for name := range files {
		paths = append(paths, name)
	}
	sort.Strings(paths)
	return paths
}
