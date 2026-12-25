package dialect

import (
	"fmt"
	"go/token"
	"strings"

	"github.com/fr1g/fgo/internal/fgoflags"
)

const classConstructorPrefix = "___Constructor"

// classField is one class field.
type classField struct {
	name string
	typ  string
}

// classMethod is one method declared inside a class.
type classMethod struct {
	name       string
	funcStart  int
	bodyOpen   int
	bodyClose  int
	sourceText string
}

// classInfo is one FGO class declaration.
type classInfo struct {
	name     string
	base     string
	realizes []string
	fields   []classField
	methods  []classMethod
	start    int
	end      int
}

/// Agent:::rewriteClassNewCalls translate new Type(...) and new Type{...} calls
func rewriteClassNewCalls(filename string, source []byte) ([]byte, error) {
	tokens, positions, err := scanTokens(filename, source)
	if err != nil {
		return nil, err
	}
	edits := make([]Edit, 0)
	for index := 0; index < len(tokens); index++ {
		if tokens[index].tok != token.IDENT || tokens[index].lit != "new" {
			continue
		}
		if index > 0 && tokens[index-1].tok == token.PERIOD {
			continue
		}
		if index+2 >= len(tokens) || tokens[index+1].tok != token.IDENT {
			continue
		}
		next := tokens[index+2].tok
		if next != token.LPAREN && next != token.LBRACE {
			continue
		}
		start := positions.offset(tokens[index].pos)
		stop := positions.offset(tokens[index+1].pos) + tokenWidth(tokens[index+1])
		replacement := classConstructorPrefix + tokens[index+1].lit
		if next == token.LBRACE {
			replacement = "&" + tokens[index+1].lit
		}
		edits = append(edits, Edit{Start: start, End: stop, Replace: []byte(replacement)}) // rewrite constructor call or composite literal
		index++
	}
	return applyEdits(source, edits), nil // apply all constructor call rewrites together
}

/// Agent:::rewriteClasses translate class declarations into Go structs and methods
func rewriteClasses(filename string, source []byte, mode fgoflags.Mode, warnings *[]string) ([]byte, error) {
	tokens, positions, err := scanTokens(filename, source)
	if err != nil {
		return nil, err
	}
	classes := make([]*classInfo, 0)
	byName := map[string]*classInfo{}
	for index := 0; index < len(tokens); index++ {
		if tokens[index].tok != token.IDENT || tokens[index].lit != "class" {
			continue
		}
		if index > 0 && tokens[index-1].tok == token.PERIOD {
			continue
		}
		info, end, err := parseClass(filename, source, tokens, positions, index)
		if err != nil {
			return nil, err
		}
		classes = append(classes, info)
		byName[info.name] = info
		index = end
	}
	edits := make([]Edit, 0)
	for _, info := range classes {
		text, err := renderClass(filename, info, byName, source, tokens, positions, mode, warnings)
		if err != nil {
			return nil, err
		}
		text = strings.TrimSuffix(text, "\n")
		originalNewlines := strings.Count(string(source[positions.offset(tokens[info.start].pos):positions.offset(tokens[info.end].pos)+tokenWidth(tokens[info.end])]), "\n")
		generatedNewlines := strings.Count(text, "\n")
		if generatedNewlines > originalNewlines {
			return nil, positions.errorAt(tokens[info.start].pos, "class transformation would increase line count")
		}
		if generatedNewlines < originalNewlines {
			text += strings.Repeat("\n", originalNewlines-generatedNewlines)
		}
		start := positions.offset(tokens[info.start].pos)
		stop := positions.offset(tokens[info.end].pos) + tokenWidth(tokens[info.end])
		edits = append(edits, Edit{Start: start, End: stop, Replace: []byte(text)})
	}
	return applyEdits(source, edits), nil
}

