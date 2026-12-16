package apidoc

import "html/template"

// FieldView is one function parameter or result.
type FieldView struct {
	Name     string
	Type     string
	Variadic bool
}

// SignatureView is one Go declaration signature with structured fields.
type SignatureView struct {
	Code       string
	Receiver   string
	Params     []FieldView
	Results    []FieldView
	TypeParams []FieldView
}

// ExampleView is one Go doc example.
type ExampleView struct {
	Name      string
	DocHTML   template.HTML
	Code      string
	Output    string
	HasOutput bool
	Unordered bool
}

// RuleView is one itsmygo rule used by an API name.
type RuleView struct {
	Text   string
	Source string
}

// NameItem describes the Go name and FGO names of one exported symbol.
type NameItem struct {
	GoName  string
	FGOName string
	Aliases []string
	Rules   []RuleView
	Note    string
}

// OverloadDecl is one declaration in a same-name group.
type OverloadDecl struct {
	Kind      string
	Receiver  string
	GoName    string
	FGOName   string
	Signature string
	Anchor    string
}

// OverloadGroup groups declarations that share one displayed API name.
type OverloadGroup struct {
	Anchor       string
	Name         string
	Declarations []OverloadDecl
}

// Entry is one documented function, method, type, constant or variable.
type Entry struct {
	UI             UIText
	Anchor         string
	Kind           string
	TitleFGO       string
	TitleGo        string
	Receiver       string
	Names          []NameItem
	PackageFGO     string
	PackageGo      string
	Signatures     []SignatureView
	DeclCode       string
	DocHTML        template.HTML
	DocSourceLabel string
	Examples       []ExampleView
	Methods        []*Entry
	Constructors   []*Entry
	OverloadAnchor string
	OverloadCount  int
}

// PackagePage is the data for one package HTML page.
type PackagePage struct {
	UI                UIText
	SourceNote        string
	ProjectName       string
	FGOName           string
	GoName            string
	ImportPath        string
	GoVersion         string
	GeneratorVersion  string
	PackageRuleText   string
	PackageRuleSource string
	PackageDoc        template.HTML
	PackageSynopsis   string
	PackageExamples   []ExampleView
	Functions         []*Entry
	Types             []*Entry
	Constants         []*Entry
	Variables         []*Entry
	Overloads         []OverloadGroup
	DocSourceLabel    string
	Official          bool
	AssetPrefix       string
	IndexHref         string
	SymbolCount       int
	RelPath           string
}

// IndexPackage is one row on the index page.
type IndexPackage struct {
	Link       string
	FGOName    string
	ImportPath string
	GoName     string
	Count      int
	Synopsis   string
	DocLabel   string
}

// IndexPage is the data for index.html.
type IndexPage struct {
	UI               UIText
	SourceNote       string
	ProjectName      string
	GoVersion        string
	GeneratorVersion string
	Packages         []IndexPackage
}
