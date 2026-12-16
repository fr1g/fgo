package dialect

import (
	"fmt"
	"go/token"
	"strings"
)

// parsedType is one FGO type expression normalized to Go syntax.
type parsedType struct {
	start  int
	end    int
	goText string
}

// typeParser reads a type expression from a token slice.
type typeParser struct {
	source    []byte
	tokens    []tokenInfo
	positions tokenPositions
	index     int
}

/// Agent:::normalizeTildePrefix remove horizontal space after tilde constraints
func normalizeTildePrefix(filename string, source []byte) ([]byte, error) {
	tokens, positions, err := scanTokens(filename, source)
	if err != nil {
		return nil, err
	}
	edits := make([]Edit, 0)
	for _, tokenInfo := range tokens {
		if tokenInfo.tok != token.TILDE {
			continue
		}
		start := positions.offset(tokenInfo.pos) + tokenWidth(tokenInfo)
		end := start
		for end < len(source) && (source[end] == ' ' || source[end] == '\t') {
			end++
		}
		if end > start && (end >= len(source) || (source[end] != '\n' && source[end] != '\r')) {
			edits = append(edits, Edit{Start: start, End: end, Replace: nil})
		}
	}
	return applyEdits(source, edits), nil
}

/// Agent:::parseTypeAt parse one type expression starting at index
func parseTypeAt(source []byte, tokens []tokenInfo, positions tokenPositions, index int) (parsedType, error) {
	parser := &typeParser{source: source, tokens: tokens, positions: positions, index: index}
	text, err := parser.parseType()
	if err != nil {
		return parsedType{}, err
	}
	return parsedType{start: index, end: parser.index, goText: text}, nil
}

/// Agent:::parseConstraintAt parse a type or union type constraint
func parseConstraintAt(source []byte, tokens []tokenInfo, positions tokenPositions, index int) (parsedType, error) {
	first, err := parseTypeAt(source, tokens, positions, index)
	if err != nil {
		return parsedType{}, err
	}
	parts := []string{first.goText}
	end := first.end
	for end < len(tokens) && tokens[end].tok == token.OR {
		next, err := parseTypeAt(source, tokens, positions, end+1)
		if err != nil {
			return parsedType{}, err
		}
		parts = append(parts, next.goText)
		end = next.end
	}
	return parsedType{start: index, end: end, goText: strings.Join(parts, " | ")}, nil
}

/// Agent:::parseType parse a type and its postfix array/slice suffixes
func (p *typeParser) parseType() (string, error) {
	text, err := p.parsePrimary()
	if err != nil {
		return "", err
	}
	for p.index < len(p.tokens) {
		if p.tokens[p.index].tok == token.QUO && p.index+2 < len(p.tokens) && p.tokens[p.index+1].tok == token.LBRACK && p.tokens[p.index+2].tok == token.RBRACK {
			text = "[]" + text
			p.index += 3
			continue
		}
		if p.tokens[p.index].tok != token.LBRACK {
			break
		}
		if p.index+1 < len(p.tokens) && p.tokens[p.index+1].tok == token.RBRACK {
			text = "[]" + text
			p.index += 2
			continue
		}
		closeIndex := matchDelimiter(p.tokens, p.index, token.LBRACK, token.RBRACK)
		if closeIndex < 0 {
			return "", p.positions.errorAt(p.tokens[p.index].pos, "unterminated array type")
		}
		openOffset := p.positions.offset(p.tokens[p.index].pos)
		closeOffset := p.positions.offset(p.tokens[closeIndex].pos)
		length := strings.TrimSpace(string(p.source[openOffset+1 : closeOffset]))
		if length == "" {
			text = "[]" + text
		} else {
			text = "[" + length + "]" + text
		}
		p.index = closeIndex + 1
	}
	return text, nil
}

