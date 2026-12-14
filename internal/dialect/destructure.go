package dialect

import (
	"fmt"
	"go/token"
	"strings"
)

// patternElement is one name in a destructuring pattern.
type patternElement struct {
	name         string
	typ          string
	defaultValue string
	rest         bool
}

/// Agent:::rewriteDestructuring rewrite [a, b] = ... declarations
func rewriteDestructuring(filename string, source []byte) ([]byte, error) {
	tokens, positions, err := scanTokens(filename, source)
	if err != nil {
		return nil, err
	}
	edits := make([]Edit, 0)
	for index := 0; index < len(tokens); index++ {
		isLet := tokens[index].tok == token.IDENT && tokens[index].lit == "let"
		isVar := tokens[index].tok == token.VAR
		isConst := tokens[index].tok == token.CONST
		if !isLet && !isVar && !isConst {
			continue
		}
		if index+1 >= len(tokens) || tokens[index+1].tok != token.LBRACK {
			continue
		}
		edit, end, err := rewriteDestructuringOne(filename, source, tokens, positions, index)
		if err != nil {
			return nil, err
		}
		if edit != nil {
			edits = append(edits, *edit)
		}
		if end > index {
			index = end
		}
	}
	return applyEdits(source, edits), nil
}

/// Agent:::rewriteDestructuringOne rewrite one [a, b] declaration
func rewriteDestructuringOne(filename string, source []byte, tokens []tokenInfo, positions tokenPositions, keyword int) (*Edit, int, error) {
	open := keyword + 1
	closeIndex := matchDelimiter(tokens, open, token.LBRACK, token.RBRACK)
	if closeIndex < 0 {
		return nil, keyword, positions.errorAt(tokens[keyword].pos, "unterminated destructuring pattern")
	}
	elements, err := parsePatternElements(source, tokens, positions, open, closeIndex)
	if err != nil {
		return nil, keyword, err
	}
	groupType := ""
	after := closeIndex + 1
	if after < len(tokens) && tokens[after].tok == token.COLON {
		parsed, err := parseTypeAt(source, tokens, positions, after+1)
		if err != nil {
			return nil, keyword, err
		}
		groupType = parsed.goText
		after = parsed.end
		for index := range elements {
			if elements[index].rest {
				return nil, keyword, positions.errorAt(tokens[after].pos, "rest patterns cannot use a group type")
			}
			if elements[index].typ != "" {
				return nil, keyword, positions.errorAt(tokens[after].pos, "destructuring pattern cannot mix a group type and per-element types")
			}
			elements[index].typ = groupType
		}
	}
	if after >= len(tokens) || tokens[after].tok != token.ASSIGN {
		return nil, keyword, positions.errorAt(tokens[keyword].pos, "destructuring declaration requires '='")
	}
	end := statementEnd(tokens, after+1)
	if end < 0 {
		end = len(tokens) - 1
	}
	if positions.fset.Position(tokens[keyword].pos).Line != positions.fset.Position(tokens[end].pos).Line {
		return nil, keyword, positions.errorAt(tokens[keyword].pos, "destructuring declaration must be on one line")
	}
	kind := tokens[keyword].lit
	if kind == "" {
		kind = tokens[keyword].tok.String()
	}
	rightStart := after + 1
	rightEnd := end
	text, err := renderDestructuring(kind, source, tokens, positions, elements, rightStart, rightEnd)
	if err != nil {
		return nil, keyword, positions.errorAt(tokens[keyword].pos, err.Error())
	}
	start := positions.offset(tokens[keyword].pos)
	stop := positions.offset(tokens[end].pos)
	if end < len(tokens) {
		stop = positions.offset(tokens[end].pos)
	}
	edit := Edit{Start: start, End: stop, Replace: []byte(text)}
	return &edit, end, nil
}

