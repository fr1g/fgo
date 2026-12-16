package dialect

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"strconv"
	"strings"

	"github.com/fr1g/fgo/internal/fgoflags"
)

// templateLiteral is one $`...` string captured before Go preprocessing.
type templateLiteral struct {
	Marker      string
	Placeholder string
	Content     string
}

/// Agent:::maskTemplateLiterals replace $`...` literals with raw-string markers
func maskTemplateLiterals(filename string, source []byte) ([]byte, []templateLiteral, error) {
	tokens, positions, err := scanTemplateSource(filename, source)
	if err != nil {
		return nil, nil, err
	}
	templates := make([]templateLiteral, 0)
	edits := make([]Edit, 0)
	nonce := markerNonce()
	for index := 0; index < len(tokens); index++ {
		current := tokens[index]
		if current.tok != token.ILLEGAL || current.lit != "$" {
			continue
		}
		if index+1 >= len(tokens) {
			return nil, nil, positions.errorAt(current.pos, "template string must start with $`")
		}
		next := tokens[index+1]
		if next.tok != token.STRING || !strings.HasPrefix(next.lit, "`") || positions.offset(next.pos) != positions.offset(current.pos)+1 {
			return nil, nil, positions.errorAt(current.pos, "template string must start with $`")
		}
		content := strings.TrimSuffix(strings.TrimPrefix(next.lit, "`"), "`")
		marker := fmt.Sprintf("__FGO_TEMPLATE_%s_%d__", nonce, len(templates))
		for bytes.Contains(source, []byte(marker)) {
			nonce = markerNonce()
			marker = fmt.Sprintf("__FGO_TEMPLATE_%s_%d__", nonce, len(templates))
		}
		newlines := strings.Count(next.lit, "\n")
		placeholder := "`" + marker + strings.Repeat("\n", newlines) + "`"
		start := positions.offset(current.pos)
		end := positions.offset(next.pos) + tokenWidth(next)
		edits = append(edits, Edit{Start: start, End: end, Replace: []byte(placeholder)})
		templates = append(templates, templateLiteral{Marker: marker, Placeholder: placeholder, Content: content})
		index++
	}
	return applyEdits(source, edits), templates, nil
}

/// Agent:::scanTemplateSource scan source while accepting $ markers
func scanTemplateSource(filename string, source []byte) ([]tokenInfo, tokenPositions, error) {
	fset := token.NewFileSet()
	file := fset.AddFile(filename, -1, len(source))
	var scanErrors []error
	handler := func(pos token.Position, message string) {
		if pos.Offset >= 0 && pos.Offset < len(source) {
			switch source[pos.Offset] {
			case '$', '?', '@':
				return
			}
		}
		scanErrors = append(scanErrors, &Error{File: filename, Line: pos.Line, Column: pos.Column, Msg: message})
	}
	var lexer scanner.Scanner
	lexer.Init(file, source, handler, 0)
	tokens := make([]tokenInfo, 0, len(source)/4)
	for {
		pos, tok, lit := lexer.Scan()
		tokens = append(tokens, tokenInfo{pos: pos, tok: tok, lit: lit})
		if tok == token.EOF {
			break
		}
	}
	if len(scanErrors) > 0 {
		return nil, tokenPositions{}, scanErrors[0]
	}
	return tokens, tokenPositions{file: file, fset: fset}, nil
}

// / templateExpander expands template placeholders with lexical variable scopes
type templateExpander struct {
	filename          string
	source            []byte
	fset              *token.FileSet
	file              *token.File
	alias             string
	sprintMember      string
	mode              fgoflags.Mode
	warnings          *[]string
	templates         map[string]templateLiteral
	scopes            []map[string]bool
	edits             []Edit
	needAlias         bool
	injectFmtAlias    bool
	expanded          int
	usedNames         map[string]bool
	stringTempCounter int
	receiverName      string
	currentLiteralPos token.Pos
	templateErr       error
}

