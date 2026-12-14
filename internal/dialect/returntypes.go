package dialect

import (
	"go/token"
)

/// Agent:::rewriteReturnTypes normalize types inside returns clauses
func rewriteReturnTypes(filename string, source []byte) ([]byte, error) {
	tokens, positions, err := scanTokens(filename, source)
	if err != nil {
		return nil, err
	}
	names := collectTypeNames(tokens)
	edits := make([]Edit, 0)
	for index := 0; index < len(tokens); index++ {
		if tokens[index].tok != token.IDENT || tokens[index].lit != "returns" {
			continue
		}
		if index > 0 && tokens[index-1].tok == token.PERIOD {
			continue
		}
		if index+1 >= len(tokens) {
			continue
		}
		next := index + 1
		if tokens[next].tok == token.IDENT {
			switch tokens[next].lit {
			case "void", "throwable", "throws":
				continue
			}
		}
		if tokens[next].tok == token.LPAREN {
			closeIndex := matchDelimiter(tokens, next, token.LPAREN, token.RPAREN)
			if closeIndex < 0 {
				continue
			}
			text, err := normalizeFieldList(filename, source, tokens, positions, names, next, closeIndex, "result")
			if err != nil {
				continue
			}
			start := positions.offset(tokens[next].pos)
			stop := positions.offset(tokens[closeIndex].pos) + tokenWidth(tokens[closeIndex])
			edits = append(edits, Edit{Start: start, End: stop, Replace: []byte("(" + text + ")")})
			index = closeIndex
			continue
		}
		if !isKnownTypeStart(tokens, next, names) {
			continue
		}
		parsed, err := parseTypeAt(source, tokens, positions, next)
		if err != nil {
			continue
		}
		start := positions.offset(tokens[next].pos)
		stop := positions.offset(tokens[parsed.end-1].pos) + tokenWidth(tokens[parsed.end-1])
		edits = append(edits, Edit{Start: start, End: stop, Replace: []byte(parsed.goText)})
	}
	return applyEdits(source, edits), nil
}
