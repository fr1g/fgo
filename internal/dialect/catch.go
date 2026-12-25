package dialect

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"strconv"
	"strings"
)

// callResultInfo describes a function or method result list.
type callResultInfo struct {
	count       int
	lastIsError bool
}

/// Agent:::resolveCatches pair catch placeholders with their let statements
func resolveCatches(filename string, source []byte, catches []catchPlaceholder, resolver ImportNameResolver, callResults CallResultResolver, callResultTypes CallResultTypeResolver, typeMethodResults TypeMethodResultResolver) ([]byte, error) {
	if len(catches) == 0 {
		return source, nil
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, source, 0)
	if err != nil {
		return nil, catchParseError(filename, err)
	}
	byMarker := make(map[string]catchPlaceholder, len(catches))
	for _, placeholder := range catches {
		byMarker[placeholder.Marker] = placeholder
	}
	handled := make(map[string]bool, len(catches))
	usedAssignments := map[token.Pos]bool{}
	edits := make([]Edit, 0, len(catches)*2)
	var processErr error

	identifiers := map[string]bool{}
	for _, placeholder := range catches {
		if placeholder.Binding != "" {
			identifiers[placeholder.Binding] = true
		}
		if placeholder.ErrorName != "" {
			identifiers[placeholder.ErrorName] = true
		}
	}
	ast.Inspect(file, func(node ast.Node) bool {
		if ident, ok := node.(*ast.Ident); ok {
			identifiers[ident.Name] = true
		}
		return true
	})
	tempCounter := 0

	importAliases := importQualifierPaths(file)
	localFuncs, methodsByReceiver, uniqueMethods, varTypes := collectLocalCallInfo(file, importAliases, resolver, callResultTypes)

	processList := func(statements []ast.Stmt) {
		if processErr != nil {
			return
		}
		for index, statement := range statements {
			ifStmt, ok := statement.(*ast.IfStmt)
			if !ok {
				continue
			}
			condition, ok := ifStmt.Cond.(*ast.Ident)
			if !ok {
				continue
			}
			placeholder, ok := byMarker[condition.Name]
			if !ok {
				continue
			}
			if handled[placeholder.Marker] {
				processErr = &Error{File: filename, Line: fset.Position(ifStmt.Pos()).Line, Msg: "catch was already handled"}
				return
			}
			headerStart := offsetInFile(fset, ifStmt.If)
			headerEnd := offsetInFile(fset, ifStmt.Body.Lbrace) + 1
			if placeholder.Binding == "" {
				replacement, err := pureCatchHeader(filename, placeholder, localFuncs, methodsByReceiver, uniqueMethods, varTypes, importAliases, resolver, callResults, typeMethodResults)
				if err != nil {
					processErr = err
					return
				}
				edits = append(edits, Edit{Start: headerStart, End: headerEnd, Replace: []byte(replacement)})
				handled[placeholder.Marker] = true
				continue
			}
			if index == 0 {
				processErr = &Error{File: filename, Line: fset.Position(ifStmt.Pos()).Line, Msg: "catch must directly follow a let or assignment statement"}
				return
			}
			assignment, ok := statements[index-1].(*ast.AssignStmt)
			if !ok || (assignment.Tok != token.DEFINE && assignment.Tok != token.ASSIGN) {
				processErr = &Error{File: filename, Line: fset.Position(ifStmt.Pos()).Line, Msg: "catch must directly follow a let or assignment statement"}
				return
			}
			reassignment := assignment.Tok == token.ASSIGN
			if len(assignment.Lhs) < 1 {
				message := "catch requires a single-variable let"
				if reassignment {
					message = "catch requires a single-variable assignment"
				}
				processErr = &Error{File: filename, Line: fset.Position(ifStmt.Pos()).Line, Msg: message}
				return
			}
			lhsIdents := make([]*ast.Ident, 0, len(assignment.Lhs))
			matched := false
			for _, lhsExpr := range assignment.Lhs {
				lhs, ok := lhsExpr.(*ast.Ident)
				if !ok {
					message := "catch requires a let variable name"
					if reassignment {
						message = "catch requires an assignment variable name"
					}
					processErr = &Error{File: filename, Line: fset.Position(ifStmt.Pos()).Line, Msg: message}
					return
				}
				if lhs.Name == placeholder.ErrorName {
					processErr = &Error{File: filename, Line: fset.Position(ifStmt.Pos()).Line, Msg: "catch error variable must differ from the bound value"}
					return
				}
				if lhs.Name == placeholder.Binding {
					matched = true
				}
				lhsIdents = append(lhsIdents, lhs)
			}
			if !matched {
				verb := "let declares"
				if reassignment {
					verb = "assignment assigns"
				}
				if len(lhsIdents) == 1 {
					processErr = &Error{
						File: filename,
						Line: fset.Position(ifStmt.Pos()).Line,
						Msg:  fmt.Sprintf("catch binds %q but the preceding %s %q", placeholder.Binding, verb, lhsIdents[0].Name),
					}
				} else {
					processErr = &Error{
						File: filename,
						Line: fset.Position(ifStmt.Pos()).Line,
						Msg:  fmt.Sprintf("catch binds %q but the preceding %s does not declare it", placeholder.Binding, verb),
					}
				}
				return
			}
			if usedAssignments[assignment.Pos()] {
				message := "a let statement can only have one catch block"
				if reassignment {
					message = "an assignment statement can only have one catch block"
				}
				processErr = &Error{File: filename, Line: fset.Position(ifStmt.Pos()).Line, Msg: message}
				return
			}
			if placeholder.ErrorName == "_" {
				processErr = &Error{File: filename, Line: fset.Position(ifStmt.Pos()).Line, Msg: "catch error variable must not be blank"}
				return
			}
			if placeholder.ErrorName == placeholder.Binding {
				processErr = &Error{File: filename, Line: fset.Position(ifStmt.Pos()).Line, Msg: "catch error variable must differ from the bound value"}
				return
			}
			if len(assignment.Rhs) != 1 {
				processErr = &Error{File: filename, Line: fset.Position(assignment.Pos()).Line, Msg: "catch requires a single-value expression that returns values ending in error"}
				return
			}
			lhsEnd := offsetInFile(fset, lhsIdents[len(lhsIdents)-1].End())
			if reassignment {
				tempName := nextCatchTempName(identifiers, &tempCounter)
				assignmentStart := offsetInFile(fset, assignment.Pos())
				edits = append(edits, Edit{Start: assignmentStart, End: assignmentStart, Replace: []byte("var " + tempName + " error; ")})
				edits = append(edits,
					Edit{Start: lhsEnd, End: lhsEnd, Replace: []byte(", " + tempName)},
					Edit{Start: headerStart, End: headerEnd, Replace: []byte("if " + placeholder.ErrorName + " := " + tempName + "; " + placeholder.ErrorName + " != nil {")},
				)
			} else {
				edits = append(edits,
					Edit{Start: lhsEnd, End: lhsEnd, Replace: []byte(", " + placeholder.ErrorName)},
					Edit{Start: headerStart, End: headerEnd, Replace: []byte("if " + placeholder.ErrorName + " != nil {")},
				)
			}
			handled[placeholder.Marker] = true
			usedAssignments[assignment.Pos()] = true
		}
	}

	ast.Inspect(file, func(node ast.Node) bool {
		if processErr != nil {
			return false
		}
		switch typed := node.(type) {
		case *ast.BlockStmt:
			processList(typed.List)
		case *ast.CaseClause:
			processList(typed.Body)
		case *ast.CommClause:
			processList(typed.Body)
		}
		return processErr == nil
	})
	if processErr != nil {
		return nil, processErr
	}
	for _, placeholder := range catches {
		if !handled[placeholder.Marker] {
			return nil, &Error{File: filename, Line: placeholder.Line, Msg: "catch must directly follow a let or assignment statement"}
		}
	}
	return applyEdits(source, edits), nil
}

