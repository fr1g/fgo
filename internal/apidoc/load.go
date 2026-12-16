package apidoc

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/doc"
	"go/format"
	"go/parser"
	"go/token"
	"html/template"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/fr1g/fgo/internal/fgoflags"
	"github.com/fr1g/fgo/internal/goload"
	"github.com/fr1g/fgo/internal/gotool"
	"github.com/fr1g/fgo/internal/itsmygo"
)

// Options configure one API documentation generation run.
type Options struct {
	Root             string
	OutputDir        string
	Registry         *itsmygo.Registry
	Runner           *gotool.Runner
	GeneratorVersion string
	Language         fgoflags.Language
}

// Result summarizes a generated documentation tree.
type Result struct {
	OutputDir string
	Packages  int
	Files     int
}

type goListPackage struct {
	Dir          string
	ImportPath   string
	Name         string
	GoFiles      []string
	CgoFiles     []string
	TestGoFiles  []string
	XTestGoFiles []string
	Standard     bool
}

/// Agent:::Generate build the API documentation tree for a project registry
func Generate(ctx context.Context, options Options) (*Result, error) {
	if options.Registry == nil {
		return nil, fmt.Errorf("apidoc requires an itsmygo registry")
	}
	if options.Runner == nil {
		return nil, fmt.Errorf("apidoc requires a Go toolchain runner")
	}
	root := options.Root
	if root == "" {
		return nil, fmt.Errorf("apidoc requires a project root")
	}
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	output := options.OutputDir
	if output == "" {
		output = filepath.Join(root, ".fgo", "docs")
	}
	output, err = filepath.Abs(output)
	if err != nil {
		return nil, err
	}
	projectName := filepath.Base(root)
	if projectName == "" || projectName == "." || projectName == string(filepath.Separator) {
		projectName = "FGO"
	}
	language := options.Language
	if language == "" {
		language = fgoflags.LanguageChinese
	}

	goVersion, err := loadGoVersion(ctx, options.Runner, root)
	if err != nil {
		return nil, err
	}
	importer, err := goload.New(options.Runner.GoPath, root)
	if err != nil {
		return nil, err
	}
	tablePaths := options.Registry.TablePaths()
	sort.Strings(tablePaths)
	if len(tablePaths) == 0 {
		return nil, fmt.Errorf("no itsmygo package tables are available")
	}
	metadata, err := listGoPackages(ctx, options.Runner, root, tablePaths)
	if err != nil {
		return nil, err
	}
	pages := make([]*PackagePage, 0, len(tablePaths))
	for _, tablePath := range tablePaths {
		meta, ok := metadata[tablePath]
		if !ok {
			return nil, fmt.Errorf("go list did not return package %s", tablePath)
		}
		plan, err := itsmygo.PlanPackage(options.Registry, tablePath, importer)
		if err != nil {
			return nil, fmt.Errorf("load itsmygo table %s: %w", tablePath, err)
		}
		if plan == nil {
			return nil, fmt.Errorf("no itsmygo table for package %s", tablePath)
		}
		page, err := buildPackagePage(meta, plan, goVersion, options.GeneratorVersion, language)
		if err != nil {
			return nil, fmt.Errorf("build API docs for %s: %w", tablePath, err)
		}
		page.ProjectName = projectName
		pages = append(pages, page)
	}
	return writeSite(output, projectName, language, goVersion, options.GeneratorVersion, pages)
}

/// Agent:::loadGoVersion read the Go toolchain version used for the docs
func loadGoVersion(ctx context.Context, runner *gotool.Runner, root string) (string, error) {
	output, err := runner.Output(ctx, root, "env", "GOVERSION")
	if err != nil {
		return "", fmt.Errorf("read Go toolchain version: %w", err)
	}
	version := strings.TrimSpace(string(output))
	if version == "" {
		return "", fmt.Errorf("Go toolchain reported an empty version")
	}
	return version, nil
}

