package dialect

import (
	"fmt"
	"go/token"
	"strings"
)

// typeNames collects locally declared and predeclared type names.
type typeNames map[string]bool

/// Agent:::collectTypeNames scan type declarations and predeclared types
func collectTypeNames(tokens []tokenInfo) typeNames {
	names := typeNames{
		"any": true, "bool": true, "byte": true, "comparable": true,
		"complex64": true, "complex128": true, "error": true,
		"float32": true, "float64": true,
		"int": true, "int8": true, "int16": true, "int32": true, "int64": true,
		"rune": true, "string": true,
		"uint": true, "uint8": true, "uint16": true, "uint32": true, "uint64": true, "uintptr": true,
	}
	for index := 0; index+1 < len(tokens); index++ {
		if tokens[index].tok == token.TYPE && tokens[index+1].tok == token.IDENT {
			names[tokens[index+1].lit] = true
		}
	}
	return names
}

/// Agent:::rewriteTypedDeclarations rewrite var/const type annotations
func rewriteTypedDeclarations(filename string, source []byte) ([]byte, error) {
	tokens, positions, err := scanTokens(filename, source)
	if err != nil {
		return nil, err
	}
	names := collectTypeNames(tokens)
	edits := make([]Edit, 0)
	for index := 0; index < len(tokens); index++ {
		if tokens[index].tok != token.VAR && tokens[index].tok != token.CONST {
			continue
		}
		if index+1 < len(tokens) && tokens[index+1].tok == token.LBRACK {
			continue
		}
		if index+1 < len(tokens) && tokens[index+1].tok == token.LPAREN {
			closeIndex := matchDelimiter(tokens, index+1, token.LPAREN, token.RPAREN)
			if closeIndex < 0 {
				return nil, positions.errorAt(tokens[index].pos, "unterminated var/const group")
			}
			if closeIndex+1 < len(tokens) && tokens[closeIndex+1].tok == token.COLON {
				edit, end, err := rewriteNameGroup(filename, source, tokens, positions, names, index, closeIndex)
				if err != nil {
					return nil, err
				}
				if edit != nil {
					edits = append(edits, *edit)
				}
				if end > index {
					index = end
				}
				continue
			}
			edit, end, err := rewriteVarConstGroup(filename, source, tokens, positions, names, index, closeIndex)
			if err != nil {
				return nil, err
			}
			if edit != nil {
				edits = append(edits, *edit)
			}
			if end > index {
				index = end
			}
			continue
		}
		edit, end, err := rewriteVarConstOne(filename, source, tokens, positions, names, index)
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

/// Agent:::rewriteVarConstOne rewrite one var/const statement
func rewriteVarConstOne(filename string, source []byte, tokens []tokenInfo, positions tokenPositions, names typeNames, keyword int) (*Edit, int, error) {
	end := statementEnd(tokens, keyword+1)
	if end < 0 {
		end = len(tokens) - 1
	}
	assignment := topLevelToken(tokens, keyword+1, end, token.ASSIGN)
	lhsEnd := end
	if assignment >= 0 {
		lhsEnd = assignment
	}
	colon := topLevelToken(tokens, keyword+1, lhsEnd, token.COLON)
	kind := tokens[keyword].tok.String()
	if colon >= 0 {
		text, err := renderColonDeclaration(kind, source, tokens, positions, keyword+1, lhsEnd, assignment, end)
		if err != nil {
			return nil, keyword, positions.errorAt(tokens[keyword].pos, err.Error())
		}
		start := positions.offset(tokens[keyword].pos)
		stop := positions.offset(tokens[end].pos)
		return &Edit{Start: start, End: stop, Replace: []byte(padNewlines(text, source[start:stop]))}, end, nil
	}
	if isKnownTypeStart(tokens, keyword+1, names) {
		text, err := renderTypeFirstDeclaration(kind, source, tokens, positions, names, keyword+1, lhsEnd, assignment, end)
		if err != nil {
			return nil, keyword, positions.errorAt(tokens[keyword].pos, err.Error())
		}
		start := positions.offset(tokens[keyword].pos)
		stop := positions.offset(tokens[end].pos)
		return &Edit{Start: start, End: stop, Replace: []byte(padNewlines(text, source[start:stop]))}, end, nil
	}
	// Inferred names: var a, b = ...
	if assignment < 0 {
		return nil, keyword, positions.errorAt(tokens[keyword].pos, "var/const declaration needs a type or initializer")
	}
	text, err := renderInferredDeclaration(kind, source, tokens, positions, keyword+1, lhsEnd, assignment, end)
	if err != nil {
		return nil, keyword, positions.errorAt(tokens[keyword].pos, err.Error())
	}
	start := positions.offset(tokens[keyword].pos)
	stop := positions.offset(tokens[end].pos)
	return &Edit{Start: start, End: stop, Replace: []byte(padNewlines(text, source[start:stop]))}, end, nil
}

// declarationItem is one name with optional type.
type declarationItem struct {
	name string
	typ  string
}

/// Agent:::renderColonDeclaration render name: Type declarations
func renderColonDeclaration(kind string, source []byte, tokens []tokenInfo, positions tokenPositions, start, lhsEnd, assignment, end int) (string, error) {
	items := make([]declarationItem, 0, 2)
	index := start
	for index < lhsEnd {
		if tokens[index].tok != token.IDENT {
			return "", fmt.Errorf("expected a variable name")
		}
		item := declarationItem{name: tokens[index].lit}
		index++
		if index < lhsEnd && tokens[index].tok == token.COLON {
			parsed, err := parseTypeAt(source, tokens, positions, index+1)
			if err != nil {
				return "", err
			}
			item.typ = parsed.goText
			index = parsed.end
		}
		items = append(items, item)
		if index == lhsEnd {
			break
		}
		if tokens[index].tok != token.COMMA {
			return "", fmt.Errorf("expected ',' between declarations")
		}
		index++
	}
	if len(items) == 0 {
		return "", fmt.Errorf("declaration is empty")
	}
	values, multi, err := declarationValues(source, tokens, positions, assignment, end)
	if err != nil {
		return "", err
	}
	return renderItems(kind, items, values, multi)
}

/// Agent:::renderTypeFirstDeclaration render Type name1, name2 declarations
func renderTypeFirstDeclaration(kind string, source []byte, tokens []tokenInfo, positions tokenPositions, names typeNames, start, lhsEnd, assignment, end int) (string, error) {
	items := make([]declarationItem, 0, 2)
	index := start
	for index < lhsEnd {
		parsed, err := parseTypeAt(source, tokens, positions, index)
		if err != nil {
			return "", err
		}
		index = parsed.end
		if index >= lhsEnd || tokens[index].tok != token.IDENT {
			return "", fmt.Errorf("type must be followed by exactly one variable name")
		}
		items = append(items, declarationItem{name: tokens[index].lit, typ: parsed.goText})
		index++
		if index == lhsEnd {
			break
		}
		if tokens[index].tok != token.COMMA {
			return "", fmt.Errorf("expected ',' after variable name")
		}
		if index+1 >= lhsEnd || !isKnownTypeStart(tokens, index+1, names) {
			return "", fmt.Errorf("type-first declarations must repeat the type for each name or use (a, b): T")
		}
		index++
	}
	values, multi, err := declarationValues(source, tokens, positions, assignment, end)
	if err != nil {
		return "", err
	}
	return renderItems(kind, items, values, multi)
}

/// Agent:::renderInferredDeclaration render var a, b = ...
func renderInferredDeclaration(kind string, source []byte, tokens []tokenInfo, positions tokenPositions, start, lhsEnd, assignment, end int) (string, error) {
	items := make([]declarationItem, 0, 2)
	for index := start; index < lhsEnd; index++ {
		if tokens[index].tok == token.COMMA {
			continue
		}
		if tokens[index].tok != token.IDENT {
			return "", fmt.Errorf("expected a variable name")
		}
		items = append(items, declarationItem{name: tokens[index].lit})
	}
	values, multi, err := declarationValues(source, tokens, positions, assignment, end)
	if err != nil {
		return "", err
	}
	return renderItems(kind, items, values, multi)
}

/// Agent:::declarationValues split initializers and detect multi-value form
func declarationValues(source []byte, tokens []tokenInfo, positions tokenPositions, assignment, end int) ([]string, bool, error) {
	if assignment < 0 {
		return nil, false, nil
	}
	start := assignment + 1
	if start >= end {
		return nil, false, fmt.Errorf("initializer is empty")
	}
	values := make([]string, 0, 2)
	depth := 0
	elementStart := start
	for index := start; index <= end; index++ {
		if index == end {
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
		return nil, false, fmt.Errorf("initializer is empty")
	}
	return values, len(values) == 1, nil
}

/// Agent:::renderItems generate Go declarations for parsed items
func renderItems(kind string, items []declarationItem, values []string, multi bool) (string, error) {
	allTyped := true
	allSame := true
	anyTyped := false
	for _, item := range items {
		if item.typ == "" {
			allTyped = false
		} else {
			anyTyped = true
		}
		if item.typ != items[0].typ {
			allSame = false
		}
	}
	if values == nil {
		if kind == "const" {
			return "", fmt.Errorf("const declaration requires an initializer")
		}
		var out strings.Builder
		for index, item := range items {
			if index > 0 {
				out.WriteString("; ")
			}
			out.WriteString("var ")
			out.WriteString(item.name)
			if item.typ != "" {
				out.WriteByte(' ')
				out.WriteString(item.typ)
			} else {
				return "", fmt.Errorf("variable %s needs a type or initializer", item.name)
			}
		}
		return out.String(), nil
	}
	if len(values) == 1 && len(items) > 1 {
		if kind == "const" {
			return "", fmt.Errorf("const multi-value declaration is not supported")
		}
		if allTyped && allSame {
			var out strings.Builder
			out.WriteString("var ")
			for index, item := range items {
				if index > 0 {
					out.WriteString(", ")
				}
				out.WriteString(item.name)
			}
			out.WriteByte(' ')
			out.WriteString(items[0].typ)
			out.WriteString(" = ")
			out.WriteString(values[0])
			return out.String(), nil
		}
		if !anyTyped {
			var out strings.Builder
			out.WriteString("var ")
			for index, item := range items {
				if index > 0 {
					out.WriteString(", ")
				}
				out.WriteString(item.name)
			}
			out.WriteString(" = ")
			out.WriteString(values[0])
			return out.String(), nil
		}
		return "", fmt.Errorf("multi-value var declaration with different types is not supported; use let")
	}
	if len(values) != len(items) {
		return "", fmt.Errorf("declaration has %d names but %d initializers", len(items), len(values))
	}
	var out strings.Builder
	for index, item := range items {
		if index > 0 {
			out.WriteString("; ")
		}
		out.WriteString(kind)
		out.WriteByte(' ')
		out.WriteString(item.name)
		if item.typ != "" {
			out.WriteByte(' ')
			out.WriteString(item.typ)
		}
		out.WriteString(" = ")
		out.WriteString(values[index])
	}
	return out.String(), nil
}

/// Agent:::isKnownTypeStart report whether a token starts a known type
func isKnownTypeStart(tokens []tokenInfo, index int, names typeNames) bool {
	if index >= len(tokens) {
		return false
	}
	switch tokens[index].tok {
	case token.MUL, token.LBRACK, token.MAP, token.CHAN, token.FUNC, token.STRUCT, token.INTERFACE, token.LPAREN, token.ELLIPSIS, token.ARROW, token.TILDE:
		return true
	case token.IDENT:
		if tokens[index].lit == "callback" && index+1 < len(tokens) && tokens[index+1].tok == token.LPAREN {
			return true
		}
		if names[tokens[index].lit] {
			return true
		}
		return index+1 < len(tokens) && tokens[index+1].tok == token.PERIOD
	default:
		return false
	}
}

/// Agent:::topLevelToken find a token at delimiter depth zero
func topLevelToken(tokens []tokenInfo, start, end int, wanted token.Token) int {
	depth := 0
	for index := start; index < end; index++ {
		switch tokens[index].tok {
		case token.LPAREN, token.LBRACK, token.LBRACE:
			depth++
		case token.RPAREN, token.RBRACK, token.RBRACE:
			if depth > 0 {
				depth--
			}
		default:
			if depth == 0 && tokens[index].tok == wanted {
				return index
			}
		}
	}
	return -1
}

/// Agent:::padNewlines preserve the original newline count
func padNewlines(text string, original []byte) string {
	originalCount := 0
	for _, value := range original {
		if value == '\n' {
			originalCount++
		}
	}
	generatedCount := 0
	for _, value := range text {
		if value == '\n' {
			generatedCount++
		}
	}
	if generatedCount < originalCount {
		return text + strings.Repeat("\n", originalCount-generatedCount)
	}
	return text
}

/// Agent:::stripDeclarationKeyword remove var/const prefixes from rendered specs
func stripDeclarationKeyword(text, kind string) string {
	parts := strings.Split(text, "; ")
	for index, part := range parts {
		parts[index] = strings.TrimPrefix(strings.TrimSpace(part), kind+" ")
	}
	return strings.Join(parts, "; ")
}

/// Agent:::rewriteNameGroup translate var (a, b): T
func rewriteNameGroup(filename string, source []byte, tokens []tokenInfo, positions tokenPositions, names typeNames, keyword, close int) (*Edit, int, error) {
	kind := tokens[keyword].tok.String()
	nameTokens := make([]string, 0, 2)
	for index := keyword + 2; index < close; index++ {
		if tokens[index].tok == token.COMMA || tokens[index].tok == token.SEMICOLON {
			continue
		}
		if tokens[index].tok != token.IDENT {
			return nil, keyword, positions.errorAt(tokens[index].pos, "name group expects variable names")
		}
		nameTokens = append(nameTokens, tokens[index].lit)
	}
	if len(nameTokens) == 0 {
		return nil, keyword, positions.errorAt(tokens[keyword].pos, "name group is empty")
	}
	parsed, err := parseTypeAt(source, tokens, positions, close+2)
	if err != nil {
		return nil, keyword, err
	}
	end := statementEnd(tokens, parsed.end)
	if end < 0 {
		end = len(tokens) - 1
	}
	if parsed.end < len(tokens) && tokens[parsed.end].tok == token.ASSIGN {
		return nil, keyword, positions.errorAt(tokens[parsed.end].pos, "initialized shared-type declarations use [a, b]: T = [...]")
	}
	if parsed.end < end {
		return nil, keyword, positions.errorAt(tokens[parsed.end].pos, "unexpected tokens after name group type")
	}
	if kind == "const" {
		return nil, keyword, positions.errorAt(tokens[keyword].pos, "const requires an initializer; use [a, b]: T = [...]")
	}
	text := "var " + strings.Join(nameTokens, ", ") + " " + parsed.goText
	start := positions.offset(tokens[keyword].pos)
	stop := positions.offset(tokens[end].pos)
	return &Edit{Start: start, End: stop, Replace: []byte(padNewlines(text, source[start:stop]))}, end, nil
}

/// Agent:::rewriteVarConstGroup normalize specs inside var (...) / const (...)
func rewriteVarConstGroup(filename string, source []byte, tokens []tokenInfo, positions tokenPositions, names typeNames, keyword, close int) (*Edit, int, error) {
	kind := tokens[keyword].tok.String()
	specs := make([]string, 0, 4)
	start := keyword + 2
	depth := 0
	for index := keyword + 2; index <= close; index++ {
		if index == close {
			if start < index {
				text, err := renderGroupSpec(kind, source, tokens, positions, names, start, index)
				if err != nil {
					return nil, keyword, err
				}
				specs = append(specs, text)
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
		case token.SEMICOLON:
			if depth == 0 {
				if start < index {
					text, err := renderGroupSpec(kind, source, tokens, positions, names, start, index)
					if err != nil {
						return nil, keyword, err
					}
					specs = append(specs, text)
				}
				start = index + 1
			}
		}
	}
	if len(specs) == 0 {
		return nil, keyword, positions.errorAt(tokens[keyword].pos, kind+" group is empty")
	}
	content := strings.Join(specs, "; ")
	startOffset := positions.offset(tokens[keyword+1].pos) + 1
	stopOffset := positions.offset(tokens[close].pos)
	original := source[startOffset:stopOffset]
	content = padNewlines(content, original)
	edit := Edit{Start: startOffset, End: stopOffset, Replace: []byte(content)}
	return &edit, close, nil
}

/// Agent:::renderGroupSpec render one var/const group spec without keyword
func renderGroupSpec(kind string, source []byte, tokens []tokenInfo, positions tokenPositions, names typeNames, start, end int) (string, error) {
	for start < end && tokens[start].tok == token.SEMICOLON {
		start++
	}
	if start >= end {
		return "", nil
	}
	assignment := topLevelToken(tokens, start, end, token.ASSIGN)
	lhsEnd := end
	if assignment >= 0 {
		lhsEnd = assignment
	}
	colon := topLevelToken(tokens, start, lhsEnd, token.COLON)
	var text string
	var err error
	switch {
	case colon >= 0:
		text, err = renderColonDeclaration(kind, source, tokens, positions, start, lhsEnd, assignment, end)
	case isKnownTypeStart(tokens, start, names):
		text, err = renderTypeFirstDeclaration(kind, source, tokens, positions, names, start, lhsEnd, assignment, end)
	case assignment >= 0:
		text, err = renderInferredDeclaration(kind, source, tokens, positions, start, lhsEnd, assignment, end)
	case kind == "const":
		text = strings.TrimSpace(string(source[positions.offset(tokens[start].pos) : positions.offset(tokens[end-1].pos)+tokenWidth(tokens[end-1])]))
	default:
		return "", positions.errorAt(tokens[start].pos, "var group spec needs a type or initializer")
	}
	if err != nil {
		return "", err
	}
	if colon >= 0 || isKnownTypeStart(tokens, start, names) || assignment >= 0 {
		text = stripDeclarationKeyword(text, kind)
	}
	return text, nil
}
