package dialect

import (
	"go/token"
)

type delimiterFrame struct {
	open token.Token
	call bool
}

/// Agent:::rewriteOutArguments translate out arguments into address-of arguments
func rewriteOutArguments(filename string, source []byte) ([]byte, error) {
	tokens, positions, err := scanTokens(filename, source)
	if err != nil {
		return nil, err
	}
	stack := make([]delimiterFrame, 0, 16)
	edits := make([]Edit, 0)
	for index, current := range tokens {
		switch current.tok {
		case token.LPAREN:
			stack = append(stack, delimiterFrame{open: token.LPAREN, call: isCallArgumentParen(tokens, index)})
			continue
		case token.LBRACK, token.LBRACE:
			stack = append(stack, delimiterFrame{open: current.tok})
			continue
		case token.RPAREN, token.RBRACK, token.RBRACE:
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
			continue
		}
		if current.tok != token.IDENT || current.lit != "out" {
			continue
		}
		if index > 0 && tokens[index-1].tok == token.PERIOD {
			continue
		}
		if index+1 >= len(tokens) || tokens[index+1].tok != token.IDENT {
			continue
		}
		if !isOutArgumentPosition(tokens, index, stack) {
			if outStartsDeclaration(tokens, index, stack) {
				continue
			}
			return nil, positions.errorAt(current.pos, "out is only allowed as a function call argument before an addressable target")
		}
		start := positions.offset(current.pos)
		width := tokenWidth(current)
		if width < 1 {
			width = 1
		}
		replacement := []byte("&")
		for len(replacement) < width {
			replacement = append(replacement, ' ')
		}
		edits = append(edits, Edit{Start: start, End: start + width, Replace: replacement})
	}
	if len(edits) == 0 {
		return source, nil
	}
	return applyEdits(source, edits), nil
}

/// Agent:::isCallArgumentParen classify whether an opening paren starts call args
func isCallArgumentParen(tokens []tokenInfo, openIndex int) bool {
	if openIndex == 0 {
		return false
	}
	previous := tokens[openIndex-1]
	switch previous.tok {
	case token.IDENT:
		if openIndex >= 2 && tokens[openIndex-2].tok == token.FUNC {
			return false
		}
		if openIndex >= 2 && tokens[openIndex-2].tok == token.RPAREN && isFunctionReceiverParen(tokens, openIndex-2) {
			return false
		}
		return true
	case token.RPAREN, token.RBRACK, token.RBRACE:
		return true
	default:
		return false
	}
}

/// Agent:::isFunctionReceiverParen detect the receiver parens of a method declaration
func isFunctionReceiverParen(tokens []tokenInfo, closeIndex int) bool {
	depth := 0
	for index := closeIndex; index >= 0; index-- {
		switch tokens[index].tok {
		case token.RPAREN:
			depth++
		case token.LPAREN:
			depth--
			if depth == 0 {
				return index > 0 && tokens[index-1].tok == token.FUNC
			}
		}
	}
	return false
}

/// Agent:::isOutArgumentPosition verify out starts a call argument
func isOutArgumentPosition(tokens []tokenInfo, index int, stack []delimiterFrame) bool {
	if index == 0 || len(stack) == 0 {
		return false
	}
	frame := stack[len(stack)-1]
	if frame.open != token.LPAREN || !frame.call {
		return false
	}
	previous := tokens[index-1]
	return previous.tok == token.LPAREN || previous.tok == token.COMMA
}

/// Agent:::outStartsDeclaration distinguish ordinary out identifiers from keyword misuse
func outStartsDeclaration(tokens []tokenInfo, index int, stack []delimiterFrame) bool {
	if index == 0 {
		return false
	}
	previous := tokens[index-1]
	switch previous.tok {
	case token.VAR, token.CONST, token.TYPE:
		return true
	case token.LPAREN, token.LBRACE:
		if len(stack) > 0 {
			frame := stack[len(stack)-1]
			if frame.open == token.LPAREN && !frame.call {
				return true
			}
			if frame.open == token.LBRACE {
				return true
			}
		}
		return false
	case token.IDENT:
		switch previous.lit {
		case "let", "returns", "throws", "throwable", "struct", "interface":
			return true
		}
	}
	return false
}