/// Agent:::listGoPackages locate every table package with go list
func listGoPackages(ctx context.Context, runner *gotool.Runner, root string, paths []string) (map[string]goListPackage, error) {
	args := append([]string{"list", "-json"}, paths...)
	output, err := runner.Output(ctx, root, args...)
	if err != nil {
		return nil, fmt.Errorf("load Go packages for API docs: %w", err)
	}
	decoder := json.NewDecoder(bytes.NewReader(output))
	result := make(map[string]goListPackage, len(paths))
	for {
		var metadata goListPackage
		err := decoder.Decode(&metadata)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("parse go list output: %w", err)
		}
		result[metadata.ImportPath] = metadata
	}
	for _, tablePath := range paths {
		if _, ok := result[tablePath]; !ok {
			return nil, fmt.Errorf("go list did not return package %s", tablePath)
		}
	}
	return result, nil
}

/// Agent:::loadPackageDocs extract Go documentation and declaration ASTs
func loadPackageDocs(metadata goListPackage) (*doc.Package, *token.FileSet, error) {
	fset := token.NewFileSet()
	files := make([]*ast.File, 0)
	seen := map[string]bool{}
	groups := [][]string{metadata.GoFiles, metadata.CgoFiles, metadata.TestGoFiles, metadata.XTestGoFiles}
	for _, group := range groups {
		for _, name := range group {
			if seen[name] {
				continue
			}
			seen[name] = true
			file, err := parser.ParseFile(fset, filepath.Join(metadata.Dir, name), nil, parser.ParseComments)
			if err != nil {
				return nil, nil, fmt.Errorf("parse %s: %w", filepath.Join(metadata.Dir, name), err)
			}
			files = append(files, file)
		}
	}
	documentation, err := doc.NewFromFiles(fset, files, metadata.ImportPath, doc.PreserveAST)
	if err != nil {
		return nil, nil, fmt.Errorf("extract Go docs: %w", err)
	}
	return documentation, fset, nil
}

/// Agent:::buildPackagePage create the HTML model for one package
func buildPackagePage(metadata goListPackage, plan *itsmygo.Plan, goVersion, generatorVersion string, language fgoflags.Language) (*PackagePage, error) {
	documentation, fset, err := loadPackageDocs(metadata)
	if err != nil {
		return nil, err
	}
	ui := uiFor(language)
	relPath, err := packagePageRelPath(plan.ImportPath)
	if err != nil {
		return nil, err
	}
	label := ui.DocSource
	if metadata.Standard {
		label = ui.DocOfficial
	}
	page := &PackagePage{
		UI:               ui,
		SourceNote:       packageSourceNote(language, label, metadata.Standard),
		FGOName:          plan.DisplayName,
		GoName:           plan.GoName,
		ImportPath:       plan.ImportPath,
		GoVersion:        goVersion,
		GeneratorVersion: generatorVersion,
		DocSourceLabel:   label,
		Official:         metadata.Standard,
		PackageDoc:       renderDoc(documentation, documentation.Doc),
		PackageSynopsis:  doc.Synopsis(documentation.Doc),
		PackageExamples:  buildExamples(language, fset, documentation, documentation.Examples),
		RelPath:          filepath.ToSlash(relPath),
		AssetPrefix:      strings.Repeat("../", strings.Count(filepath.ToSlash(relPath), "/")),
	}
	page.IndexHref = page.AssetPrefix + "index.html"
	page.PackageRuleText = ui.KeepGoPackageName
	if plan.PackageRule != nil {
		page.PackageRuleText = plan.PackageRule.Text
		page.PackageRuleSource = plan.PackageRule.Source()
	}
	anchors := newAnchorAllocator()
	seenFunctions := map[token.Pos]bool{}
	allFunctions := make([]*Entry, 0)
	pkgContext := packageContext{plan: plan, packageFGO: plan.DisplayName, packageGo: plan.ImportPath, language: language, ui: ui}
	for _, function := range documentation.Funcs {
		entry, err := buildFunctionEntry(fset, documentation, plan, function, ui.FunctionKind, pkgContext, anchors)
		if err != nil {
			return nil, err
		}
		seenFunctions[function.Decl.Pos()] = true
		page.Functions = append(page.Functions, entry)
		allFunctions = append(allFunctions, entry)
	}
	for _, typ := range documentation.Types {
		typeEntry, err := buildTypeEntry(fset, documentation, plan, typ, pkgContext, anchors)
		if err != nil {
			return nil, err
		}
		for _, constructor := range typ.Funcs {
			if constructor.Decl != nil && seenFunctions[constructor.Decl.Pos()] {
				continue
			}
			entry, err := buildFunctionEntry(fset, documentation, plan, constructor, ui.ConstructorKind, pkgContext, anchors)
			if err != nil {
				return nil, err
			}
			if constructor.Decl != nil {
				seenFunctions[constructor.Decl.Pos()] = true
			}
			typeEntry.Constructors = append(typeEntry.Constructors, entry)
			allFunctions = append(allFunctions, entry)
		}
		for _, method := range typ.Methods {
			entry, err := buildMethodEntry(fset, documentation, plan, method, pkgContext, anchors)
			if err != nil {
				return nil, err
			}
			typeEntry.Methods = append(typeEntry.Methods, entry)
			allFunctions = append(allFunctions, entry)
		}
		sortEntries(typeEntry.Constructors)
		sortEntries(typeEntry.Methods)
		page.Types = append(page.Types, typeEntry)
	}
	page.Constants, err = buildValueEntries(fset, documentation, plan, collectValues(documentation, "const"), ui.ConstantKind, pkgContext, anchors)
	if err != nil {
		return nil, err
	}
	page.Variables, err = buildValueEntries(fset, documentation, plan, collectValues(documentation, "var"), ui.VariableKind, pkgContext, anchors)
	if err != nil {
		return nil, err
	}
	sortEntries(page.Functions)
	sortEntries(page.Types)
	sortEntries(page.Constants)
	sortEntries(page.Variables)
	page.Overloads = buildOverloadGroups(allFunctions, anchors)
	page.SymbolCount = symbolCount(page)
	for _, entry := range page.Functions {
		setEntrySourceLabel(entry, label)
	}
	for _, entry := range page.Types {
		setEntrySourceLabel(entry, label)
	}
	for _, entry := range page.Constants {
		setEntrySourceLabel(entry, label)
	}
	for _, entry := range page.Variables {
		setEntrySourceLabel(entry, label)
	}
	return page, nil
}