/// Agent:::parsePatternElements parse names, defaults and rest markers
func parsePatternElements(source []byte, tokens []tokenInfo, positions tokenPositions, open, closeIndex int) ([]patternElement, error) {
	elements := make([]patternElement, 0, 2)
	index := open + 1
	for index < closeIndex {
		rest := false
		if tokens[index].tok == token.ELLIPSIS {
			rest = true
			index++
			if index >= closeIndex {
				return nil, positions.errorAt(tokens[index-1].pos, "rest pattern requires a name")
			}
		}
		if tokens[index].tok != token.IDENT {
			return nil, positions.errorAt(tokens[index].pos, "destructuring pattern expects a variable name")
		}
		name := tokens[index].lit
		if name == "_" {
			return nil, positions.errorAt(tokens[index].pos, "destructuring variable must not be blank")
		}
		index++
		typ := ""
		if index < closeIndex && tokens[index].tok == token.COLON {
			parsed, err := parseTypeAt(source, tokens, positions, index+1)
			if err != nil {
				return nil, err
			}
			typ = parsed.goText
			index = parsed.end
		}
		defaultValue := ""
		if index < closeIndex && tokens[index].tok == token.ASSIGN {
			if rest {
				return nil, positions.errorAt(tokens[index].pos, "rest pattern cannot have a default value")
			}
			valueStart := index + 1
			valueEnd := valueStart
			depth := 0
			for valueEnd < closeIndex {
				switch tokens[valueEnd].tok {
				case token.LPAREN, token.LBRACK, token.LBRACE:
					depth++
				case token.RPAREN, token.RBRACK, token.RBRACE:
					if depth > 0 {
						depth--
					}
				case token.COMMA:
					if depth == 0 {
						goto defaultDone
					}
				}
				valueEnd++
			}
		defaultDone:
			if valueStart >= valueEnd {
				return nil, positions.errorAt(tokens[index].pos, "default value is empty")
			}
			defaultValue = strings.TrimSpace(string(source[positions.offset(tokens[valueStart].pos) : positions.offset(tokens[valueEnd-1].pos)+tokenWidth(tokens[valueEnd-1])]))
			index = valueEnd
		}
		elements = append(elements, patternElement{name: name, typ: typ, defaultValue: defaultValue, rest: rest})
		if rest && index != closeIndex {
			return nil, positions.errorAt(tokens[index].pos, "rest pattern must be last")
		}
		if index == closeIndex {
			break
		}
		if tokens[index].tok != token.COMMA {
			return nil, positions.errorAt(tokens[index].pos, "destructuring pattern expects ',' or ']'")
		}
		index++
		if index == closeIndex {
			return nil, positions.errorAt(tokens[index-1].pos, "trailing comma in destructuring pattern")
		}
	}
	if len(elements) == 0 {
		return nil, positions.errorAt(tokens[open].pos, "destructuring pattern is empty")
	}
	return elements, nil
}

/// Agent:::statementEnd find the next top-level semicolon
func statementEnd(tokens []tokenInfo, start int) int {
	depth := 0
	for index := start; index < len(tokens); index++ {
		switch tokens[index].tok {
		case token.LPAREN, token.LBRACK, token.LBRACE:
			depth++
		case token.RPAREN, token.RBRACK, token.RBRACE:
			if depth > 0 {
				depth--
			}
		case token.SEMICOLON:
			if depth == 0 {
				return index
			}
		case token.EOF:
			return index
		}
	}
	return -1
}

/// Agent:::renderDestructuring generate Go declarations for a pattern
func renderDestructuring(kind string, source []byte, tokens []tokenInfo, positions tokenPositions, elements []patternElement, rightStart, rightEnd int) (string, error) {
	values, single, err := destructuringValues(source, tokens, positions, rightStart, rightEnd)
	if err != nil {
		return "", err
	}
	hasRest := false
	for _, element := range elements {
		if element.rest {
			hasRest = true
			break
		}
	}
	if values != nil && len(values) > len(elements) && !hasRest {
		return "", fmt.Errorf("destructuring pattern has %d names but %d values", len(elements), len(values))
	}
	allTyped := true
	anyTyped := false
	special := values != nil && len(values) < len(elements)
	for _, element := range elements {
		if element.typ == "" {
			allTyped = false
		} else {
			anyTyped = true
		}
		if element.rest || element.defaultValue != "" {
			special = true
		}
	}
	if special {
		if values == nil {
			return "", fmt.Errorf("rest/default destructuring requires a tuple value list")
		}
		return renderSpecialPattern(kind, elements, values)
	}
	switch kind {
	case "let":
		return renderLetPattern(elements, values, single, allTyped), nil
	case "var":
		if values == nil && len(elements) == 1 && allTyped {
			return "var " + elements[0].name + " " + elements[0].typ + " = " + single, nil
		}
		if values == nil && len(elements) == 1 && !anyTyped {
			return "var " + elements[0].name + " = " + single, nil
		}
		return renderVarPattern(elements, values, single, allTyped), nil
	case "const":
		if values == nil {
			return "", fmt.Errorf("const destructuring requires a value list")
		}
		return renderConstPattern(elements, values), nil
	default:
		return "", fmt.Errorf("unsupported destructuring keyword %q", kind)
	}
}

/// Agent:::destructuringValues parse a tuple or one multi-value expression
func destructuringValues(source []byte, tokens []tokenInfo, positions tokenPositions, start, end int) ([]string, string, error) {
	if start >= end {
		return nil, "", fmt.Errorf("destructuring requires a value")
	}
	if tokens[start].tok != token.LBRACK {
		single := strings.TrimSpace(string(source[positions.offset(tokens[start].pos) : positions.offset(tokens[end-1].pos)+tokenWidth(tokens[end-1])]))
		return nil, single, nil
	}
	closeIndex := matchDelimiter(tokens, start, token.LBRACK, token.RBRACK)
	if closeIndex < 0 {
		return nil, "", fmt.Errorf("unterminated destructuring value list")
	}
	if closeIndex+1 != end {
		return nil, "", fmt.Errorf("unexpected tokens after destructuring value list")
	}
	values := make([]string, 0, 2)
	elementStart := start + 1
	depth := 0
	for index := start + 1; index <= closeIndex; index++ {
		if index == closeIndex {
			if elementStart < index {
				values = append(values, strings.TrimSpace(string(source[positions.offset(tokens[elementStart].pos):positions.offset(tokens[index-1].pos)+tokenWidth(tokens[index-1])])))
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
				values = append(values, strings.TrimSpace(string(source[positions.offset(tokens[elementStart].pos):positions.offset(tokens[index-1].pos)+tokenWidth(tokens[index-1])])))
				elementStart = index + 1
			}
		}
	}
	if len(values) == 0 {
		return nil, "", fmt.Errorf("destructuring value list is empty")
	}
	return values, "", nil
}