/// Agent:::pureCatchHeader render a pure catch header with inferred result blanks
func pureCatchHeader(filename string, placeholder catchPlaceholder, localFuncs map[string]callResultInfo, methodsByReceiver map[string]map[string]callResultInfo, uniqueMethods map[string]callResultInfo, varTypes map[string]ast.Expr, importAliases map[string]string, resolver ImportNameResolver, callResults CallResultResolver, typeMethodResults TypeMethodResultResolver) (string, error) {
	info, known, err := resolveCatchExpressionResults(placeholder.Expression, localFuncs, methodsByReceiver, uniqueMethods, varTypes, importAliases, resolver, callResults, typeMethodResults)
	if err != nil {
		return "", err
	}
	count := 1
	if known {
		if info.count < 1 || !info.lastIsError {
			return "", &Error{File: filename, Line: placeholder.Line, Msg: "catch requires the last result to be an error"}
		}
		count = info.count
	}
	if count == 1 {
		return "if " + placeholder.ErrorName + " := " + placeholder.Expression + "; " + placeholder.ErrorName + " != nil {", nil
	}
	bindings := make([]string, count)
	for index := 0; index < count-1; index++ {
		bindings[index] = "_"
	}
	bindings[count-1] = placeholder.ErrorName
	return "if " + strings.Join(bindings, ", ") + " := " + placeholder.Expression + "; " + placeholder.ErrorName + " != nil {", nil
}