/// Agent:::parsePrimary parse a non-postfix type atom
func (p *typeParser) parsePrimary() (string, error) {
	if p.index >= len(p.tokens) {
		return "", fmt.Errorf("expected type")
	}
	current := p.tokens[p.index]
	switch current.tok {
	case token.TILDE:
		p.index++
		inner, err := p.parseType()
		if err != nil {
			return "", err
		}
		return "~" + inner, nil
	case token.MUL:
		p.index++
		inner, err := p.parseType()
		if err != nil {
			return "", err
		}
		return "*" + inner, nil
	case token.MAP:
		p.index++
		if p.index >= len(p.tokens) || p.tokens[p.index].tok != token.LBRACK {
			return "", p.positions.errorAt(current.pos, "map type requires [key]value")
		}
		closeIndex := matchDelimiter(p.tokens, p.index, token.LBRACK, token.RBRACK)
		if closeIndex < 0 {
			return "", p.positions.errorAt(current.pos, "unterminated map key type")
		}
		p.index++
		key, err := p.parseType()
		if err != nil {
			return "", err
		}
		if p.index != closeIndex {
			return "", p.positions.errorAt(p.tokens[p.index].pos, "invalid map key type")
		}
		p.index = closeIndex + 1
		value, err := p.parseType()
		if err != nil {
			return "", err
		}
		return "map[" + key + "]" + value, nil
	case token.CHAN:
		p.index++
		direction := ""
		if p.index < len(p.tokens) && p.tokens[p.index].tok == token.ARROW {
			direction = "<-"
			p.index++
		}
		inner, err := p.parseType()
		if err != nil {
			return "", err
		}
		return "chan" + direction + " " + inner, nil
	case token.ARROW:
		p.index++
		if p.index >= len(p.tokens) || p.tokens[p.index].tok != token.CHAN {
			return "", p.positions.errorAt(current.pos, "expected chan after <-")
		}
		p.index++
		inner, err := p.parseType()
		if err != nil {
			return "", err
		}
		return "<-chan " + inner, nil
	case token.LPAREN:
		p.index++
		inner, err := p.parseType()
		if err != nil {
			return "", err
		}
		if p.index >= len(p.tokens) || p.tokens[p.index].tok != token.RPAREN {
			return "", p.positions.errorAt(current.pos, "unterminated parenthesized type")
		}
		p.index++
		return "(" + inner + ")", nil
	case token.ELLIPSIS:
		p.index++
		inner, err := p.parseType()
		if err != nil {
			return "", err
		}
		return "..." + inner, nil
	case token.IDENT:
		name := current.lit
		p.index++
		if name == "callback" && p.index < len(p.tokens) && p.tokens[p.index].tok == token.LPAREN {
			params, err := p.parseCallbackArguments()
			if err != nil {
				return "", err
			}
			return "func(" + params + ")", nil
		}
		for p.index+1 < len(p.tokens) && p.tokens[p.index].tok == token.PERIOD && p.tokens[p.index+1].tok == token.IDENT {
			name += "." + p.tokens[p.index+1].lit
			p.index += 2
		}
		if p.index < len(p.tokens) && p.tokens[p.index].tok == token.LSS {
			args, end, err := p.parseAngleArguments(p.index)
			if err != nil {
				return "", err
			}
			name += "[" + args + "]"
			p.index = end
		}
		return name, nil
	default:
		return "", p.positions.errorAt(current.pos, "unsupported type syntax")
	}
}

/// Agent:::parseCallbackArguments parse callback(type, ...) argument types
func (p *typeParser) parseCallbackArguments() (string, error) {
	open := p.index
	if open >= len(p.tokens) || p.tokens[open].tok != token.LPAREN {
		return "", p.positions.errorAt(p.tokens[open].pos, "callback type requires (")
	}
	closeIndex := matchDelimiter(p.tokens, open, token.LPAREN, token.RPAREN)
	if closeIndex < 0 {
		return "", p.positions.errorAt(p.tokens[open].pos, "unterminated callback type")
	}
	arguments := make([]string, 0, 2)
	p.index = open + 1
	for p.index < closeIndex {
		argument, err := p.parseType()
		if err != nil {
			return "", err
		}
		arguments = append(arguments, argument)
		if p.index == closeIndex {
			break
		}
		if p.tokens[p.index].tok != token.COMMA {
			return "", p.positions.errorAt(p.tokens[p.index].pos, "callback arguments must be separated by commas")
		}
		p.index++
	}
	if p.index != closeIndex {
		return "", p.positions.errorAt(p.tokens[closeIndex].pos, "unterminated callback type")
	}
	p.index = closeIndex + 1
	return strings.Join(arguments, ", "), nil
}

/// Agent:::parseAngleArguments parse nested generic arguments in angle brackets
func (p *typeParser) parseAngleArguments(open int) (string, int, error) {
	index := open + 1
	parts := make([]string, 0, 2)
	for index < len(p.tokens) {
		if p.tokens[index].tok == token.GTR {
			if len(parts) == 0 {
				return "", index, p.positions.errorAt(p.tokens[open].pos, "empty generic argument list")
			}
			return strings.Join(parts, ", "), index + 1, nil
		}
		if p.tokens[index].tok == token.SHR {
			return "", index, p.positions.errorAt(p.tokens[index].pos, "nested generic arguments need parentheses, e.g. Foo<(Bar<int>)>")
		}
		if p.tokens[index].tok == token.LPAREN {
			p.index = index + 1
			inner, err := p.parseType()
			if err != nil {
				return "", index, err
			}
			if p.index >= len(p.tokens) || p.tokens[p.index].tok != token.RPAREN {
				return "", index, p.positions.errorAt(p.tokens[open].pos, "unterminated parenthesized generic argument")
			}
			parts = append(parts, inner)
			index = p.index + 1
		} else {
			part, err := parseTypeAt(p.source, p.tokens, p.positions, index)
			if err != nil {
				return "", index, err
			}
			parts = append(parts, part.goText)
			index = part.end
		}
		if index < len(p.tokens) && p.tokens[index].tok == token.COMMA {
			index++
			continue
		}
	}
	return "", index, p.positions.errorAt(p.tokens[open].pos, "unterminated generic argument list")
}
