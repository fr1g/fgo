package shadow

import (
	"go/build"
	"go/parser"
	"go/scanner"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/fr1g/fgo/internal/itsmygo"
)

// scannedToken is one token collected while scanning an FGO file.
type scannedToken struct {
	tok token.Token
	lit string
}

/// Agent:::MissingDependencies list external source imports not covered by go.mod
func (p *Project) MissingDependencies(registry *itsmygo.Registry) ([]string, error) {
	imported, err := p.collectImportPaths(registry)
	if err != nil {
		return nil, err
	}
	missing := make([]string, 0)
	seen := map[string]bool{}
	for _, importPath := range imported {
		if !isExternalDependency(importPath, p.ModulePath) {
			continue
		}
		if p.hasLocalReplacement(importPath) {
			continue
		}
		if p.hasRequirement(importPath) {
			continue
		}
		if seen[importPath] {
			continue
		}
		seen[importPath] = true
		missing = append(missing, importPath)
	}
	sort.Strings(missing)
	return missing, nil
}

/// Agent:::collectImportPaths scan project FGO and Go source imports
func (p *Project) collectImportPaths(registry *itsmygo.Registry) ([]string, error) {
	qualifiers := itsmygoQualifierPaths(registry)
	imported := make([]string, 0)
	err := filepath.WalkDir(p.Root, func(sourcePath string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if sourcePath == p.Root {
			return nil
		}
		if entry.IsDir() {
			name := entry.Name()
			if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
				return filepath.SkipDir
			}
			if pathInside(sourcePath, p.GengoDir) {
				return filepath.SkipDir
			}
			if _, err := os.Stat(filepath.Join(sourcePath, "go.mod")); err == nil {
				return filepath.SkipDir
			}
			return nil
		}
		base := entry.Name()
		switch {
		case strings.HasSuffix(base, ".fgo"):
			source, err := os.ReadFile(sourcePath)
			if err != nil {
				return err
			}
			imported = append(imported, fgoSourceImports(source, qualifiers)...)
		case strings.HasSuffix(base, ".go"):
			matched, err := build.Default.MatchFile(filepath.Dir(sourcePath), base)
			if err != nil || !matched {
				return nil
			}
			file, err := parser.ParseFile(token.NewFileSet(), sourcePath, nil, parser.ImportsOnly)
			if err != nil {
				return nil
			}
			for _, spec := range file.Imports {
				if importPath, err := strconv.Unquote(spec.Path.Value); err == nil && importPath != "" {
					imported = append(imported, importPath)
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(imported)
	return imported, nil
}

/// Agent:::itsmygoQualifierPaths map FGO package qualifiers to import paths
func itsmygoQualifierPaths(registry *itsmygo.Registry) map[string]string {
	result := map[string]string{}
	if registry == nil {
		return result
	}
	paths := registry.TablePaths()
	sort.Strings(paths)
	for _, importPath := range paths {
		table := registry.Tables[importPath]
		if table == nil {
			continue
		}
		base := path.Base(importPath)
		if _, exists := result[base]; !exists {
			result[base] = importPath
		}
		for _, rule := range table.Rules {
			if rule.Alias {
				continue
			}
			if len(rule.LHS.Segments()) == 1 && len(rule.RHS.Segments()) == 1 {
				result[rule.RHS.Member()] = importPath
			}
		}
	}
	return result
}

/// Agent:::fgoSourceImports collect import paths from one FGO source file
func fgoSourceImports(source []byte, qualifiers map[string]string) []string {
	fset := token.NewFileSet()
	file := fset.AddFile("source.fgo", -1, len(source))
	var lexer scanner.Scanner
	lexer.Init(file, source, func(token.Position, string) {}, 0)
	tokens := make([]scannedToken, 0, len(source)/4)
	for {
		_, tok, lit := lexer.Scan()
		tokens = append(tokens, scannedToken{tok: tok, lit: lit})
		if tok == token.EOF {
			break
		}
	}
	result := make([]string, 0)
	for index := 0; index < len(tokens); index++ {
		if tokens[index].tok != token.IMPORT || index+1 >= len(tokens) {
			continue
		}
		switch tokens[index+1].tok {
		case token.LBRACE:
			paths, closeIndex := formalImportPaths(tokens, index+1, qualifiers)
			result = append(result, paths...)
			index = closeIndex
		case token.LPAREN:
			paths, closeIndex := groupedImportPaths(tokens, index+1)
			result = append(result, paths...)
			index = closeIndex
		default:
			for cursor := index + 1; cursor < len(tokens); cursor++ {
				if tokens[cursor].tok == token.SEMICOLON || tokens[cursor].tok == token.EOF {
					index = cursor
					break
				}
				if tokens[cursor].tok == token.STRING {
					if importPath, err := strconv.Unquote(tokens[cursor].lit); err == nil && importPath != "" {
						result = append(result, importPath)
					}
					break
				}
			}
		}
	}
	return result
}

/// Agent:::formalImportPaths collect paths from an FGO import list
func formalImportPaths(tokens []scannedToken, open int, qualifiers map[string]string) ([]string, int) {
	result := make([]string, 0)
	index := open + 1
	for index < len(tokens) {
		current := tokens[index]
		if current.tok == token.RBRACE || current.tok == token.EOF {
			return result, index
		}
		if current.tok == token.STRING {
			if importPath, err := strconv.Unquote(current.lit); err == nil && importPath != "" {
				result = append(result, importPath)
			}
			index++
		} else if current.tok == token.IDENT && current.lit != "as" {
			if importPath, ok := qualifiers[current.lit]; ok {
				result = append(result, importPath)
			}
			index++
		} else {
			index++
			continue
		}
		if index+1 < len(tokens) && tokens[index].tok == token.IDENT && tokens[index].lit == "as" {
			index += 2
		}
	}
	return result, len(tokens) - 1
}

/// Agent:::groupedImportPaths collect paths from a native grouped import
func groupedImportPaths(tokens []scannedToken, open int) ([]string, int) {
	result := make([]string, 0)
	for index := open + 1; index < len(tokens); index++ {
		if tokens[index].tok == token.RPAREN || tokens[index].tok == token.EOF {
			return result, index
		}
		if tokens[index].tok == token.STRING {
			if importPath, err := strconv.Unquote(tokens[index].lit); err == nil && importPath != "" {
				result = append(result, importPath)
			}
		}
	}
	return result, len(tokens) - 1
}

/// Agent:::isExternalDependency report whether an import needs a module requirement
func isExternalDependency(importPath, modulePath string) bool {
	if importPath == "" || importPath == "C" || strings.HasPrefix(importPath, ".") || strings.HasPrefix(importPath, "/") {
		return false
	}
	if modulePath != "" && (importPath == modulePath || strings.HasPrefix(importPath, modulePath+"/")) {
		return false
	}
	first := importPath
	if slash := strings.Index(first, "/"); slash >= 0 {
		first = first[:slash]
	}
	return strings.Contains(first, ".")
}

/// Agent:::hasLocalReplacement report whether an import is replaced by a local path
func (p *Project) hasLocalReplacement(importPath string) bool {
	for _, replacement := range p.Replaces {
		if replacement.OldPath == "" {
			continue
		}
		if importPath == replacement.OldPath || strings.HasPrefix(importPath, replacement.OldPath+"/") {
			return true
		}
	}
	return false
}

/// Agent:::hasRequirement report whether go.mod already requires a module for an import
func (p *Project) hasRequirement(importPath string) bool {
	for _, required := range p.Requires {
		if required == "" {
			continue
		}
		if importPath == required || strings.HasPrefix(importPath, required+"/") {
			return true
		}
	}
	return false
}