/// Agent:::setEntrySourceLabel assign the package doc source label recursively
func setEntrySourceLabel(entry *Entry, label string) {
	if entry == nil {
		return
	}
	entry.DocSourceLabel = label
	for _, child := range entry.Constructors {
		setEntrySourceLabel(child, label)
	}
	for _, child := range entry.Methods {
		setEntrySourceLabel(child, label)
	}
}

type packageContext struct {
	plan       *itsmygo.Plan
	packageFGO string
	packageGo  string
	language   fgoflags.Language
	ui         UIText
}

/// Agent:::buildFunctionEntry convert one Go function declaration to a page entry
func buildFunctionEntry(fset *token.FileSet, documentation *doc.Package, plan *itsmygo.Plan, function *doc.Func, kind string, context packageContext, anchors *anchorAllocator) (*Entry, error) {
	name := mappingName(context.language, plan, function.Name)
	entry := &Entry{
		UI:         context.ui,
		Anchor:     anchors.allocate(kind + "-" + name.GoName),
		Kind:       kind,
		TitleFGO:   name.FGOName,
		TitleGo:    function.Name,
		Names:      []NameItem{name},
		PackageFGO: context.packageFGO,
		PackageGo:  context.packageGo,
		DocHTML:    renderDoc(documentation, function.Doc),
		Examples:   buildExamples(context.language, fset, documentation, function.Examples),
	}
	signature, err := buildSignature(fset, function.Decl, function.Recv)
	if err != nil {
		return nil, err
	}
	entry.Signatures = []SignatureView{signature}
	return entry, nil
}

/// Agent:::buildMethodEntry convert one type method to a page entry
func buildMethodEntry(fset *token.FileSet, documentation *doc.Package, plan *itsmygo.Plan, method *doc.Func, context packageContext, anchors *anchorAllocator) (*Entry, error) {
	name := methodName(context.language, method.Name)
	entry := &Entry{
		UI:         context.ui,
		Anchor:     anchors.allocate("method-" + method.Recv + "-" + method.Name),
		Kind:       context.ui.MethodKind,
		TitleFGO:   method.Recv + "." + name.FGOName,
		TitleGo:    method.Recv + "." + method.Name,
		Receiver:   method.Recv,
		Names:      []NameItem{name},
		PackageFGO: context.packageFGO,
		PackageGo:  context.packageGo,
		DocHTML:    renderDoc(documentation, method.Doc),
		Examples:   buildExamples(context.language, fset, documentation, method.Examples),
	}
	signature, err := buildSignature(fset, method.Decl, method.Recv)
	if err != nil {
		return nil, err
	}
	entry.Signatures = []SignatureView{signature}
	return entry, nil
}

