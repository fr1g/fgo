package dialect

import (
	"bytes"
	"fmt"
	"go/token"
	"strings"
)

// signatureField is one normalized parameter or result.
type signatureField struct {
	name string
	typ  string
}

/// Agent:::rewriteSignatures normalize function parameter and result fields
func rewriteSignatures(filename string, source []byte) ([]byte, error) {
	tokens, positions, err := scanTokens(filename, source)
	if err != nil {
		return nil, err
	}
	names := collectTypeNames(tokens)
	edits := make([]Edit, 0)
	for index := 0; index < len(tokens); index++ {
		if tokens[index].tok != token.FUNC {
			continue
		}
		paramsOpen, paramsClose, ok := functionParamList(tokens, index)
		if !ok {
			continue
		}
		if tokens[index+1].tok == token.LPAREN && paramsOpen != index+1 {
			receiverClose := matchDelimiter(tokens, index+1, token.LPAREN, token.RPAREN)
			if receiverClose > 0 {
				text, err := normalizeFieldList(filename, source, tokens, positions, names, index+1, receiverClose, "receiver")
				if err != nil {
					return nil, err
				}
				if text != "" {
					start := positions.offset(tokens[index+1].pos)
					stop := positions.offset(tokens[receiverClose].pos) + tokenWidth(tokens[receiverClose])
					edits = append(edits, Edit{Start: start, End: stop, Replace: []byte("(" + text + ")")})
				}
			}
		}
		text, err := normalizeFieldList(filename, source, tokens, positions, names, paramsOpen, paramsClose, "parameter")
		if err != nil {
			return nil, err
		}
		if text != "" {
			start := positions.offset(tokens[paramsOpen].pos)
			stop := positions.offset(tokens[paramsClose].pos) + tokenWidth(tokens[paramsClose])
			edits = append(edits, Edit{Start: start, End: stop, Replace: []byte("(" + text + ")")})
		}
		resultStart := paramsClose + 1
		if resultStart >= len(tokens) {
			continue
		}
		if tokens[resultStart].tok == token.IDENT {
			switch tokens[resultStart].lit {
			case "returns", "throwable", "throws", "void":
				continue
			}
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
			if text != "" {
				start := positions.offset(tokens[resultStart].pos)
				stop := positions.offset(tokens[resultClose].pos) + tokenWidth(tokens[resultClose])
				edits = append(edits, Edit{Start: start, End: stop, Replace: []byte("(" + text + ")")})
			}
			continue
		}
		if tokens[resultStart].tok == token.LBRACE || tokens[resultStart].tok == token.SEMICOLON || tokens[resultStart].tok == token.EOF {
			continue
		}
		if !isKnownTypeStart(tokens, resultStart, names) {
			continue
		}
		parsed, err := parseTypeAt(source, tokens, positions, resultStart)
		if err != nil {
			return nil, err
		}
		start := positions.offset(tokens[resultStart].pos)
		stop := positions.offset(tokens[parsed.end-1].pos) + tokenWidth(tokens[parsed.end-1])
		edits = append(edits, Edit{Start: start, End: stop, Replace: []byte(parsed.goText)})
	}
	return applyEdits(source, edits), nil
}

/// Agent:::normalizeFieldList normalize one parameter/result field list
func normalizeFieldList(filename string, source []byte, tokens []tokenInfo, positions tokenPositions, names typeNames, open, close int, context string) (string, error) {
	originalNewlines := bytes.Count(source[positions.offset(tokens[open].pos):positions.offset(tokens[close].pos)], []byte{'\n'})
	fields := make([]signatureField, 0, 2)
	start := open + 1
	depth := 0
	for index := open + 1; index <= close; index++ {
		if index == close {
			if start < index {
				field, err := parseSignatureField(source, tokens, positions, names, start, index, context)
				if err != nil {
					return "", err
				}
				fields = append(fields, field)
			}
			break
		}
		switch tokens[index].tok {
		case token.LPAREN, token.LBRACK, token.LBRACE:
			depth++
		case token.RPAREN, token.RBRACK, token.RBRACE:
			if depth > 0 {
				depth--
			}
		case token.COMMA:
			if depth == 0 {
				if start == index {
					return "", positions.errorAt(tokens[index].pos, "empty "+context+" in list")
				}
				field, err := parseSignatureField(source, tokens, positions, names, start, index, context)
				if err != nil {
					return "", err
				}
				fields = append(fields, field)
				start = index + 1
			}
		}
	}
	parts := make([]string, 0, len(fields))
	for _, field := range fields {
		if field.name == "" {
			parts = append(parts, field.typ)
		} else {
			parts = append(parts, field.name+" "+field.typ)
		}
	}
	text := strings.Join(parts, ", ")
	if originalNewlines > 0 && len(parts) > 0 {
		text += ","
		text += strings.Repeat("\n", originalNewlines)
	}
	return text, nil
}

/// Agent:::parseSignatureField parse one name: Type or Type name field
func parseSignatureField(source []byte, tokens []tokenInfo, positions tokenPositions, names typeNames, start, end int, context string) (signatureField, error) {
	if start >= end {
		return signatureField{}, fmt.Errorf("empty %s", context)
	}
	if tokens[start].tok == token.IDENT && start+1 < end && tokens[start+1].tok == token.COLON {
		name := tokens[start].lit
		parsed, err := parseTypeAt(source, tokens, positions, start+2)
		if err != nil {
			return signatureField{}, err
		}
		if parsed.end != end {
			return signatureField{}, positions.errorAt(tokens[parsed.end].pos, "unexpected tokens after "+context+" type")
		}
		return signatureField{name: name, typ: parsed.goText}, nil
	}
	if !isKnownTypeStart(tokens, start, names) {
		if start+1 < end && isKnownTypeStart(tokens, start+1, names) {
			return signatureField{}, positions.errorAt(tokens[start].pos, context+" type must come before its name; use name: Type")
		}
		return signatureField{}, positions.errorAt(tokens[start].pos, context+" needs an explicit type")
	}
	parsed, err := parseTypeAt(source, tokens, positions, start)
	if err != nil {
		return signatureField{}, err
	}
	if parsed.end == end {
		return signatureField{typ: parsed.goText}, nil
	}
	if parsed.end+1 != end || tokens[parsed.end].tok != token.IDENT {
		return signatureField{}, positions.errorAt(tokens[parsed.end].pos, "unexpected tokens after "+context+" type")
	}
	name := tokens[parsed.end].lit
	if name == "_" {
		return signatureField{typ: parsed.goText}, nil
	}
	return signatureField{name: name, typ: parsed.goText}, nil
}