/// Agent:::resolveCatchExpressionResults infer the result list of a catch expression
func resolveCatchExpressionResults(expression string, localFuncs map[string]callResultInfo, methodsByReceiver map[string]map[string]callResultInfo, uniqueMethods map[string]callResultInfo, varTypes map[string]ast.Expr, importAliases map[string]string, resolver ImportNameResolver, callResults CallResultResolver, typeMethodResults TypeMethodResultResolver) (callResultInfo, bool, error) {
	parsed, err := parser.ParseExpr(expression)
	if err != nil {
		return callResultInfo{}, false, nil
	}
	call, ok := unwrapCatchParen(parsed).(*ast.CallExpr)
	if !ok {
		return callResultInfo{}, false, nil
	}
	switch function := call.Fun.(type) {
	case *ast.Ident:
		info, ok := localFuncs[function.Name]
		return info, ok, nil
	case *ast.SelectorExpr:
		root, ok := function.X.(*ast.Ident)
		if !ok {
			return callResultInfo{}, false, nil
		}
		if typeExpr, exists := varTypes[root.Name]; exists {
			if info, known := resolveTypeMethodResults(typeExpr, function.Sel.Name, methodsByReceiver, uniqueMethods, importAliases, resolver, typeMethodResults); known {
				return info, true, nil
			}
		}
		if importPath, ok := resolveQualifierPath(root.Name, importAliases, resolver); ok && callResults != nil {
			count, lastIsError, known := callResults(importPath, function.Sel.Name)
			if known {
				return callResultInfo{count: count, lastIsError: lastIsError}, true, nil
			}
		}
		if info, ok := uniqueMethods[function.Sel.Name]; ok && info.count > 0 {
			return info, true, nil
		}
	}
	return callResultInfo{}, false, nil
}

/// Agent:::resolveTypeMethodResults resolve a method result list from a variable type
func resolveTypeMethodResults(typeExpr ast.Expr, method string, methodsByReceiver map[string]map[string]callResultInfo, uniqueMethods map[string]callResultInfo, importAliases map[string]string, resolver ImportNameResolver, typeMethodResults TypeMethodResultResolver) (callResultInfo, bool) {
	typeExpr = unwrapCatchTypeExpr(typeExpr)
	switch typed := typeExpr.(type) {
	case *ast.Ident:
		if methods, ok := methodsByReceiver[typed.Name]; ok {
			if info, ok := methods[method]; ok {
				return info, true
			}
		}
	case *ast.SelectorExpr:
		root, ok := typed.X.(*ast.Ident)
		if !ok {
			return callResultInfo{}, false
		}
		importPath, ok := resolveQualifierPath(root.Name, importAliases, resolver)
		if !ok || typeMethodResults == nil {
			return callResultInfo{}, false
		}
		count, lastIsError, known := typeMethodResults(importPath, typed.Sel.Name, method)
		if !known {
			return callResultInfo{}, false
		}
		return callResultInfo{count: count, lastIsError: lastIsError}, true
	}
	return callResultInfo{}, false
}