/// Agent:::parseClass parse one class declaration
func parseClass(filename string, source []byte, tokens []tokenInfo, positions tokenPositions, start int) (*classInfo, int, error) {
	info := &classInfo{start: start}
	index := start + 1
	if index >= len(tokens) || tokens[index].tok != token.IDENT {
		return nil, start, positions.errorAt(tokens[start].pos, "class requires a name")
	}
	info.name = tokens[index].lit
	index++
	if index < len(tokens) && tokens[index].tok == token.IDENT && tokens[index].lit == "servantof" {
		index++
		if index >= len(tokens) || tokens[index].tok != token.IDENT {
			return nil, start, positions.errorAt(tokens[start].pos, "servantof requires a base class")
		}
		info.base = tokens[index].lit
		index++
	}
	if index < len(tokens) && tokens[index].tok == token.IDENT && tokens[index].lit == "realize" {
		index++
		for index < len(tokens) && tokens[index].tok != token.LBRACE {
			if tokens[index].tok == token.COMMA || tokens[index].tok == token.SEMICOLON {
				index++
				continue
			}
			if tokens[index].tok != token.IDENT {
				return nil, start, positions.errorAt(tokens[index].pos, "realize expects interface names")
			}
			info.realizes = append(info.realizes, tokens[index].lit)
			index++
		}
	}
	if index >= len(tokens) || tokens[index].tok != token.LBRACE {
		return nil, start, positions.errorAt(tokens[start].pos, "class requires a body")
	}
	closeIndex := matchDelimiter(tokens, index, token.LBRACE, token.RBRACE)
	if closeIndex < 0 {
		return nil, start, positions.errorAt(tokens[start].pos, "unterminated class body")
	}
	body := index + 1
	for body < closeIndex {
		if tokens[body].tok == token.SEMICOLON {
			body++
			continue
		}
		if tokens[body].tok == token.FUNC {
			method, next, err := parseClassMethod(filename, source, tokens, positions, body, closeIndex)
			if err != nil {
				return nil, start, err
			}
			info.methods = append(info.methods, method)
			body = next
			continue
		}
		field, next, err := parseStructField(source, tokens, positions, collectTypeNames(tokens), body, closeIndex)
		if err != nil {
			return nil, start, err
		}
		if field.name == "" {
			return nil, start, positions.errorAt(tokens[body].pos, "class fields need a name")
		}
		info.fields = append(info.fields, classField{name: field.name, typ: field.typ})
		body = next
	}
	info.end = closeIndex
	return info, closeIndex, nil
}

/// Agent:::parseClassMethod parse one method inside a class
func parseClassMethod(filename string, source []byte, tokens []tokenInfo, positions tokenPositions, start, classClose int) (classMethod, int, error) {
	nameIndex := start + 1
	if nameIndex >= classClose || tokens[nameIndex].tok != token.IDENT {
		return classMethod{}, start, positions.errorAt(tokens[start].pos, "class method requires a name")
	}
	methodName := tokens[nameIndex].lit
	paramsOpen := nameIndex + 1
	if paramsOpen >= classClose || tokens[paramsOpen].tok != token.LPAREN {
		return classMethod{}, start, positions.errorAt(tokens[nameIndex].pos, "class method requires a parameter list")
	}
	paramsClose := matchDelimiter(tokens, paramsOpen, token.LPAREN, token.RPAREN)
	if paramsClose < 0 {
		return classMethod{}, start, positions.errorAt(tokens[paramsOpen].pos, "unterminated method parameters")
	}
	bodyOpen := -1
	depth := 0
	for index := paramsClose + 1; index < classClose; index++ {
		switch tokens[index].tok {
		case token.LPAREN, token.LBRACK, token.LBRACE:
			if tokens[index].tok == token.LBRACE && depth == 0 {
				bodyOpen = index
				index = classClose
				continue
			}
			depth++
		case token.RPAREN, token.RBRACK, token.RBRACE:
			if depth > 0 {
				depth--
			}
		}
	}
	if bodyOpen < 0 {
		return classMethod{}, start, positions.errorAt(tokens[start].pos, "class method requires a body")
	}
	bodyClose := matchDelimiter(tokens, bodyOpen, token.LBRACE, token.RBRACE)
	if bodyClose < 0 {
		return classMethod{}, start, positions.errorAt(tokens[bodyOpen].pos, "unterminated method body")
	}
	startOffset := positions.offset(tokens[start].pos)
	endOffset := positions.offset(tokens[bodyClose].pos) + tokenWidth(tokens[bodyClose])
	return classMethod{
		name:       methodName,
		funcStart:  start,
		bodyOpen:   bodyOpen,
		bodyClose:  bodyClose,
		sourceText: string(source[startOffset:endOffset]),
	}, bodyClose + 1, nil
}