/// Agent:::renderSpecialPattern render defaults and rest patterns
func renderSpecialPattern(kind string, elements []patternElement, values []string) (string, error) {
	parts := make([]string, 0, len(elements))
	for index, element := range elements {
		if element.rest {
			if kind == "const" {
				return "", fmt.Errorf("const rest destructuring is not supported")
			}
			restValues := []string{}
			if index < len(values) {
				restValues = values[index:]
			}
			restType := element.typ
			if restType == "" {
				restType = "[]any"
			}
			literal := restType + "{" + strings.Join(restValues, ", ") + "}"
			if element.typ != "" {
				parts = append(parts, "var "+element.name+" "+restType+" = "+literal)
			} else if kind == "let" {
				parts = append(parts, element.name+" := "+literal)
			} else {
				parts = append(parts, "var "+element.name+" = "+literal)
			}
			continue
		}
		value := "nil"
		if index < len(values) {
			value = values[index]
		} else if element.defaultValue != "" {
			value = element.defaultValue
		}
		if kind == "const" && value == "nil" {
			return "", fmt.Errorf("const destructuring cannot default to nil")
		}
		if element.typ != "" {
			parts = append(parts, kind+" "+element.name+" "+element.typ+" = "+value)
		} else if value == "nil" {
			if kind == "const" {
				return "", fmt.Errorf("const destructuring cannot default to nil")
			}
			parts = append(parts, "var "+element.name+" any = nil")
		} else if kind == "let" {
			parts = append(parts, element.name+" := "+value)
		} else {
			parts = append(parts, kind+" "+element.name+" = "+value)
		}
	}
	return strings.Join(parts, "; "), nil
}

/// Agent:::renderLetPattern generate let destructuring
func renderLetPattern(elements []patternElement, values []string, single string, allTyped bool) string {
	var out strings.Builder
	for _, element := range elements {
		if element.typ != "" {
			out.WriteString("var ")
			out.WriteString(element.name)
			out.WriteByte(' ')
			out.WriteString(element.typ)
			out.WriteString("; ")
		}
	}
	names := make([]string, 0, len(elements))
	for _, element := range elements {
		names = append(names, element.name)
	}
	out.WriteString(strings.Join(names, ", "))
	if allTyped {
		out.WriteString(" = ")
	} else {
		out.WriteString(" := ")
	}
	if values != nil {
		out.WriteString(strings.Join(values, ", "))
	} else {
		out.WriteString(single)
	}
	return out.String()
}

/// Agent:::renderVarPattern generate var destructuring
func renderVarPattern(elements []patternElement, values []string, single string, allTyped bool) string {
	if values != nil {
		var out strings.Builder
		for index, element := range elements {
			if index > 0 {
				out.WriteString("; ")
			}
			out.WriteString("var ")
			out.WriteString(element.name)
			if element.typ != "" {
				out.WriteByte(' ')
				out.WriteString(element.typ)
			}
			out.WriteString(" = ")
			out.WriteString(values[index])
		}
		return out.String()
	}
	var out strings.Builder
	if allTyped {
		for _, element := range elements {
			out.WriteString("var ")
			out.WriteString(element.name)
			out.WriteByte(' ')
			out.WriteString(element.typ)
			out.WriteString("; ")
		}
	} else if len(elements) > 0 {
		for _, element := range elements {
			if element.typ != "" {
				out.WriteString("var ")
				out.WriteString(element.name)
				out.WriteByte(' ')
				out.WriteString(element.typ)
				out.WriteString("; ")
			}
		}
	}
	names := make([]string, 0, len(elements))
	for _, element := range elements {
		names = append(names, element.name)
	}
	out.WriteString(strings.Join(names, ", "))
	if allTyped {
		out.WriteString(" = ")
	} else {
		out.WriteString(" := ")
	}
	out.WriteString(single)
	return out.String()
}

/// Agent:::renderConstPattern generate const destructuring
func renderConstPattern(elements []patternElement, values []string) string {
	var out strings.Builder
	for index, element := range elements {
		if index > 0 {
			out.WriteString("; ")
		}
		out.WriteString("const ")
		out.WriteString(element.name)
		if element.typ != "" {
			out.WriteByte(' ')
			out.WriteString(element.typ)
		}
		out.WriteString(" = ")
		out.WriteString(values[index])
	}
	return out.String()
}
