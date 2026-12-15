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
		items := make([]formalImportItem, 0, 4)
		seenAliases := map[string]string{}
		cursor := index + 2
		for cursor < closeIndex {
			current := tokens[cursor]
			if current.tok == token.SEMICOLON && current.lit == "\n" && cursor+1 == closeIndex {
				cursor++
				break
			}
			var importPath string
			switch current.tok {
			case token.STRING:
				unquoted, err := strconv.Unquote(current.lit)
				if err != nil || unquoted == "" {
					return nil, positions.errorAt(current.pos, "invalid native import path")
				}
				importPath = unquoted
				cursor++
			case token.IDENT:
				name := current.lit
				if name == "as" {
					return nil, positions.errorAt(current.pos, "formal import list expects package names or @\"path\"")
				}
				if resolver == nil {
					return nil, positions.errorAt(current.pos, "formal import lists require the itsmygo resolver")
				}
				resolved, ok, err := resolver(name)
				if err != nil {
					return nil, positions.errorAt(current.pos, err.Error())
				}
				if !ok {
					return nil, positions.errorAt(current.pos, fmt.Sprintf("unknown FGO package name %q", name))
				}
				importPath = resolved
				cursor++
			default:
				return nil, positions.errorAt(current.pos, "formal import list expects package names or @\"path\"")
			}
			alias := ""
			aliasPos := token.NoPos
			if cursor < closeIndex && tokens[cursor].tok == token.IDENT && tokens[cursor].lit == "as" {
				aliasPos = tokens[cursor].pos
				cursor++
				if cursor >= closeIndex || tokens[cursor].tok != token.IDENT {
					return nil, positions.errorAt(aliasPos, "import alias requires an identifier")
				}
				alias = tokens[cursor].lit
				if !token.IsIdentifier(alias) || token.IsKeyword(alias) || alias == "_" || alias == "." {
					return nil, positions.errorAt(tokens[cursor].pos, fmt.Sprintf("invalid import alias %q", alias))
				}
				cursor++
			}
			if previousAlias, exists := seenAliases[importPath]; exists {
				if previousAlias != alias {
					return nil, positions.errorAt(current.pos, fmt.Sprintf("import path %q is listed more than once with different aliases", importPath))
				}
			} else {
				seenAliases[importPath] = alias
				items = append(items, formalImportItem{ImportPath: importPath, Alias: alias})
			}
			if cursor >= closeIndex {
				break
			}
			switch tokens[cursor].tok {
			case token.COMMA:
				cursor++
				continue
			case token.SEMICOLON:
				if tokens[cursor].lit == "\n" && cursor+1 == closeIndex {
					cursor++
					break
				}
				return nil, positions.errorAt(tokens[cursor].pos, "formal import list items must be separated by commas")
			default:
				return nil, positions.errorAt(tokens[cursor].pos, "formal import list items must be separated by commas")
			}
		}
		if len(items) == 0 {
			return nil, positions.errorAt(tokens[index].pos, "formal import list is empty")
		}
		sort.Slice(items, func(left, right int) bool {
			if items[left].ImportPath == items[right].ImportPath {
				return items[left].Alias < items[right].Alias
			}
			return items[left].ImportPath < items[right].ImportPath
		})
		var replacement strings.Builder
		if len(items) == 1 {
			replacement.WriteString("import ")
			replacement.WriteString(formatFormalImportItem(items[0]))
		} else {
			replacement.WriteString("import (")
			for itemIndex, item := range items {
				if itemIndex > 0 {
					replacement.WriteString("; ")
				}
				replacement.WriteString(formatFormalImportItem(item))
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

// formalImportItem is one resolved item in a formal import list.
type formalImportItem struct {
	ImportPath string
	Alias      string
}

/// Agent:::formatFormalImportItem render one formal import item as Go syntax
func formatFormalImportItem(item formalImportItem) string {
	if item.Alias == "" {
		return strconv.Quote(item.ImportPath)
	}
	return item.Alias + " " + strconv.Quote(item.ImportPath)
}
