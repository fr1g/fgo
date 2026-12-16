package transpile

import (
	"go/types"
)

/// Agent:::resolveCallResults resolve a package member's result list
func (c *Context) resolveCallResults(importPath string, member string) (int, bool, bool) {
	if importPath == "fmt" && member == "ReadLine" {
		return 2, true, true
	}
	plan, err := c.planFor(importPath)
	if err != nil || plan == nil || plan.TypePkg == nil {
		return 0, false, false
	}
	original := member
	if mapped, ok := plan.FinalNames[member]; ok {
		original = mapped
	}
	object := plan.TypePkg.Scope().Lookup(original)
	if object == nil {
		object = plan.TypePkg.Scope().Lookup(member)
	}
	function, ok := object.(*types.Func)
	if !ok {
		return 0, false, false
	}
	return signatureResultInfo(function.Type())
}

/// Agent:::resolveTypeMethodResults resolve a named type method's result list
func (c *Context) resolveTypeMethodResults(importPath string, typeName string, method string) (int, bool, bool) {
	plan, err := c.planFor(importPath)
	if err != nil || plan == nil || plan.TypePkg == nil {
		return 0, false, false
	}
	original := typeName
	if mapped, ok := plan.FinalNames[typeName]; ok {
		original = mapped
	}
	object := plan.TypePkg.Scope().Lookup(original)
	if object == nil {
		object = plan.TypePkg.Scope().Lookup(typeName)
	}
	typeNameObject, ok := object.(*types.TypeName)
	if !ok {
		return 0, false, false
	}
	field, _, _ := types.LookupFieldOrMethod(typeNameObject.Type(), true, plan.TypePkg, method)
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