/// Agent:::renderClass generate Go type, methods, constructor and assertions
func renderClass(filename string, info *classInfo, classes map[string]*classInfo, source []byte, tokens []tokenInfo, positions tokenPositions, mode fgoflags.Mode, warnings *[]string) (string, error) {
	receiver := classReceiverName(mode)
	classStartLine := positions.fset.Position(tokens[info.start].pos).Line
	classEndLine := positions.fset.Position(tokens[info.end].pos).Line
	totalLines := classEndLine - classStartLine + 1
	if totalLines < 1 {
		totalLines = 1
	}
	lines := make([]string, totalLines)
	var out strings.Builder
	out.WriteString("type ")
	out.WriteString(info.name)
	out.WriteString(" struct {")
	if info.base != "" {
		out.WriteString(info.base)
		out.WriteString("; ")
	}
	for _, field := range info.fields {
		out.WriteString(field.name)
		out.WriteString(" ")
		out.WriteString(field.typ)
		out.WriteString("; ")
	}
	out.WriteString("}")
	lines[0] = out.String()
	lastOccupied := 0
	for _, method := range info.methods {
		text, err := rewriteClassMethod(filename, info, method, receiver, classes, source, tokens, positions, mode, warnings)
		if err != nil {
			return "", err
		}
		text = "func (" + receiver + " *" + info.name + ")" + strings.TrimPrefix(text, "func")
		methodStartLine := positions.fset.Position(tokens[method.funcStart].pos).Line
		relative := methodStartLine - classStartLine
		for offset, line := range strings.Split(text, "\n") {
			index := relative + offset
			if index < 0 || index >= totalLines {
				return "", fmt.Errorf("class %s method %s exceeds class line range", info.name, method.name)
			}
			if lines[index] == "" {
				lines[index] = line
			} else {
				lines[index] += "; " + line
			}
			if index > lastOccupied {
				lastOccupied = index
			}
		}
	}
	constructor, err := renderClassConstructor(info, classes)
	if err != nil {
		return "", err
	}
	extras := make([]string, 0, 1+len(info.realizes))
	extras = append(extras, constructor)
	for _, iface := range info.realizes {
		extras = append(extras, "var _ "+iface+" = (*"+info.name+")(nil)")
	}
	placeIndex := lastOccupied + 1
	for len(extras) > 0 && placeIndex < totalLines {
		lines[placeIndex] = extras[0]
		extras = extras[1:]
		placeIndex++
	}
	for _, extra := range extras {
		if lines[totalLines-1] == "" {
			lines[totalLines-1] = extra
		} else {
			lines[totalLines-1] += "; " + extra
		}
	}
	return strings.Join(lines, "\n") + "\n", nil
}

/// Agent:::classReceiverName choose the generated receiver keyword for one mode
func classReceiverName(mode fgoflags.Mode) string {
	if mode == fgoflags.ModePure {
		return "this"
	}
	return "self"
}

/// Agent:::receiverAliasAllowed report whether a receiver spelling is allowed in one mode
func receiverAliasAllowed(mode fgoflags.Mode, name string) bool {
	if name != "self" && name != "this" {
		return false
	}
	if mode == fgoflags.ModePure {
		return name == "this"
	}
	return true
}

