package dialect

import (
	"go/token"
)

/// Agent:::rewriteTypeExpressions translate postfix types in expressions
func rewriteTypeExpressions(filename string, source []byte) ([]byte, error) {
	tokens, positions, err := scanTokens(filename, source)
	if err != nil {
		return nil, err
	}
	edits := make([]Edit, 0)
	for index := 0; index < len(tokens); index++ {
		if tokens[index].tok == token.QUO && index+2 < len(tokens) && tokens[index+1].tok == token.LBRACK && tokens[index+2].tok == token.RBRACK {
			if edit, ok := typeExpressionEdit(source, tokens, positions, index, index+3); ok {
				edits = append(edits, edit)
				index += 2
			}
			continue
		}
		if tokens[index].tok == token.LBRACK && index+1 < len(tokens) && tokens[index+1].tok == token.RBRACK {
			if index == 0 || tokens[index-1].tok == token.QUO {
				continue
			}
			if !tokensAdjacent(positions, tokens[index-1], tokens[index]) {
				continue
			}
			if edit, ok := typeExpressionEdit(source, tokens, positions, index, index+2); ok {
				edits = append(edits, edit)
				index++
			}
			continue
		}
		if tokens[index].tok == token.LBRACK && index+1 < len(tokens) && tokens[index+1].tok != token.RBRACK {
			if index == 0 || !tokensAdjacent(positions, tokens[index-1], tokens[index]) {
				continue
			}
			closeIndex := matchDelimiter(tokens, index, token.LBRACK, token.RBRACK)
			if closeIndex > 0 && closeIndex+1 < len(tokens) && tokens[closeIndex+1].tok == token.LBRACE {
				if edit, ok := typeExpressionEdit(source, tokens, positions, index, closeIndex+1); ok {
					edits = append(edits, edit)
					index = closeIndex
				}
			}
			continue
		}
		if tokens[index].tok == token.IDENT && (tokens[index].lit == "make" || tokens[index].lit == "new") {
			if index+2 < len(tokens) && tokens[index+1].tok == token.LPAREN && isKnownTypeStart(tokens, index+2, collectTypeNames(tokens)) {
				parsed, err := parseTypeAt(source, tokens, positions, index+2)
				if err == nil {
					start := positions.offset(tokens[index+2].pos)
					stop := positions.offset(tokens[parsed.end-1].pos) + tokenWidth(tokens[parsed.end-1])
					edits = append(edits, Edit{Start: start, End: stop, Replace: []byte(parsed.goText)})
					index = parsed.end - 1
				}
			}
		}
	}
	return applyEdits(source, edits), nil
}

/// Agent:::typeExpressionEdit replace a type ending at suffixEnd
func typeExpressionEdit(source []byte, tokens []tokenInfo, positions tokenPositions, suffixStart, suffixEnd int) (Edit, bool) {
	lower := typeStartBound(tokens, suffixStart)
	for start := lower; start < suffixStart; start++ {
		parsed, err := parseTypeAt(source, tokens, positions, start)
		if err != nil {
			continue
		}
		if parsed.end != suffixEnd {
			continue
		}
		startOffset := positions.offset(tokens[start].pos)
		endOffset := positions.offset(tokens[parsed.end-1].pos) + tokenWidth(tokens[parsed.end-1])
		return Edit{Start: startOffset, End: endOffset, Replace: []byte(parsed.goText)}, true
	}
	return Edit{}, false
}

/// Agent:::typeStartBound find the lower token bound for a type expression
func typeStartBound(tokens []tokenInfo, suffixStart int) int {
	for index := suffixStart - 1; index >= 0; index-- {
		switch tokens[index].tok {
		case token.ASSIGN, token.DEFINE, token.COMMA, token.SEMICOLON,
			token.COLON, token.LPAREN, token.LBRACE, token.LBRACK, token.RETURN,
			token.CASE, token.VAR, token.CONST:
			return index + 1
		}
	}
	return 0
}

/// Agent:::tokensAdjacent report whether two tokens touch without whitespace
func tokensAdjacent(positions tokenPositions, left, right tokenInfo) bool {
	return positions.offset(left.pos)+tokenWidth(left) == positions.offset(right.pos)
}
