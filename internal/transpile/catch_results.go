package transpile

import (
	"go/types"

	"github.com/fr1g/fgo/internal/itsmygo"
)

/// Agent:::importPackage load a package through itsmygo or raw Go importer
func (c *Context) importPackage(importPath string) (*itsmygo.Plan, *types.Package, error) {
	plan, err := c.planFor(importPath)
	if err != nil {
		return nil, nil, err
	}
	if plan != nil && plan.TypePkg != nil {
		return plan, plan.TypePkg, nil
	}
	pkg, err := c.Importer.Import(importPath)
	if err != nil {
		return nil, nil, err
	}
	return nil, pkg, nil
}

/// Agent:::memberLookupName resolve an FGO member name back to its Go name
func memberLookupName(plan *itsmygo.Plan, member string) string {
	if plan != nil {
		if mapped, ok := plan.FinalNames[member]; ok {
			return mapped
		}
	}
	return member
}

/// Agent:::resolveCallResults resolve a package member's result list
func (c *Context) resolveCallResults(importPath string, member string) (int, bool, bool) {
	if importPath == "fmt" && member == "ReadLine" {
		return 2, true, true
	}
	plan, pkg, err := c.importPackage(importPath)
	if err != nil || pkg == nil {
		return 0, false, false
	}
	original := memberLookupName(plan, member)
	object := pkg.Scope().Lookup(original)
	if object == nil {
		object = pkg.Scope().Lookup(member)
	}
	function, ok := object.(*types.Func)
	if !ok {
		return 0, false, false
	}
	return signatureResultInfo(function.Type())
}

/// Agent:::resolveCallResultTypes resolve a package function's first named result type
func (c *Context) resolveCallResultTypes(importPath string, member string) (string, string, bool, bool) {
	plan, pkg, err := c.importPackage(importPath)
	if err != nil || pkg == nil {
		return "", "", false, false
	}
	original := memberLookupName(plan, member)
	object := pkg.Scope().Lookup(original)
	if object == nil {
		object = pkg.Scope().Lookup(member)
	}
	function, ok := object.(*types.Func)
	if !ok {
		return "", "", false, false
	}
	signature, ok := function.Type().(*types.Signature)
	if !ok || signature.Results().Len() == 0 {
		return "", "", false, false
	}
	result := types.Unalias(signature.Results().At(0).Type())
	pointer := false
	if ptr, ok := result.(*types.Pointer); ok {
		pointer = true
		result = types.Unalias(ptr.Elem())
	}
	named, ok := result.(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return "", "", false, false
	}
	return named.Obj().Pkg().Path(), named.Obj().Name(), pointer, true
}

/// Agent:::resolveTypeMethodResults resolve a named type method's result list
func (c *Context) resolveTypeMethodResults(importPath string, typeName string, method string) (int, bool, bool) {
	plan, pkg, err := c.importPackage(importPath)
	if err != nil || pkg == nil {
		return 0, false, false
	}
	original := memberLookupName(plan, typeName)
	object := pkg.Scope().Lookup(original)
	if object == nil {
		object = pkg.Scope().Lookup(typeName)
	}
	typeNameObject, ok := object.(*types.TypeName)
	if !ok {
		return 0, false, false
	}
	field, _, _ := types.LookupFieldOrMethod(typeNameObject.Type(), true, pkg, method)
	function, ok := field.(*types.Func)
	if !ok {
		return 0, false, false
	}
	return signatureResultInfo(function.Type())
}

/// Agent:::signatureResultInfo summarize a signature's result list
func signatureResultInfo(candidate types.Type) (int, bool, bool) {
	signature, ok := candidate.(*types.Signature)
	if !ok {
		return 0, false, false
	}
	results := signature.Results()
	if results == nil || results.Len() == 0 {
		return 0, false, true
	}
	errorType := types.Universe.Lookup("error").Type()
	last := results.At(results.Len() - 1).Type()
	return results.Len(), types.Identical(last, errorType), true
}