/// Agent:::rewriteClassMethod rewrite base and receiver aliases in a method
func rewriteClassMethod(filename string, info *classInfo, method classMethod, receiver string, classes map[string]*classInfo, source []byte, tokens []tokenInfo, positions tokenPositions, mode fgoflags.Mode, warnings *[]string) (string, error) {
	text := method.sourceText
	startOffset := positions.offset(tokens[method.funcStart].pos)
	edits := make([]Edit, 0)
	for index := method.funcStart; index <= method.bodyClose; index++ {
		if tokens[index].tok != token.IDENT || tokens[index].lit != "base" {
			continue
		}
		if index > 0 && tokens[index-1].tok == token.PERIOD {
			continue
		}
		if index+3 >= len(tokens) || tokens[index+1].tok != token.PERIOD || tokens[index+2].tok != token.IDENT || tokens[index+3].tok != token.LPAREN {
			return "", positions.errorAt(tokens[index].pos, "base only supports base.Method(...)")
		}
		methodName := tokens[index+2].lit
		path, ok := findBaseMethodPath(info, methodName, classes)
		if !ok || info.base == "" {
			return "", positions.errorAt(tokens[index].pos, "base requires a base class method")
		}
		replacement := receiver + "." + path + "." + methodName
		start := positions.offset(tokens[index].pos) - startOffset
		stop := start + tokenWidth(tokens[index]) + 1 + tokenWidth(tokens[index+2])
		edits = append(edits, Edit{Start: start, End: stop, Replace: []byte(replacement)})
		index += 2
	}
	for index := method.bodyOpen + 1; index < method.bodyClose; index++ {
		if tokens[index].tok != token.IDENT {
			continue
		}
		name := tokens[index].lit
		if name != "self" && name != "this" {
			continue
		}
		if index > 0 && tokens[index-1].tok == token.PERIOD {
			continue
		}
		if !receiverAliasAllowed(mode, name) {
			return "", positions.errorAt(tokens[index].pos, "pure mode: self is disabled; use \"this\" to refer to the current object")
		}
		if mode == fgoflags.ModeLearner && name == "self" && warnings != nil {
			location := positions.fset.Position(tokens[index].pos)
			*warnings = append(*warnings, fmt.Sprintf("%s:%d:%d: learner mode: self still refers to the current object, but pure mode only accepts this", filename, location.Line, location.Column))
		}
		if name == receiver {
			continue
		}
		start := positions.offset(tokens[index].pos) - startOffset
		stop := start + tokenWidth(tokens[index])
		edits = append(edits, Edit{Start: start, End: stop, Replace: []byte(receiver)})
	}
	return string(applyEdits([]byte(text), edits)), nil
}

/// Agent:::findBaseMethodPath find the recursive path to a base method
func findBaseMethodPath(info *classInfo, method string, classes map[string]*classInfo) (string, bool) {
	if info.base == "" {
		return "", false
	}
	path := info.base
	current, ok := classes[info.base]
	if !ok {
		return path, true
	}
	for {
		for _, candidate := range current.methods {
			if candidate.name == method {
				return path, true
			}
		}
		if current.base == "" {
			return path, true
		}
		path += "." + current.base
		next, exists := classes[current.base]
		if !exists {
			return path, true
		}
		current = next
	}
}

/// Agent:::renderClassConstructor generate a ___ConstructorClass constructor
func renderClassConstructor(info *classInfo, classes map[string]*classInfo) (string, error) {
	fields, literal, err := classConstructorFields(info, classes)
	if err != nil {
		return "", err
	}
	params := make([]string, 0, len(fields))
	for _, field := range fields {
		params = append(params, field.name+" "+field.typ)
	}
	var out strings.Builder
	out.WriteString("func ")
	out.WriteString(classConstructorPrefix)
	out.WriteString(info.name)
	out.WriteString("(")
	out.WriteString(strings.Join(params, ", "))
	out.WriteString(") *")
	out.WriteString(info.name)
	out.WriteString(" { return &")
	out.WriteString(info.name)
	out.WriteString("{")
	out.WriteString(literal)
	out.WriteString("} }")
	return out.String(), nil
}

/// Agent:::classConstructorFields collect constructor fields and struct literal text
func classConstructorFields(info *classInfo, classes map[string]*classInfo) ([]classField, string, error) {
	fields := make([]classField, 0)
	parts := make([]string, 0)
	seen := map[string]bool{}
	if info.base != "" {
		base, ok := classes[info.base]
		if !ok {
			fields = append(fields, classField{name: "base", typ: info.base})
			parts = append(parts, info.base+": base")
		} else {
			baseFields, baseLiteral, err := classConstructorFields(base, classes)
			if err != nil {
				return nil, "", err
			}
			for _, field := range baseFields {
				if seen[field.name] {
					return nil, "", fmt.Errorf("constructor field %q is duplicated", field.name)
				}
				seen[field.name] = true
				fields = append(fields, field)
			}
			parts = append(parts, info.base+": "+info.base+"{"+baseLiteral+"}")
		}
	}
	for _, field := range info.fields {
		if seen[field.name] {
			return nil, "", fmt.Errorf("constructor field %q is duplicated", field.name)
		}
		seen[field.name] = true
		fields = append(fields, field)
		parts = append(parts, field.name+": "+field.name)
	}
	return fields, strings.Join(parts, ", "), nil
}
