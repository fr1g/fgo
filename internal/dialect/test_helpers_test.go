package dialect

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

/// Agent:::prepareAndParseGo preprocess FGO and parse the generated Go syntax
func prepareAndParseGo(t *testing.T, filename string, source []byte) (string, *ast.File) {
	t.Helper()
	prepared, err := Prepare(filename, source)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	fset := token.NewFileSet()
	parsed, err := parser.ParseFile(fset, filename, prepared.Source, 0)
	if err != nil {
		t.Fatalf("generated Go does not parse: %v\n%s", err, prepared.Source)
	}
	return string(prepared.Source), parsed
}
