package dialect

import (
	"go/token"
)

/// Agent:::normalizeControlHeaders accept while and parenthesized loop headers
func normalizeControlHeaders(filename string, source []byte) ([]byte, error) {
	tokens, positions, err := scanTokens(filename, source)
	if err != nil {
		return nil, err
	}
	edits := make([]Edit, 0)
	for index := 0; index < len(tokens); index++ {
		if tokens[index].tok == token.IDENT && tokens[index].lit == "predict" && startsStatement(tokens, index) {
			if index+1 >= len(tokens) || tokens[index+1].tok != token.LBRACE {
				continue
			}
			closeIndex := matchDelimiter(tokens, index+1, token.LBRACE, token.RBRACE)
			if closeIndex < 0 {
				continue
			}
			start := positions.offset(tokens[index].pos)
			edits = append(edits,
				Edit{Start: start, End: start + tokenWidth(tokens[index]), Replace: []byte("defer func() ")},
				Edit{Start: positions.offset(tokens[closeIndex].pos) + tokenWidth(tokens[closeIndex]), End: positions.offset(tokens[closeIndex].pos) + tokenWidth(tokens[closeIndex]), Replace: []byte("()")},
			)
			continue
		}
		if tokens[index].tok == token.IDENT && tokens[index].lit == "while" {
			if !startsStatement(tokens, index) {
				continue
			}
			start := positions.offset(tokens[index].pos)
			edits = append(edits, Edit{Start: start, End: start + len(tokens[index].lit), Replace: []byte("for  ")})
			conditionStart := index + 1
			conditionEnd := conditionStart
			if index+1 < len(tokens) && tokens[index+1].tok == token.LPAREN {
				closeIndex := matchDelimiter(tokens, index+1, token.LPAREN, token.RPAREN)
				if closeIndex > 0 && closeIndex+1 < len(tokens) && tokens[closeIndex+1].tok == token.LBRACE {
					edits = append(edits, blankToken(positions, tokens[index+1]), blankToken(positions, tokens[closeIndex]))
					conditionStart = index + 2
					conditionEnd = closeIndex
				}
			} else if index+2 < len(tokens) && tokens[index+2].tok == token.LBRACE {
				conditionEnd = index + 2
			}
			if conditionEnd == conditionStart+1 &&
				tokens[conditionStart].tok == token.IDENT &&
				tokens[conditionStart].lit == "true" {
				edits = append(edits, blankToken(positions, tokens[conditionStart]))
			}
			continue
		}
		if tokens[index].tok != token.FOR {
			continue
		}
		if index+1 >= len(tokens) || tokens[index+1].tok != token.LPAREN {
			continue
		}
		closeIndex := matchDelimiter(tokens, index+1, token.LPAREN, token.RPAREN)
		if closeIndex < 0 || closeIndex+1 >= len(tokens) || tokens[closeIndex+1].tok != token.LBRACE {
			continue
		}
		edits = append(edits, blankToken(positions, tokens[index+1]), blankToken(positions, tokens[closeIndex]))
	}
	return applyEdits(source, edits), nil
}

/// Agent:::startsStatement report whether a token begins a statement
func startsStatement(tokens []tokenInfo, index int) bool {
	if index == 0 {
		return true
	}
	switch tokens[index-1].tok {
	case token.SEMICOLON, token.LBRACE, token.RBRACE, token.COLON:
		return true
	default:
		return false
	}
}