/// Agent:::expandTemplateLiterals substitute declared variables in captured templates
func expandTemplateLiterals(filename string, source []byte, templates []templateLiteral, mode fgoflags.Mode, warnings *[]string) ([]byte, error) {
	if len(templates) == 0 {
		return source, nil
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, source, 0)
	if err != nil {
		return nil, fmt.Errorf("parse prepared source for templates: %w", err)
	}
	fgoAlias := ""
	sprintMember := "Sprint"
	for _, spec := range file.Imports {
		importPath, unquoteErr := strconv.Unquote(spec.Path.Value)
		if unquoteErr != nil || importPath != "fmt" {
			continue
		}
		if mode == fgoflags.ModePure {
			sprintMember = "FormatValue"
		}
		if spec.Name == nil {
			if mode == fgoflags.ModePure {
				fgoAlias = "Format"
			} else {
				fgoAlias = "fmt"
			}
			break
		}
		if spec.Name.Name != "_" && spec.Name.Name != "." {
			fgoAlias = spec.Name.Name
			break
		}
	}
	injectAlias := fgoAlias == ""
	if injectAlias {
		fgoAlias = chooseTemplateAlias(source)
	}
	if mode == fgoflags.ModePure {
		sprintMember = "FormatValue"
	}
	expander := &templateExpander{
		filename:       filename,
		source:         source,
		fset:           fset,
		file:           fset.File(file.Package),
		alias:          fgoAlias,
		sprintMember:   sprintMember,
		mode:           mode,
		warnings:       warnings,
		injectFmtAlias: injectAlias,
		templates:      make(map[string]templateLiteral, len(templates)),
		usedNames:      make(map[string]bool),
	}
	ast.Inspect(file, func(node ast.Node) bool {
		if ident, ok := node.(*ast.Ident); ok {
			expander.usedNames[ident.Name] = true
		}
		return true
	})
	for _, template := range templates {
		expander.templates[template.Placeholder] = template
	}
	expander.pushScope()
	for _, declaration := range file.Decls {
		gen, ok := declaration.(*ast.GenDecl)
		if !ok || (gen.Tok != token.VAR && gen.Tok != token.CONST) {
			continue
		}
		for _, spec := range gen.Specs {
			valueSpec, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for _, name := range valueSpec.Names {
				expander.declare(name.Name)
			}
		}
	}
	for _, declaration := range file.Decls {
		switch typed := declaration.(type) {
		case *ast.FuncDecl:
			expander.visitFuncDecl(typed)
		case *ast.GenDecl:
			expander.visitGenDecl(typed)
		}
	}
	expander.popScope()
	if expander.templateErr != nil {
		return nil, expander.templateErr
	}
	if expander.expanded != len(templates) {
		return nil, fmt.Errorf("%s: %d of %d template literals were not expanded", filename, expander.expanded, len(templates))
	}
	if expander.needAlias {
		offset := expander.offset(file.Name.End())
		insert := "; import " + expander.alias + " \"fmt\""
		expander.edits = append(expander.edits, Edit{Start: offset, End: offset, Replace: []byte(insert)})
	}
	return applyEdits(source, expander.edits), nil
}

/// Agent:::chooseTemplateAlias pick an unused fmt import alias for templates
func chooseTemplateAlias(source []byte) string {
	alias := "__fgo_template_fmt"
	for bytes.Contains(source, []byte(alias)) {
		alias += "_"
	}
	return alias
}

/// Agent:::offset convert an AST position to a byte offset
func (e *templateExpander) offset(pos token.Pos) int {
	return e.file.Offset(pos)
}

/// Agent:::pushScope push a lexical variable scope
func (e *templateExpander) pushScope() {
	e.scopes = append(e.scopes, make(map[string]bool))
}

/// Agent:::popScope pop the current lexical variable scope
func (e *templateExpander) popScope() {
	if len(e.scopes) > 0 {
		e.scopes = e.scopes[:len(e.scopes)-1]
	}
}