/// Agent:::buildTypeEntry convert one exported type and its declarations
func buildTypeEntry(fset *token.FileSet, documentation *doc.Package, plan *itsmygo.Plan, typ *doc.Type, context packageContext, anchors *anchorAllocator) (*Entry, error) {
	name := mappingName(context.language, plan, typ.Name)
	entry := &Entry{
		UI:         context.ui,
		Anchor:     anchors.allocate("type-" + name.GoName),
		Kind:       context.ui.TypeKind,
		TitleFGO:   name.FGOName,
		TitleGo:    typ.Name,
		Names:      []NameItem{name},
		PackageFGO: context.packageFGO,
		PackageGo:  context.packageGo,
		DocHTML:    renderDoc(documentation, typ.Doc),
		Examples:   buildExamples(context.language, fset, documentation, typ.Examples),
	}
	if typ.Decl != nil {
		code, err := declarationCode(fset, typ.Decl)
		if err != nil {
			return nil, err
		}
		entry.DeclCode = code
	}
	return entry, nil
}

/// Agent:::mappingName resolve the effective FGO mapping for one Go name
func mappingName(language fgoflags.Language, plan *itsmygo.Plan, goName string) NameItem {
	item := NameItem{GoName: goName, FGOName: goName}
	if mapped, ok := plan.Final[goName]; ok {
		item.FGOName = mapped
	}
	seenAliases := map[string]bool{}
	for _, alias := range plan.Aliases[goName] {
		if alias == item.FGOName || seenAliases[alias] {
			continue
		}
		seenAliases[alias] = true
		item.Aliases = append(item.Aliases, alias)
	}
	seenRules := map[string]bool{}
	addRule := func(rule itsmygo.Rule) {
		key := rule.Text + "\x00" + rule.Source()
		if seenRules[key] {
			return
		}
		seenRules[key] = true
		item.Rules = append(item.Rules, RuleView{Text: rule.Text, Source: rule.Source()})
	}
	if item.FGOName != goName {
		if rule, ok := plan.MemberRules[goName]; ok {
			addRule(rule)
		}
	} else if rule, ok := plan.MemberRules[goName]; ok && !rule.Alias {
		addRule(rule)
	}
	for _, alias := range item.Aliases {
		if rule, ok := plan.AliasRules[alias]; ok {
			addRule(rule)
		}
	}
	if len(item.Rules) == 0 {
		item.Note = uiFor(language).UnnamedNote
	}
	return item
}

/// Agent:::methodName describe a method name that itsmygo does not map
func methodName(language fgoflags.Language, name string) NameItem {
	return NameItem{
		GoName:  name,
		FGOName: name,
		Note:    uiFor(language).MethodNote,
	}
}

/// Agent:::buildSignature format one declaration and split its fields
func buildSignature(fset *token.FileSet, declaration *ast.FuncDecl, receiver string) (SignatureView, error) {
	view := SignatureView{Receiver: receiver}
	if declaration == nil {
		return view, nil
	}
	copyDecl := *declaration
	copyDecl.Doc = nil
	copyDecl.Body = nil
	code, err := nodeText(fset, &copyDecl)
	if err != nil {
		return view, err
	}
	view.Code = code
	if declaration.Type.Params != nil {
		view.Params, err = flattenFields(fset, declaration.Type.Params)
		if err != nil {
			return view, err
		}
	}
	if declaration.Type.Results != nil {
		view.Results, err = flattenFields(fset, declaration.Type.Results)
		if err != nil {
			return view, err
		}
	}
	if declaration.Type.TypeParams != nil {
		view.TypeParams, err = flattenFields(fset, declaration.Type.TypeParams)
		if err != nil {
			return view, err
		}
	}
	return view, nil
}

