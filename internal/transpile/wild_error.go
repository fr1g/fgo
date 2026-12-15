package transpile

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strconv"

	"github.com/fr1g/fgo/internal/fgoflags"
	"github.com/fr1g/fgo/internal/wrapgen"
)

// / wildErrorRewriter rewrites single-variable error-returning calls silently
type wildErrorRewriter struct {
	context     *Context
	fset        *token.FileSet
	filename    string
	file        *ast.File
	identifiers map[string]bool
	bindings    map[string]importBinding
	functions   map[string]*ast.FuncType
	edits       []textEdit
	warnings    []string
	counter     int
	fmtAlias    string
	fmtMember   string
	fmtReady    bool
}

/// Agent:::rewriteWildErrors allow single-variable assignments to swallow errors
func (c *Context) rewriteWildErrors(fset *token.FileSet, filename string, file *ast.File, source []byte, bindings map[string]importBinding, identifiers map[string]bool) ([]textEdit, []string, error) {
	rewriter := &wildErrorRewriter{
		context:     c,
		fset:        fset,
		filename:    filename,
		file:        file,
		identifiers: identifiers,
		bindings:    bindings,
		functions:   make(map[string]*ast.FuncType),
	}
	for _, declaration := range file.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if !ok || function.Recv != nil || function.Name == nil {
			continue
		}
		rewriter.functions[function.Name.Name] = function.Type
	}
	ast.Inspect(file, func(node ast.Node) bool {
		switch typed := node.(type) {
		case *ast.BlockStmt:
			rewriter.processStatements(typed.List)
		case *ast.CaseClause:
			rewriter.processStatements(typed.Body)
		case *ast.CommClause:
			rewriter.processStatements(typed.Body)
		}
		return true
	})
	return rewriter.edits, rewriter.warnings, nil
}

/// Agent:::processStatements inspect assignments directly in a statement list
func (r *wildErrorRewriter) processStatements(statements []ast.Stmt) {
	for _, statement := range statements {
		assignment, ok := statement.(*ast.AssignStmt)
		if !ok {
			continue
		}
		r.processAssignment(assignment)
	}
}

/// Agent:::processAssignment rewrite one single-variable error-returning call
func (r *wildErrorRewriter) processAssignment(assignment *ast.AssignStmt) {
	if len(assignment.Lhs) != 1 || len(assignment.Rhs) != 1 {
		return
	}
	if assignment.Tok != token.ASSIGN && assignment.Tok != token.DEFINE {
		return
	}
	target, ok := assignment.Lhs[0].(*ast.Ident)
	if !ok || target.Name == "_" {
		return
	}
	call, ok := unwrapParenExpr(assignment.Rhs[0]).(*ast.CallExpr)
	if !ok || !r.callReturnsValueError(call) {
		return
	}
	fmtAlias, fmtMember, err := r.ensureFmtPrint()
	if err != nil {
		return
	}
	tempName := r.nextWildErrorName()
	if r.context.effectiveMode() == fgoflags.ModeLearner {
		location := r.fset.Position(assignment.Pos())
		r.warnings = append(r.warnings, fmt.Sprintf("%s:%d:%d: learner mode: Go requires explicit error handling; FGO captures the error into %s, prints it to stdout and ignores it", r.filename, location.Line, location.Column, tempName))
	}
	if assignment.Tok == token.ASSIGN {
		start := offsetOf(r.fset, assignment.Pos())
		r.edits = append(r.edits, textEdit{start: start, end: start, replace: []byte("var " + tempName + " error; ")})
	}
	lhsEnd := offsetOf(r.fset, target.End())
	r.edits = append(r.edits, textEdit{start: lhsEnd, end: lhsEnd, replace: []byte(", " + tempName)})
	end := offsetOf(r.fset, assignment.End())
	suffix := "; if " + tempName + " != nil { " + fmtAlias + "." + fmtMember + "(" + tempName + ") }"
	r.edits = append(r.edits, textEdit{start: end, end: end, replace: []byte(suffix)})
}