/// Agent:::declare add a name to the current scope
func (e *templateExpander) declare(name string) {
	if name == "" || name == "_" || len(e.scopes) == 0 {
		return
	}
	e.scopes[len(e.scopes)-1][name] = true
}

/// Agent:::isDeclared report whether a name is visible in scope
func (e *templateExpander) isDeclared(name string) bool {
	for index := len(e.scopes) - 1; index >= 0; index-- {
		if e.scopes[index][name] {
			return true
		}
	}
	return false
}

/// Agent:::visitFuncDecl enter a declared function and its scope
func (e *templateExpander) visitFuncDecl(declaration *ast.FuncDecl) {
	if declaration == nil {
		return
	}
	previousReceiver := e.receiverName
	e.receiverName = ""
	if declaration.Recv != nil {
		for _, field := range declaration.Recv.List {
			for _, name := range field.Names {
				if name.Name == "self" || name.Name == "this" {
					e.receiverName = name.Name
				}
			}
		}
	}
	e.pushScope()
	e.declareFieldList(declaration.Recv)
	e.declareFieldList(declaration.Type.Params)
	e.declareFieldList(declaration.Type.Results)
	if declaration.Body != nil {
		e.visitBlock(declaration.Body)
	}
	e.popScope()
	e.receiverName = previousReceiver
}

/// Agent:::visitFuncLit enter a function literal and its scope
func (e *templateExpander) visitFuncLit(literal *ast.FuncLit) {
	if literal == nil {
		return
	}
	e.pushScope()
	e.declareFieldList(literal.Type.Params)
	e.declareFieldList(literal.Type.Results)
	if literal.Body != nil {
		e.visitBlock(literal.Body)
	}
	e.popScope()
}

/// Agent:::declareFieldList declare names from a parameter or receiver list
func (e *templateExpander) declareFieldList(fields *ast.FieldList) {
	if fields == nil {
		return
	}
	for _, field := range fields.List {
		for _, name := range field.Names {
			e.declare(name.Name)
		}
	}
}

/// Agent:::visitGenDecl visit variable/type declarations in lexical order
func (e *templateExpander) visitGenDecl(declaration *ast.GenDecl) {
	if declaration == nil {
		return
	}
	for _, spec := range declaration.Specs {
		switch typed := spec.(type) {
		case *ast.ValueSpec:
			for _, value := range typed.Values {
				e.visitExpr(value)
			}
			if declaration.Tok == token.VAR || declaration.Tok == token.CONST {
				for _, name := range typed.Names {
					e.declare(name.Name)
				}
			}
		case *ast.TypeSpec:
			e.visitExpr(typed.Type)
		}
	}
}

/// Agent:::visitBlock visit a statement block with its own scope
func (e *templateExpander) visitBlock(block *ast.BlockStmt) {
	if block == nil {
		return
	}
	e.pushScope()
	for _, statement := range block.List {
		e.visitStmt(statement)
	}
	e.popScope()
}