/// Agent:::flattenFields expand grouped AST fields into individual fields
func flattenFields(fset *token.FileSet, fields *ast.FieldList) ([]FieldView, error) {
	result := make([]FieldView, 0)
	if fields == nil {
		return result, nil
	}
	for _, field := range fields.List {
		typeText, err := nodeText(fset, field.Type)
		if err != nil {
			return nil, err
		}
		_, variadic := field.Type.(*ast.Ellipsis)
		if len(field.Names) == 0 {
			result = append(result, FieldView{Type: typeText, Variadic: variadic})
			continue
		}
		for _, name := range field.Names {
			result = append(result, FieldView{Name: name.Name, Type: typeText, Variadic: variadic})
		}
	}
	return result, nil
}

/// Agent:::declarationCode format a type or value declaration
func declarationCode(fset *token.FileSet, declaration *ast.GenDecl) (string, error) {
	if declaration == nil {
		return "", nil
	}
	copyDecl := *declaration
	copyDecl.Doc = nil
	return nodeText(fset, &copyDecl)
}

/// Agent:::nodeText format one Go AST node without comments
func nodeText(fset *token.FileSet, node any) (string, error) {
	var buffer bytes.Buffer
	if err := format.Node(&buffer, fset, node); err != nil {
		return "", err
	}
	return strings.TrimSpace(buffer.String()), nil
}

/// Agent:::renderDoc turn Go doc comment text into HTML
func renderDoc(documentation *doc.Package, text string) template.HTML {
	if documentation == nil || strings.TrimSpace(text) == "" {
		return ""
	}
	parsed := documentation.Parser().Parse(text)
	return highlightDocHTML(string(documentation.Printer().HTML(parsed)))
}

/// Agent:::buildExamples convert Go documentation examples for HTML
func buildExamples(language fgoflags.Language, fset *token.FileSet, documentation *doc.Package, examples []*doc.Example) []ExampleView {
	result := make([]ExampleView, 0, len(examples))
	ui := uiFor(language)
	for _, example := range examples {
		name := example.Name
		if example.Suffix != "" {
			if name == "" {
				name = example.Suffix
			} else {
				name += " (" + example.Suffix + ")"
			}
		}
		if name == "" {
			name = ui.ExampleDefault
		}
		view := ExampleView{
			Name:      name,
			DocHTML:   renderDoc(documentation, example.Doc),
			Output:    example.Output,
			HasOutput: example.Output != "",
			Unordered: example.Unordered,
		}
		if example.Code != nil {
			code, err := exampleCode(fset, example.Code)
			if err == nil {
				view.Code = code
			}
		}
		result = append(result, view)
	}
	return result
}

/// Agent:::exampleCode print one example body without its outer braces
func exampleCode(fset *token.FileSet, node ast.Node) (string, error) {
	if block, ok := node.(*ast.BlockStmt); ok {
		parts := make([]string, 0, len(block.List))
		for _, statement := range block.List {
			text, err := nodeText(fset, statement)
			if err != nil {
				return "", err
			}
			parts = append(parts, text)
		}
		return strings.Join(parts, "\n"), nil
	}
	return nodeText(fset, node)
}

/// Agent:::collectValues collect deduplicated exported package values
func collectValues(documentation *doc.Package, kind string) []*doc.Value {
	values := make([]*doc.Value, 0)
	appendValue := func(value *doc.Value) {
		if value == nil {
			return
		}
		exported := make([]string, 0, len(value.Names))
		for _, name := range value.Names {
			if token.IsExported(name) {
				exported = append(exported, name)
			}
		}
		if len(exported) == 0 {
			return
		}
		copyValue := *value
		copyValue.Names = exported
		values = append(values, &copyValue)
	}
	if kind == "const" {
		for _, value := range documentation.Consts {
			appendValue(value)
		}
		for _, typ := range documentation.Types {
			for _, value := range typ.Consts {
				appendValue(value)
			}
		}
	} else {
		for _, value := range documentation.Vars {
			appendValue(value)
		}
		for _, typ := range documentation.Types {
			for _, value := range typ.Vars {
				appendValue(value)
			}
		}
	}
	seen := map[string]bool{}
	result := make([]*doc.Value, 0, len(values))
	for _, value := range values {
		key := strings.Join(value.Names, ",")
		if seen[key] {
			continue
		}
		seen[key] = true
		result = append(result, value)
	}
	return result
}