/// Agent:::collectLocalCallInfo collect result arities and simple variable types
func collectLocalCallInfo(file *ast.File, importAliases map[string]string, resolver ImportNameResolver, callResultTypes CallResultTypeResolver) (map[string]callResultInfo, map[string]map[string]callResultInfo, map[string]callResultInfo, map[string]ast.Expr) {
	localFuncs := map[string]callResultInfo{}
	methodsByReceiver := map[string]map[string]callResultInfo{}
	uniqueMethods := map[string]callResultInfo{}
	varTypes := map[string]ast.Expr{}
	ast.Inspect(file, func(node ast.Node) bool {
		switch typed := node.(type) {
		case *ast.FuncDecl:
			info := resultFieldInfo(typed.Type.Results)
			if typed.Recv != nil {
				for _, field := range typed.Recv.List {
					receiver := receiverTypeName(field.Type)
					if receiver != "" {
						if methodsByReceiver[receiver] == nil {
							methodsByReceiver[receiver] = map[string]callResultInfo{}
						}
						methodsByReceiver[receiver][typed.Name.Name] = info
					}
					recordFieldTypes(typed.Recv, varTypes)
				}
				if _, exists := uniqueMethods[typed.Name.Name]; exists {
					uniqueMethods[typed.Name.Name] = callResultInfo{count: -1}
				} else {
					uniqueMethods[typed.Name.Name] = info
				}
			} else if typed.Name != nil {
				localFuncs[typed.Name.Name] = info
			}
			recordFieldTypes(typed.Type.Params, varTypes)
			recordFieldTypes(typed.Type.Results, varTypes)
		case *ast.GenDecl:
			if typed.Tok != token.VAR {
				break
			}
			for _, spec := range typed.Specs {
				valueSpec, ok := spec.(*ast.ValueSpec)
				if !ok || valueSpec.Type == nil {
					continue
				}
				for _, name := range valueSpec.Names {
					varTypes[name.Name] = valueSpec.Type
				}
			}
		case *ast.AssignStmt:
			if len(typed.Rhs) != 1 || len(typed.Lhs) == 0 {
				break
			}
			lhsIdent, ok := typed.Lhs[0].(*ast.Ident)
			if !ok {
				break
			}
			switch right := unwrapCatchParen(typed.Rhs[0]).(type) {
			case *ast.TypeAssertExpr:
				varTypes[lhsIdent.Name] = right.Type
			case *ast.CompositeLit:
				varTypes[lhsIdent.Name] = right.Type
			case *ast.CallExpr:
				if typeExpr := callResultTypeExpr(right, importAliases, resolver, callResultTypes); typeExpr != nil {
					varTypes[lhsIdent.Name] = typeExpr
				}
			case *ast.UnaryExpr:
				if composite, ok := unwrapCatchParen(right.X).(*ast.CompositeLit); ok && right.Op == token.AND {
					varTypes[lhsIdent.Name] = &ast.StarExpr{X: composite.Type}
				}
			}
		}
		return true
	})
	return localFuncs, methodsByReceiver, uniqueMethods, varTypes
}

/// Agent:::callResultTypeExpr build a variable type expression from a function call
func callResultTypeExpr(call *ast.CallExpr, importAliases map[string]string, resolver ImportNameResolver, callResultTypes CallResultTypeResolver) ast.Expr {
	if callResultTypes == nil {
		return nil
	}
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	root, ok := selector.X.(*ast.Ident)
	if !ok {
		return nil
	}
	importPath, ok := resolveQualifierPath(root.Name, importAliases, resolver)
	if !ok {
		return nil
	}
	typeImportPath, typeName, pointer, ok := callResultTypes(importPath, selector.Sel.Name)
	if !ok || typeName == "" {
		return nil
	}
	qualifier := ""
	if typeImportPath == importPath {
		qualifier = root.Name
	} else {
		for alias, path := range importAliases {
			if path == typeImportPath {
				qualifier = alias
				break
			}
		}
	}
	if qualifier == "" {
		return nil
	}
	var typeExpr ast.Expr = &ast.SelectorExpr{X: ast.NewIdent(qualifier), Sel: ast.NewIdent(typeName)}
	if pointer {
		typeExpr = &ast.StarExpr{X: typeExpr}
	}
	return typeExpr
}

