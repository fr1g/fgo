package dialect

import (
	"bytes"
	"fmt"
	"go/token"
	"strings"
)

// structField is one normalized struct field.
type structField struct {
	name string
	typ  string
	tag  string
}

/// Agent:::rewriteStructFields normalize struct field type order
func rewriteStructFields(filename string, source []byte) ([]byte, error) {
	tokens, positions, err := scanTokens(filename, source)
	if err != nil {
		return nil, err
	}
	names := collectTypeNames(tokens)
	edits := make([]Edit, 0)
	for index := 0; index < len(tokens); index++ {
		if tokens[index].tok != token.STRUCT {
			continue
		}
		if index+1 >= len(tokens) || tokens[index+1].tok != token.LBRACE {
			continue
		}
		closeIndex := matchDelimiter(tokens, index+1, token.LBRACE, token.RBRACE)
		if closeIndex < 0 {
			return nil, positions.errorAt(tokens[index].pos, "unterminated struct type")
		}
		text, err := normalizeStructBody(filename, source, tokens, positions, names, index+1, closeIndex)
		if err != nil {
			return nil, err
		}
		start := positions.offset(tokens[index+1].pos) + 1
		stop := positions.offset(tokens[closeIndex].pos)
		if text != "" || start != stop {
			edits = append(edits, Edit{Start: start, End: stop, Replace: []byte(text)})
		}
	}
	return applyEdits(source, edits), nil
}

/// Agent:::normalizeStructBody parse and render struct fields
func normalizeStructBody(filename string, source []byte, tokens []tokenInfo, positions tokenPositions, names typeNames, open, close int) (string, error) {
	fields := make([]structField, 0, 4)
	index := open + 1
	for index < close {
		for index < close && tokens[index].tok == token.SEMICOLON {
			index++
		}
		if index >= close {
			break
		}
		field, next, err := parseStructField(source, tokens, positions, names, index, close)
		if err != nil {
			return "", err
		}
		fields = append(fields, field)
		index = next
	}
	newlines := bytes.Count(source[positions.offset(tokens[open].pos):positions.offset(tokens[close].pos)], []byte{'\n'})
	separator := "; "
	if newlines > 0 {
		separator = "\n"
	}
	parts := make([]string, 0, len(fields))
	for _, field := range fields {
		text := ""
		if field.name != "" {
			text = field.name + " "
		}
		text += field.typ
		if field.tag != "" {
			text += " " + field.tag
		}
		parts = append(parts, text)
	}
	rendered := strings.Join(parts, separator)
	if newlines > 0 {
		count := strings.Count(rendered, "\n")
		if count < newlines {
			rendered += strings.Repeat("\n", newlines-count)
		}
	}
	return rendered, nil
}

/// Agent:::parseStructField parse one struct field
func parseStructField(source []byte, tokens []tokenInfo, positions tokenPositions, names typeNames, start, close int) (structField, int, error) {
	end := start
	depth := 0
	for end < close {
		if end > start && depth == 0 && tokens[end].tok == token.SEMICOLON {
			break
		}
		switch tokens[end].tok {
		case token.LPAREN, token.LBRACK, token.LBRACE:
			depth++
		case token.RPAREN, token.RBRACK, token.RBRACE:
			if depth > 0 {
				depth--
			}
		}
		end++
	}
	fieldEnd := end
	if start >= fieldEnd {
		return structField{}, start, fmt.Errorf("empty struct field")
	}
	if tokens[start].tok == token.IDENT && start+1 < fieldEnd && tokens[start+1].tok == token.COLON {
		name := tokens[start].lit
		parsed, err := parseTypeAt(source, tokens, positions, start+2)
		if err != nil {
			return structField{}, start, err
		}
		tag := ""
		if parsed.end < fieldEnd && tokens[parsed.end].tok == token.STRING {
			tag = tokens[parsed.end].lit
			parsed.end++
		}
		if parsed.end != fieldEnd {
			return structField{}, start, positions.errorAt(tokens[parsed.end].pos, "unexpected tokens in struct field")
		}
		return structField{name: name, typ: parsed.goText, tag: tag}, end, nil
	}
	if !isKnownTypeStart(tokens, start, names) {
		if start+1 < fieldEnd && isKnownTypeStart(tokens, start+1, names) {
			return structField{}, start, positions.errorAt(tokens[start].pos, "struct field type must come before its name; use name: Type")
		}
		return structField{}, start, positions.errorAt(tokens[start].pos, "struct field needs a type")
	}
	parsed, err := parseTypeAt(source, tokens, positions, start)
	if err != nil {
		return structField{}, start, err
	}
	if parsed.end == fieldEnd {
		return structField{typ: parsed.goText}, end, nil
	}
	if parsed.end < fieldEnd && tokens[parsed.end].tok == token.STRING {
		return structField{typ: parsed.goText, tag: tokens[parsed.end].lit}, end, nil
	}
	if tokens[parsed.end].tok != token.IDENT {
		return structField{}, start, positions.errorAt(tokens[parsed.end].pos, "unexpected tokens in struct field")
	}
	if parsed.end >= fieldEnd || tokens[parsed.end].tok != token.IDENT {
		return structField{}, start, positions.errorAt(tokens[parsed.end].pos, "unexpected tokens in struct field")
	}
	name := tokens[parsed.end].lit
	parsed.end++
	if parsed.end < fieldEnd && tokens[parsed.end].tok == token.COMMA {
		return structField{}, start, positions.errorAt(tokens[parsed.end].pos, "struct fields must repeat the type for each name")
	}
	tag := ""
	if parsed.end < fieldEnd && tokens[parsed.end].tok == token.STRING {
		tag = tokens[parsed.end].lit
		parsed.end++
	}
	if parsed.end != fieldEnd {
		return structField{}, start, positions.errorAt(tokens[parsed.end].pos, "unexpected tokens in struct field")
	}
	return structField{name: name, typ: parsed.goText, tag: tag}, end, nil
}