/// Agent:::buildValueEntries build constant and variable entries
func buildValueEntries(fset *token.FileSet, documentation *doc.Package, plan *itsmygo.Plan, values []*doc.Value, kind string, context packageContext, anchors *anchorAllocator) ([]*Entry, error) {
	result := make([]*Entry, 0, len(values))
	for _, value := range values {
		names := make([]NameItem, 0, len(value.Names))
		fgoNames := make([]string, 0, len(value.Names))
		for _, name := range value.Names {
			item := mappingName(context.language, plan, name)
			names = append(names, item)
			fgoNames = append(fgoNames, item.FGOName)
		}
		entry := &Entry{
			UI:         context.ui,
			Anchor:     anchors.allocate(kind + "-" + value.Names[0]),
			Kind:       kind,
			TitleFGO:   strings.Join(fgoNames, ", "),
			TitleGo:    strings.Join(value.Names, ", "),
			Names:      names,
			PackageFGO: context.packageFGO,
			PackageGo:  context.packageGo,
			DocHTML:    renderDoc(documentation, value.Doc),
		}
		if value.Decl != nil {
			code, err := declarationCode(fset, value.Decl)
			if err != nil {
				return nil, err
			}
			entry.DeclCode = code
		}
		result = append(result, entry)
	}
	return result, nil
}

