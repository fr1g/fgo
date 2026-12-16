package dialect

import (
	"fmt"
	"go/token"
	"strings"
)

/// Agent:::rewriteGenericParams normalize type parameter lists in angle brackets
func rewriteGenericParams(filename string, source []byte) ([]byte, error) {
	tokens, positions, err := scanTokens(filename, source)
	if err != nil {
		return nil, err
	}
	names := collectTypeNames(tokens)
	edits := make([]Edit, 0)
	for index := 1; index < len(tokens); index++ {
		if tokens[index].tok == token.LBRACK && tokens[index-1].tok == token.IDENT &&
			index >= 2 && (tokens[index-2].tok == token.TYPE || tokens[index-2].tok == token.FUNC) {
			return nil, positions.errorAt(tokens[index].pos, "generic definitions use <...>; array types are postfix")
		}
		if tokens[index].tok != token.LSS || tokens[index-1].tok != token.IDENT {
			continue
		}
		if index < 2 || (tokens[index-2].tok != token.TYPE && tokens[index-2].tok != token.FUNC) {
			continue
		}
		closeIndex, err := matchAngle(tokens, index)
		if err != nil {
			return nil, positions.errorAt(tokens[index].pos, err.Error())
		}
		text, err := normalizeGenericParams(filename, source, tokens, positions, names, index, closeIndex)
		if err != nil {
			return nil, err
		}
		start := positions.offset(tokens[index].pos)
		stop := positions.offset(tokens[closeIndex].pos) + tokenWidth(tokens[closeIndex])
		edits = append(edits, Edit{Start: start, End: stop, Replace: []byte("[" + text + "]")})
		index = closeIndex
	}
	return applyEdits(source, edits), nil
}

/// Agent:::matchAngle find the closing > for a generic definition
func matchAngle(tokens []tokenInfo, open int) (int, error) {
	depth := 0
	for index := open; index < len(tokens); index++ {
		switch tokens[index].tok {
		case token.LSS:
			depth++
		case token.GTR:
			depth--
			if depth == 0 {
				return index, nil
			}
		case token.SHR:
			if depth <= 2 {
				return 0, fmt.Errorf("nested generic definitions need parentheses, e.g. <T: (Box<int>)>")
			}
		}
	}
	return 0, fmt.Errorf("unterminated generic parameter list")
}

/// Agent:::normalizeGenericParams parse and render type parameters
func normalizeGenericParams(filename string, source []byte, tokens []tokenInfo, positions tokenPositions, names typeNames, open, close int) (string, error) {
	fields := make([]string, 0, 2)
	index := open + 1
	for index < close {
		start := index
		depth := 0
		for index < close {
			switch tokens[index].tok {
			case token.LPAREN, token.LBRACK, token.LBRACE, token.LSS:
				depth++
			case token.RPAREN, token.RBRACK, token.RBRACE, token.GTR:
				if depth > 0 {
					depth--
				}
			case token.COMMA:
				if depth == 0 {
					goto fieldDone
				}
			}
			index++
		}
	fieldDone:
		if start >= index {
			return "", positions.errorAt(tokens[open].pos, "empty type parameter")
		}
		field, err := parseGenericParam(source, tokens, positions, names, start, index)
		if err != nil {
			return "", err
		}
		fields = append(fields, field)
		if index < close && tokens[index].tok == token.COMMA {
			index++
		}
	}
	if len(fields) == 0 {
		return "", positions.errorAt(tokens[open].pos, "type parameter list is empty")
	}
	return strings.Join(fields, ", "), nil
}

/// Agent:::parseGenericParam parse one name: Constraint or Constraint name
func parseGenericParam(source []byte, tokens []tokenInfo, positions tokenPositions, names typeNames, start, end int) (string, error) {
	if start >= end {
		return "", fmt.Errorf("empty type parameter")
	}
	if tokens[start].tok == token.IDENT && start+1 < end && tokens[start+1].tok == token.COLON {
		name := tokens[start].lit
		parsed, err := parseConstraintAt(source, tokens, positions, start+2)
		if err != nil {
			return "", err
		}
		if parsed.end != end {
			return "", positions.errorAt(tokens[parsed.end].pos, "unexpected tokens after type parameter constraint")
		}
		constraint := parsed.goText
		if strings.HasPrefix(constraint, "(") && strings.HasSuffix(constraint, ")") {
			constraint = strings.TrimSpace(constraint[1 : len(constraint)-1])
		}
		return name + " " + constraint, nil
	}
	if !isKnownTypeStart(tokens, start, names) && tokens[start].tok != token.TILDE {
		if start+1 < end && (isKnownTypeStart(tokens, start+1, names) || tokens[start+1].tok == token.TILDE) {
			return "", positions.errorAt(tokens[start].pos, "type parameter constraint must come before its name; use name: Constraint")
		}
		return "", positions.errorAt(tokens[start].pos, "type parameter needs a constraint")
	}
	parsed, err := parseConstraintAt(source, tokens, positions, start)
	if err != nil {
		return "", err
	}
	if parsed.end+1 != end || tokens[parsed.end].tok != token.IDENT {
		return "", positions.errorAt(tokens[parsed.end].pos, "type parameter constraint must be followed by its name")
	}
	return tokens[parsed.end].lit + " " + parsed.goText, nil
}
