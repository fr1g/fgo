package dialect

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
)

/// Agent:::resolveCatches pair catch placeholders with their let statements
func resolveCatches(filename string, source []byte, catches []catchPlaceholder) ([]byte, error) {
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
			if len(assignment.Lhs) != 1 {
				message := "catch requires a single-variable let"
				if reassignment {
					message = "catch requires a single-variable assignment"
				}
				processErr = &Error{File: filename, Line: fset.Position(ifStmt.Pos()).Line, Msg: message}
				return
			}
			lhs, ok := assignment.Lhs[0].(*ast.Ident)
			if !ok {
				message := "catch requires a let variable name"
				if reassignment {
					message = "catch requires an assignment variable name"
				}
				processErr = &Error{File: filename, Line: fset.Position(ifStmt.Pos()).Line, Msg: message}
				return
			}
			if lhs.Name != placeholder.Binding {
				verb := "let declares"
				if reassignment {
					verb = "assignment assigns"
				}
				processErr = &Error{
					File: filename,
					Line: fset.Position(ifStmt.Pos()).Line,
					Msg:  fmt.Sprintf("catch binds %q but the preceding %s %q", placeholder.Binding, verb, lhs.Name),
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
			if placeholder.ErrorName == lhs.Name {
				processErr = &Error{File: filename, Line: fset.Position(ifStmt.Pos()).Line, Msg: "catch error variable must differ from the bound value"}
				return
			}
			if len(assignment.Rhs) != 1 {
				processErr = &Error{File: filename, Line: fset.Position(assignment.Pos()).Line, Msg: "catch requires a single-value expression that returns (value, error)"}
				return
			}
			lhsEnd := offsetInFile(fset, lhs.End())
			headerStart := offsetInFile(fset, ifStmt.If)
			headerEnd := offsetInFile(fset, ifStmt.Body.Lbrace) + 1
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