/// Agent:::visitStmt walk one statement preserving Go declaration scopes
func (e *templateExpander) visitStmt(statement ast.Stmt) {
	if statement == nil {
		return
	}
	switch typed := statement.(type) {
	case *ast.BlockStmt:
		e.visitBlock(typed)
	case *ast.ExprStmt:
		e.visitExpr(typed.X)
	case *ast.AssignStmt:
		for _, expr := range typed.Rhs {
			e.visitExpr(expr)
		}
		for _, expr := range typed.Lhs {
			e.visitExpr(expr)
		}
		if typed.Tok == token.DEFINE {
			for _, expr := range typed.Lhs {
				if ident, ok := expr.(*ast.Ident); ok {
					e.declare(ident.Name)
				}
			}
		}
	case *ast.DeclStmt:
		if gen, ok := typed.Decl.(*ast.GenDecl); ok {
			e.visitGenDecl(gen)
		}
	case *ast.IfStmt:
		e.pushScope()
		e.visitStmt(typed.Init)
		e.visitExpr(typed.Cond)
		e.visitBlock(typed.Body)
		if typed.Else != nil {
			e.visitStmt(typed.Else)
		}
		e.popScope()
	case *ast.ForStmt:
		e.pushScope()
		e.visitStmt(typed.Init)
		e.visitExpr(typed.Cond)
		e.visitStmt(typed.Post)
		e.visitBlock(typed.Body)
		e.popScope()
	case *ast.RangeStmt:
		e.visitExpr(typed.X)
		e.pushScope()
		if typed.Tok == token.DEFINE {
			if ident, ok := typed.Key.(*ast.Ident); ok {
				e.declare(ident.Name)
			}
			if ident, ok := typed.Value.(*ast.Ident); ok {
				e.declare(ident.Name)
			}
		}
		e.visitBlock(typed.Body)
		e.popScope()
	case *ast.SwitchStmt:
		e.pushScope()
		e.visitStmt(typed.Init)
		e.visitExpr(typed.Tag)
		e.visitBlock(typed.Body)
		e.popScope()
	case *ast.TypeSwitchStmt:
		e.pushScope()
		e.visitStmt(typed.Init)
		e.visitStmt(typed.Assign)
		e.visitBlock(typed.Body)
		e.popScope()
	case *ast.SelectStmt:
		e.pushScope()
		e.visitBlock(typed.Body)
		e.popScope()
	case *ast.CaseClause:
		e.pushScope()
		for _, expr := range typed.List {
			e.visitExpr(expr)
		}
		for _, child := range typed.Body {
			e.visitStmt(child)
		}
		e.popScope()
	case *ast.CommClause:
		e.pushScope()
		e.visitStmt(typed.Comm)
		for _, child := range typed.Body {
			e.visitStmt(child)
		}
		e.popScope()
	case *ast.ReturnStmt:
		for _, expr := range typed.Results {
			e.visitExpr(expr)
		}
	case *ast.DeferStmt:
		e.visitExpr(typed.Call)
	case *ast.GoStmt:
		e.visitExpr(typed.Call)
	case *ast.SendStmt:
		e.visitExpr(typed.Chan)
		e.visitExpr(typed.Value)
	case *ast.IncDecStmt:
		e.visitExpr(typed.X)
	case *ast.LabeledStmt:
		e.visitStmt(typed.Stmt)
	case *ast.BranchStmt, *ast.EmptyStmt:
		return
	}
}

/// Agent:::visitExpr walk an expression and expand template placeholders
func (e *templateExpander) visitExpr(expr ast.Expr) {
	if expr == nil {
		return
	}
	ast.Inspect(expr, func(node ast.Node) bool {
		if node == nil {
			return true
		}
		switch typed := node.(type) {
		case *ast.BasicLit:
			if typed.Kind == token.STRING {
				if template, ok := e.templates[typed.Value]; ok {
					e.expandTemplateLiteral(typed, template)
					return false
				}
			}
		case *ast.FuncLit:
			e.visitFuncLit(typed)
			return false
		}
		return true
	})
}

/// Agent:::expandTemplateLiteral replace one placeholder literal with its expression
func (e *templateExpander) expandTemplateLiteral(literal *ast.BasicLit, template templateLiteral) {
	e.currentLiteralPos = literal.Pos()
	expression, substituted := e.buildTemplateExpression(template.Content)
	if substituted && e.injectFmtAlias {
		e.needAlias = true
	}
	start := e.offset(literal.Pos())
	end := e.offset(literal.End())
	e.edits = append(e.edits, Edit{Start: start, End: end, Replace: []byte(expression)})
	e.expanded++
}

