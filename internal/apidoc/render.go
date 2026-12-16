package apidoc

import (
	"bytes"
	"embed"
	"html/template"
)

//go:embed templates/*.html
var templateFS embed.FS

//go:embed styles/tailwind.css
var styleSheet string

//go:embed licenses/LICENSE
var docsLicense string

var pageTemplates = template.Must(template.New("").Funcs(template.FuncMap{
	"highlightGo": highlightGo,
}).ParseFS(templateFS, "templates/*.html"))

/// Agent:::renderPackagePage execute the package page template
func renderPackagePage(page *PackagePage) ([]byte, error) {
	var buffer bytes.Buffer
	if err := pageTemplates.ExecuteTemplate(&buffer, "package.html", page); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

/// Agent:::renderIndex execute the index page template
func renderIndex(page *IndexPage) ([]byte, error) {
	var buffer bytes.Buffer
	if err := pageTemplates.ExecuteTemplate(&buffer, "index.html", page); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}