/// Agent:::resultFieldInfo summarize a result field list
func resultFieldInfo(results *ast.FieldList) callResultInfo {
	if results == nil {
		return callResultInfo{}
	}
	count := 0
	var lastType ast.Expr
	for _, field := range results.List {
		fieldCount := len(field.Names)
		if fieldCount == 0 {
			fieldCount = 1
		}
		count += fieldCount
		lastType = field.Type
	}
	ident, ok := unwrapCatchParen(lastType).(*ast.Ident)
	return callResultInfo{count: count, lastIsError: ok && ident.Name == "error"}
}

/// Agent:::receiverTypeName extract a receiver's named type
func receiverTypeName(expr ast.Expr) string {
	expr = unwrapCatchTypeExpr(expr)
	switch typed := expr.(type) {
	case *ast.Ident:
		return typed.Name
	case *ast.IndexExpr:
		return receiverTypeName(typed.X)
	}
	return ""
}

/// Agent:::recordFieldTypes record named parameter and result variable types
func recordFieldTypes(fields *ast.FieldList, varTypes map[string]ast.Expr) {
	if fields == nil {
		return
	}
	for _, field := range fields.List {
		for _, name := range field.Names {
			varTypes[name.Name] = field.Type
		}
	}
}

/// Agent:::importQualifierPaths map source qualifiers to import paths
func importQualifierPaths(file *ast.File) map[string]string {
	result := map[string]string{}
	for _, spec := range file.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}
		if spec.Name != nil {
			if spec.Name.Name == "_" || spec.Name.Name == "." {
				continue
			}
			result[spec.Name.Name] = path
			continue
		}
		base := path
		if slash := strings.LastIndex(base, "/"); slash >= 0 {
			base = base[slash+1:]
		}
		result[base] = path
	}
	return result
}

/// Agent:::resolveQualifierPath resolve a source qualifier to an import path
func resolveQualifierPath(name string, aliases map[string]string, resolver ImportNameResolver) (string, bool) {
	if path, ok := aliases[name]; ok {
		return path, true
	}
	if resolver != nil {
		path, ok, err := resolver(name)
		if err == nil && ok {
			return path, true
		}
	}
	return "", false
}

/// Agent:::unwrapCatchParen strip redundant parentheses around an expression
func unwrapCatchParen(expression ast.Expr) ast.Expr {
	for {
		paren, ok := expression.(*ast.ParenExpr)
		if !ok {
			return expression
		}
		expression = paren.X
	}
}

/// Agent:::unwrapCatchTypeExpr strip pointers and parentheses from a type expression
func unwrapCatchTypeExpr(expression ast.Expr) ast.Expr {
	for {
		switch typed := expression.(type) {
		case *ast.ParenExpr:
			expression = typed.X
		case *ast.StarExpr:
			expression = typed.X
		default:
			return expression
		}
	}
}

/// Agent:::nextCatchTempName allocate a unique temp name for reassignment catch
func nextCatchTempName(identifiers map[string]bool, counter *int) string {
	for {
		*counter = *counter + 1
		name := "___temp_err"
		if *counter > 1 {
			name = fmt.Sprintf("___temp_err_%d", *counter)
		}
		if !identifiers[name] {
			identifiers[name] = true
			return name
		}
	}
}

/// Agent:::catchParseError convert a parser error into a dialect error
func catchParseError(filename string, err error) error {
	if list, ok := err.(scanner.ErrorList); ok && len(list) > 0 {
		first := list[0]
		return &Error{File: filename, Line: first.Pos.Line, Column: first.Pos.Column, Msg: first.Msg}
	}
	return &Error{File: filename, Msg: err.Error()}
}

/// Agent:::offsetInFile convert a token position to a byte offset
func offsetInFile(fset *token.FileSet, pos token.Pos) int {
	return fset.File(pos).Offset(pos)
}