/// Agent:::buildTemplateExpression concatenate literal parts and formatted variables
func (e *templateExpander) buildTemplateExpression(content string) (string, bool) {
	parts := make([]templatePart, 0, 4)
	var literal strings.Builder
	flushLiteral := func() {
		if literal.Len() == 0 {
			return
		}
		parts = append(parts, templatePart{literal: true, text: literal.String()})
		literal.Reset()
	}
	for index := 0; index < len(content); {
		if strings.HasPrefix(content[index:], "${") {
			rawEnd, next, ok := scanTemplateInterpolation(content, index+2)
			if !ok {
				literal.WriteString(content[index:])
				break
			}
			raw := content[index+2 : rawEnd]
			raw = e.rewriteReceiverAliases(raw)
			complex, valid := e.classifyTemplateInterpolation(raw)
			if valid {
				flushLiteral()
				parts = append(parts, templatePart{text: raw, complex: complex})
			} else {
				literal.WriteString(content[index:next])
			}
			index = next
			continue
		}
		literal.WriteByte(content[index])
		index++
	}
	flushLiteral()
	hasInterpolation := false
	hasComplex := false
	for _, part := range parts {
		if !part.literal {
			hasInterpolation = true
			if part.complex {
				hasComplex = true
			}
		}
	}
	if !hasInterpolation {
		return "`" + content + "`", false
	}
	if !hasComplex {
		pieces := make([]string, 0, len(parts))
		for _, part := range parts {
			if part.literal {
				pieces = append(pieces, "`"+part.text+"`")
			} else {
				pieces = append(pieces, e.alias+"."+e.sprintMember+"("+part.text+")")
			}
		}
		return strings.Join(pieces, " + "), true
	}
	temps := make([]string, len(parts))
	var body strings.Builder
	body.WriteString("func() string { ")
	for index, part := range parts {
		if part.literal {
			continue
		}
		temp := e.nextStringInsertTempName()
		temps[index] = temp
		body.WriteString(temp + " := " + part.text + "; ")
	}
	pieces := make([]string, 0, len(parts))
	for index, part := range parts {
		if part.literal {
			pieces = append(pieces, "`"+part.text+"`")
		} else {
			pieces = append(pieces, e.alias+"."+e.sprintMember+"("+temps[index]+")")
		}
	}
	body.WriteString("return " + strings.Join(pieces, " + ") + " }()")
	return body.String(), true
}

// templatePart is one literal chunk or interpolation in a template string.
type templatePart struct {
	literal bool
	text    string
	complex bool
}

/// Agent:::scanTemplateInterpolation find the closing brace of ${...}
func scanTemplateInterpolation(content string, start int) (int, int, bool) {
	depth := 1
	quote := byte(0)
	for index := start; index < len(content); index++ {
		char := content[index]
		if quote != 0 {
			if char == '\\' && index+1 < len(content) {
				index++
				continue
			}
			if char == quote {
				quote = 0
			}
			continue
		}
		switch char {
		case '"', '\'':
			quote = char
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return index, index + 1, true
			}
		}
	}
	return 0, 0, false
}

/// Agent:::classifyTemplateInterpolation validate an interpolation expression
func (e *templateExpander) classifyTemplateInterpolation(raw string) (bool, bool) {
	if raw == "" || strings.TrimSpace(raw) == "" || strings.TrimSpace(raw) != raw {
		return false, false
	}
	if e.templateErr != nil {
		return false, false
	}
	if isValidTemplateVariable(raw) && e.isDeclared(raw) {
		return false, true
	}
	expression, err := parser.ParseExpr(raw)
	if err != nil {
		return false, false
	}
	if !e.expressionUsesDeclaredVariables(expression) {
		return false, false
	}
	return true, true
}