/// Agent:::callReturnsValueError resolve whether a call returns (T, error)
func (r *wildErrorRewriter) callReturnsValueError(call *ast.CallExpr) bool {
	switch function := unwrapParenExpr(call.Fun).(type) {
	case *ast.Ident:
		return funcTypeReturnsValueError(r.functions[function.Name])
	case *ast.SelectorExpr:
		root, ok := function.X.(*ast.Ident)
		if !ok || root.Obj != nil {
			return false
		}
		binding, ok := r.bindings[root.Name]
		if !ok || binding.plan == nil {
			return false
		}
		if _, virtual := binding.plan.VirtualRules[function.Sel.Name]; virtual {
			return function.Sel.Name == "ReadLine"
		}
		if binding.plan.TypePkg == nil {
			return false
		}
		original := function.Sel.Name
		if mapped, ok := binding.plan.FinalNames[function.Sel.Name]; ok {
			original = mapped
		}
		object := binding.plan.TypePkg.Scope().Lookup(original)
		fn, ok := object.(*types.Func)
		if !ok {
			return false
		}
		signature, ok := fn.Type().(*types.Signature)
		if !ok {
			return false
		}
		return signatureReturnsValueError(signature)
	default:
		return false
	}
}

/// Agent:::funcTypeReturnsValueError inspect a local FuncType result list
func funcTypeReturnsValueError(functionType *ast.FuncType) bool {
	if functionType == nil || functionType.Results == nil {
		return false
	}
	count := 0
	var lastType ast.Expr
	for _, field := range functionType.Results.List {
		fieldCount := len(field.Names)
		if fieldCount == 0 {
			fieldCount = 1
		}
		count += fieldCount
		lastType = field.Type
	}
	if count != 2 {
		return false
	}
	ident, ok := lastType.(*ast.Ident)
	return ok && ident.Name == "error"
}

/// Agent:::signatureReturnsValueError inspect a types.Signature result list
func signatureReturnsValueError(signature *types.Signature) bool {
	if signature == nil {
		return false
	}
	results := signature.Results()
	if results == nil || results.Len() != 2 {
		return false
	}
	errorType := types.Universe.Lookup("error").Type()
	return types.Identical(results.At(1).Type(), errorType)
}

/// Agent:::ensureFmtPrint ensure a wrapper import and print member for wild errors
func (r *wildErrorRewriter) ensureFmtPrint() (string, string, error) {
	if r.fmtReady {
		return r.fmtAlias, r.fmtMember, nil
	}
	for _, binding := range r.bindings {
		if binding.plan == nil || binding.plan.ImportPath != "fmt" || binding.alias == "" {
			continue
		}
		member := binding.plan.Final["Println"]
		if member == "" {
			member = "PrintLine"
		}
		r.fmtAlias = binding.alias
		r.fmtMember = member
		r.fmtReady = true
		return r.fmtAlias, r.fmtMember, nil
	}
	plan, err := r.context.planFor("fmt")
	if err != nil {
		return "", "", err
	}
	if _, err := r.context.wrapperFor(plan); err != nil {
		return "", "", err
	}
	alias := uniqueAlias("fgo_"+sanitizeImportPath("fmt"), r.identifiers)
	r.identifiers[alias] = true
	member := plan.Final["Println"]
	if member == "" {
		member = "PrintLine"
	}
	wrapperPath := wrapgen.WrapperImportPath(r.context.ModulePath, "fmt")
	position := offsetOf(r.fset, r.file.Name.End())
	insert := "; import " + alias + " " + strconv.Quote(wrapperPath)
	r.edits = append(r.edits, textEdit{start: position, end: position, replace: []byte(insert)})
	r.fmtAlias = alias
	r.fmtMember = member
	r.fmtReady = true
	return r.fmtAlias, r.fmtMember, nil
}

/// Agent:::nextWildErrorName allocate a unique wild error temp variable name
func (r *wildErrorRewriter) nextWildErrorName() string {
	for {
		r.counter++
		name := "___temp_wild_error_" + strconv.Itoa(r.counter)
		if !r.identifiers[name] {
			r.identifiers[name] = true
			return name
		}
	}
}

/// Agent:::unwrapParenExpr strip redundant parentheses around an expression
func unwrapParenExpr(expression ast.Expr) ast.Expr {
	for {
		paren, ok := expression.(*ast.ParenExpr)
		if !ok {
			return expression
		}
		expression = paren.X
	}
}
