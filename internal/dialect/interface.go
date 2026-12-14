package dialect

import (
	"go/token"
)

/// Agent:::rewriteInterfaceMethods normalize interface method signatures
func rewriteInterfaceMethods(filename string, source []byte) ([]byte, error) {
	tokens, positions, err := scanTokens(filename, source)
	if err != nil {
		return nil, err
	}
	names := collectTypeNames(tokens)
	edits := make([]Edit, 0)
	for index := 0; index < len(tokens); index++ {
		if tokens[index].tok != token.INTERFACE {
			continue
		}
		if index+1 >= len(tokens) || tokens[index+1].tok != token.LBRACE {
			continue
		}
		closeIndex := matchDelimiter(tokens, index+1, token.LBRACE, token.RBRACE)
		if closeIndex < 0 {
			continue
		}
		for cursor := index + 2; cursor < closeIndex; cursor++ {
			if tokens[cursor].tok != token.IDENT || cursor+1 >= closeIndex || tokens[cursor+1].tok != token.LPAREN {
				continue
			}
			paramsClose := matchDelimiter(tokens, cursor+1, token.LPAREN, token.RPAREN)
			if paramsClose < 0 {
				continue
			}
			text, err := normalizeFieldList(filename, source, tokens, positions, names, cursor+1, paramsClose, "parameter")
			if err != nil {
				return nil, err
			}
			start := positions.offset(tokens[cursor+1].pos)
			stop := positions.offset(tokens[paramsClose].pos) + tokenWidth(tokens[paramsClose])
			edits = append(edits, Edit{Start: start, End: stop, Replace: []byte("(" + text + ")")})
			resultStart := paramsClose + 1
			if resultStart >= closeIndex {
				continue
			}
			if tokens[resultStart].tok == token.LPAREN {
				resultClose := matchDelimiter(tokens, resultStart, token.LPAREN, token.RPAREN)
				if resultClose < 0 {
					continue
				}
				text, err := normalizeFieldList(filename, source, tokens, positions, names, resultStart, resultClose, "result")
				if err != nil {
					return nil, err
				}
				start := positions.offset(tokens[resultStart].pos)
				stop := positions.offset(tokens[resultClose].pos) + tokenWidth(tokens[resultClose])
				edits = append(edits, Edit{Start: start, End: stop, Replace: []byte("(" + text + ")")})
				cursor = resultClose
				continue
			}
			if tokens[resultStart].tok == token.SEMICOLON || tokens[resultStart].tok == token.RBRACE {
				continue
			}
			if isKnownTypeStart(tokens, resultStart, names) {
				parsed, err := parseTypeAt(source, tokens, positions, resultStart)
				if err != nil {
					return nil, err
				}
				start := positions.offset(tokens[resultStart].pos)
				stop := positions.offset(tokens[parsed.end-1].pos) + tokenWidth(tokens[parsed.end-1])
				edits = append(edits, Edit{Start: start, End: stop, Replace: []byte(parsed.goText)})
				cursor = parsed.end - 1
			}
		}
		index = closeIndex
	}
	return applyEdits(source, edits), nil
}
