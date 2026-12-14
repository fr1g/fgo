package dialect

import (
	"fmt"
	"go/token"
	"sort"
	"strconv"
	"strings"
)

// ImportNameResolver maps an FGO package name such as Format to a Go import path.
type ImportNameResolver func(name string) (string, bool, error)

/// Agent:::stripNativeImportMarkers remove @ before native import paths
func stripNativeImportMarkers(filename string, source []byte) ([]byte, error) {
	out := make([]byte, 0, len(source))
	for index := 0; index < len(source); {
		if isWordAt(source, index, "import") {
			out = append(out, source[index:index+6]...)
			index += 6
			for index < len(source) && (source[index] == ' ' || source[index] == '\t' || source[index] == '\n' || source[index] == '\r') {
				out = append(out, source[index])
				index++
			}
			if index >= len(source) || source[index] != '{' {
				continue
			}
			out = append(out, '{')
			index++
			for index < len(source) && source[index] != '}' {
				if source[index] == '@' {
					next := index + 1
					for next < len(source) && (source[next] == ' ' || source[next] == '\t' || source[next] == '\n' || source[next] == '\r') {
						next++
					}
					if next < len(source) && (source[next] == '"' || source[next] == '\'' || source[next] == '`') {
						index++
						continue
					}
				}
				if source[index] == '"' || source[index] == '\'' || source[index] == '`' {
					end, err := scanQuoted(source, index)
					if err != nil {
						return nil, &Error{File: filename, Msg: "unterminated string in import list"}
					}
					out = append(out, source[index:end]...)
					index = end
					continue
				}
				out = append(out, source[index])
				index++
			}
			if index < len(source) && source[index] == '}' {
				out = append(out, '}')
				index++
			}
			continue
		}
		out = append(out, source[index])
		index++
	}
	return out, nil
}

/// Agent:::isWordAt report whether a word starts at an offset
func isWordAt(source []byte, index int, word string) bool {
	if index+len(word) > len(source) || string(source[index:index+len(word)]) != word {
		return false
	}
	if index > 0 && isIdentifierByte(source[index-1]) {
		return false
	}
	if index+len(word) < len(source) && isIdentifierByte(source[index+len(word)]) {
		return false
	}
	return true
}

/// Agent:::isIdentifierByte report whether a byte can be an identifier byte
func isIdentifierByte(value byte) bool {
	return value == '_' || value >= 'a' && value <= 'z' || value >= 'A' && value <= 'Z' || value >= '0' && value <= '9'
}

/// Agent:::rewriteImportLists turn import { Format, ... } into Go imports
func rewriteImportLists(filename string, source []byte, resolver ImportNameResolver) ([]byte, error) {
	cleaned, err := stripNativeImportMarkers(filename, source)
	if err != nil {
		return nil, err
	}
	source = cleaned
	tokens, positions, err := scanTokens(filename, source)
	if err != nil {
		return nil, err
	}
	edits := make([]Edit, 0)
	for index := 0; index < len(tokens); index++ {
		if tokens[index].tok != token.IMPORT {
			continue
		}
		if index+1 >= len(tokens) || tokens[index+1].tok != token.LBRACE {
			continue
		}
		closeIndex := matchDelimiter(tokens, index+1, token.LBRACE, token.RBRACE)
		if closeIndex < 0 {
			return nil, positions.errorAt(tokens[index].pos, "unterminated formal import list")
		}
		paths := make([]string, 0, 4)
		seen := map[string]bool{}
		for cursor := index + 2; cursor < closeIndex; cursor++ {
			if tokens[cursor].tok == token.COMMA || tokens[cursor].tok == token.SEMICOLON {
				continue
			}
			if tokens[cursor].tok == token.STRING {
				importPath, err := strconv.Unquote(tokens[cursor].lit)
				if err != nil || importPath == "" {
					return nil, positions.errorAt(tokens[cursor].pos, "invalid native import path")
				}
				if !seen[importPath] {
					seen[importPath] = true
					paths = append(paths, importPath)
				}
				continue
			}
			if tokens[cursor].tok != token.IDENT {
				return nil, positions.errorAt(tokens[cursor].pos, "formal import list expects package names or @\"path\"")
			}
			name := tokens[cursor].lit
			if resolver == nil {
				return nil, positions.errorAt(tokens[cursor].pos, "formal import lists require the itsmygo resolver")
			}
			importPath, ok, err := resolver(name)
			if err != nil {
				return nil, positions.errorAt(tokens[cursor].pos, err.Error())
			}
			if !ok {
				return nil, positions.errorAt(tokens[cursor].pos, fmt.Sprintf("unknown FGO package name %q", name))
			}
			if !seen[importPath] {
				seen[importPath] = true
				paths = append(paths, importPath)
			}
		}
		if len(paths) == 0 {
			return nil, positions.errorAt(tokens[index].pos, "formal import list is empty")
		}
		sort.Strings(paths)
		var replacement strings.Builder
		if len(paths) == 1 {
			replacement.WriteString("import ")
			replacement.WriteString(strconv.Quote(paths[0]))
		} else {
			replacement.WriteString("import (")
			for pathIndex, importPath := range paths {
				if pathIndex > 0 {
					replacement.WriteString("; ")
				}
				replacement.WriteString(strconv.Quote(importPath))
			}
			replacement.WriteString(")")
		}
		originalNewlines := strings.Count(string(source[positions.offset(tokens[index].pos):positions.offset(tokens[closeIndex].pos)]), "\n")
		if originalNewlines > 0 {
			replacement.WriteString(strings.Repeat("\n", originalNewlines))
		}
		start := positions.offset(tokens[index].pos)
		stop := positions.offset(tokens[closeIndex].pos) + tokenWidth(tokens[closeIndex])
		edits = append(edits, Edit{Start: start, End: stop, Replace: []byte(replacement.String())})
		index = closeIndex
	}
	return applyEdits(source, edits), nil
}