/// Agent:::expressionUsesDeclaredVariables check expression variable references
func (e *templateExpander) expressionUsesDeclaredVariables(expression ast.Expr) bool {
	skipped := map[*ast.Ident]bool{}
	containsFunctionLiteral := false
	ast.Inspect(expression, func(node ast.Node) bool {
		switch typed := node.(type) {
		case *ast.FuncLit:
			containsFunctionLiteral = true
			return false
		case *ast.SelectorExpr:
			skipped[typed.Sel] = true
		case *ast.KeyValueExpr:
			if ident, ok := typed.Key.(*ast.Ident); ok {
				skipped[ident] = true
			}
		}
		return true
	})
	if containsFunctionLiteral {
		return false
	}
	found := false
	valid := true
	ast.Inspect(expression, func(node ast.Node) bool {
		if !valid {
			return false
		}
		ident, ok := node.(*ast.Ident)
		if !ok || skipped[ident] {
			return true
		}
		found = true
		if !e.isDeclared(ident.Name) {
			valid = false
			return false
		}
		return true
	})
	return found && valid
}

/// Agent:::nextStringInsertTempName allocate a temp name for complex interpolation
func (e *templateExpander) nextStringInsertTempName() string {
	for {
		e.stringTempCounter++
		name := "___temp_string_insert_placement_" + strconv.Itoa(e.stringTempCounter)
		if !e.usedNames[name] {
			e.usedNames[name] = true
			return name
		}
	}
}

/// Agent:::isValidTemplateVariable report whether a template name is an identifier
func isValidTemplateVariable(name string) bool {
	return name != "_" && token.IsIdentifier(name)
}

// receiverAliasToken is one receiver keyword occurrence inside a template expression.
type receiverAliasToken struct {
	name  string
	start int
	end   int
}

/// Agent:::scanReceiverAliases find receiver keyword identifiers in an expression
func scanReceiverAliases(raw string) []receiverAliasToken {
	fset := token.NewFileSet()
	file := fset.AddFile("template-expression", -1, len(raw))
	var lexer scanner.Scanner
	lexer.Init(file, []byte(raw), func(token.Position, string) {}, 0)
	found := make([]receiverAliasToken, 0)
	previous := token.ILLEGAL
	for {
		pos, tok, lit := lexer.Scan()
		if tok == token.EOF {
			break
		}
		if tok == token.IDENT && (lit == "self" || lit == "this") && previous != token.PERIOD {
			start := file.Offset(pos)
			found = append(found, receiverAliasToken{name: lit, start: start, end: start + len(lit)})
		}
		previous = tok
	}
	return found
}

/// Agent:::rewriteReceiverAliases normalize receiver keywords in a template expression
func (e *templateExpander) rewriteReceiverAliases(raw string) string {
	if e.receiverName == "" || (e.mode == fgoflags.ModePure && e.receiverName != "this") {
		return raw
	}
	occurrences := scanReceiverAliases(raw)
	if len(occurrences) == 0 {
		return raw
	}
	edits := make([]Edit, 0)
	for _, occurrence := range occurrences {
		if occurrence.name == "self" {
			if e.mode == fgoflags.ModePure {
				e.setTemplateReceiverError()
				continue
			}
			if e.mode == fgoflags.ModeLearner && e.warnings != nil {
				location := e.fset.Position(e.currentLiteralPos)
				*e.warnings = append(*e.warnings, fmt.Sprintf("%s:%d:%d: learner mode: self refers to the current object inside a template; pure mode only accepts this", e.filename, location.Line, location.Column))
			}
		}
		if occurrence.name != e.receiverName {
			edits = append(edits, Edit{Start: occurrence.start, End: occurrence.end, Replace: []byte(e.receiverName)})
		}
	}
	return string(applyEdits([]byte(raw), edits))
}

/// Agent:::setTemplateReceiverError report self disabled inside a template
func (e *templateExpander) setTemplateReceiverError() {
	if e.templateErr != nil {
		return
	}
	location := e.fset.Position(e.currentLiteralPos)
	e.templateErr = &Error{
		File:   e.filename,
		Line:   location.Line,
		Column: location.Column,
		Msg:    "pure mode: self is disabled; use \"this\" to refer to the current object",
	}
}