/// Agent:::buildOverloadGroups collect declarations sharing one displayed name
func buildOverloadGroups(entries []*Entry, anchors *anchorAllocator) []OverloadGroup {
	byName := map[string][]*Entry{}
	for _, entry := range entries {
		if entry == nil || len(entry.Names) == 0 || len(entry.Signatures) == 0 {
			continue
		}
		name := entry.Names[0].FGOName
		byName[name] = append(byName[name], entry)
	}
	names := make([]string, 0, len(byName))
	for name, group := range byName {
		if len(group) > 1 {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	groups := make([]OverloadGroup, 0, len(names))
	for _, name := range names {
		group := OverloadGroup{Anchor: anchors.allocate("overload-" + name), Name: name}
		for _, entry := range byName[name] {
			group.Declarations = append(group.Declarations, OverloadDecl{
				Kind:      entry.Kind,
				Receiver:  entry.Receiver,
				GoName:    entry.Names[0].GoName,
				FGOName:   entry.Names[0].FGOName,
				Signature: entry.Signatures[0].Code,
				Anchor:    entry.Anchor,
			})
			entry.OverloadAnchor = group.Anchor
			entry.OverloadCount = len(byName[name])
		}
		sort.SliceStable(group.Declarations, func(left, right int) bool {
			if group.Declarations[left].Receiver != group.Declarations[right].Receiver {
				return group.Declarations[left].Receiver < group.Declarations[right].Receiver
			}
			return group.Declarations[left].Kind < group.Declarations[right].Kind
		})
		groups = append(groups, group)
	}
	return groups
}

/// Agent:::symbolCount count documented API names for the index
func symbolCount(page *PackagePage) int {
	count := len(page.Functions) + len(page.Types)
	for _, entry := range page.Functions {
		count += len(entry.Names) - 1
	}
	for _, entry := range page.Types {
		count += len(entry.Constructors) + len(entry.Methods)
	}
	for _, entry := range page.Constants {
		count += len(entry.Names)
	}
	for _, entry := range page.Variables {
		count += len(entry.Names)
	}
	return count
}

/// Agent:::sortEntries sort API entries by FGO then Go display names
func sortEntries(entries []*Entry) {
	sort.SliceStable(entries, func(left, right int) bool {
		if entries[left].TitleFGO != entries[right].TitleFGO {
			return entries[left].TitleFGO < entries[right].TitleFGO
		}
		return entries[left].TitleGo < entries[right].TitleGo
	})
}

// anchorAllocator creates deterministic unique HTML ids.
type anchorAllocator struct {
	used map[string]bool
}

/// Agent:::newAnchorAllocator create an empty id allocator
func newAnchorAllocator() *anchorAllocator {
	return &anchorAllocator{used: map[string]bool{}}
}

/// Agent:::allocate return a unique id based on one display label
func (a *anchorAllocator) allocate(label string) string {
	base := sanitizeAnchor(label)
	if base == "" {
		base = "item"
	}
	candidate := base
	for index := 2; a.used[candidate]; index++ {
		candidate = fmt.Sprintf("%s-%d", base, index)
	}
	a.used[candidate] = true
	return candidate
}

/// Agent:::sanitizeAnchor make a stable HTML id fragment
func sanitizeAnchor(label string) string {
	var builder strings.Builder
	lastDash := false
	for _, char := range strings.ToLower(label) {
		switch {
		case char >= 'a' && char <= 'z', char >= '0' && char <= '9':
			builder.WriteRune(char)
			lastDash = false
		default:
			if !lastDash && builder.Len() > 0 {
				builder.WriteByte('-')
				lastDash = true
			}
		}
	}
	return strings.Trim(builder.String(), "-")
}

/// Agent:::packagePageRelPath map one import path to a safe output path
func packagePageRelPath(importPath string) (string, error) {
	cleaned := path.Clean(importPath)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "/") || strings.HasPrefix(cleaned, "../") {
		return "", fmt.Errorf("invalid package import path %q", importPath)
	}
	for _, segment := range strings.Split(cleaned, "/") {
		if segment == "" || segment == "." || segment == ".." || strings.ContainsAny(segment, "\\\x00") {
			return "", fmt.Errorf("invalid package import path %q", importPath)
		}
	}
	return filepath.Join("packages", filepath.FromSlash(cleaned)+".html"), nil
}

/// Agent:::generate writes pages into a temporary directory first
func writeSite(outputDir, projectName string, language fgoflags.Language, goVersion, generatorVersion string, pages []*PackagePage) (*Result, error) {
	parent := filepath.Dir(outputDir)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return nil, err
	}
	temp, err := os.MkdirTemp(parent, ".docs-*")
	if err != nil {
		return nil, err
	}
	keepTemp := false
	defer func() {
		if !keepTemp {
			os.RemoveAll(temp)
		}
	}()
	files := 0
	ui := uiFor(language)
	index := &IndexPage{
		UI:               ui,
		SourceNote:       ui.IndexSourceNote,
		ProjectName:      projectName,
		GoVersion:        goVersion,
		GeneratorVersion: generatorVersion,
	}
	for _, page := range pages {
		target := filepath.Join(temp, filepath.FromSlash(page.RelPath))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return nil, err
		}
		html, err := renderPackagePage(page)
		if err != nil {
			return nil, err
		}
		if err := os.WriteFile(target, html, 0o644); err != nil {
			return nil, err
		}
		files++
		index.Packages = append(index.Packages, IndexPackage{
			Link:       page.RelPath,
			FGOName:    page.FGOName,
			ImportPath: page.ImportPath,
			GoName:     page.GoName,
			Count:      page.SymbolCount,
			Synopsis:   page.PackageSynopsis,
			DocLabel:   page.DocSourceLabel,
		})
	}
	sort.SliceStable(index.Packages, func(left, right int) bool {
		if index.Packages[left].FGOName != index.Packages[right].FGOName {
			return index.Packages[left].FGOName < index.Packages[right].FGOName
		}
		return index.Packages[left].ImportPath < index.Packages[right].ImportPath
	})
	indexHTML, err := renderIndex(index)
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(temp, "index.html"), indexHTML, 0o644); err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(temp, "style.css"), []byte(styleSheet), 0o644); err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(temp, "LICENSE"), []byte(docsLicense), 0o644); err != nil {
		return nil, err
	}
	files += 3
	if err := replaceDirectory(outputDir, temp); err != nil {
		return nil, err
	}
	keepTemp = true
	return &Result{OutputDir: outputDir, Packages: len(pages), Files: files}, nil
}

/// Agent:::replaceDirectory replace the generated docs tree with a new one
func replaceDirectory(outputDir, temp string) error {
	backup := ""
	if _, err := os.Stat(outputDir); err == nil {
		backup = outputDir + ".old"
		if err := os.RemoveAll(backup); err != nil {
			return err
		}
		if err := os.Rename(outputDir, backup); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	if err := os.Rename(temp, outputDir); err != nil {
		if backup != "" {
			_ = os.Rename(backup, outputDir)
		}
		return err
	}
	if backup != "" {
		if err := os.RemoveAll(backup); err != nil {
			return err
		}
	}
	return nil
}
