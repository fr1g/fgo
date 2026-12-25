package dialect

import (
	"bytes"
	"fmt"
	"go/token"
	"strings"
)

/// Agent:::normalizeExpressions rewrite is assertions and if using headers
func normalizeExpressions(filename string, source []byte) ([]byte, error) {
	tokens, positions, err := scanTokens(filename, source)
	if err != nil {
		return nil, err
	}
	edits := make([]Edit, 0)
	for index := 0; index < len(tokens); index++ {
		if tokens[index].tok == token.SWITCH {
			end, err := rewriteTypeSwitchHeader(filename, source, tokens, positions, index, &edits)
			if err != nil {
				return nil, err
			}
			if end > index {
				index = end
				continue
			}
		}
		if tokens[index].tok == token.IF && index+2 < len(tokens) &&
			tokens[index+1].tok == token.IDENT && tokens[index+1].lit == "using" &&
			tokens[index+2].tok == token.LPAREN {
			end, err := rewriteUsingHeader(filename, source, tokens, positions, index, &edits)
			if err != nil {
				return nil, err
			}
			index = end
			continue
		}
		if tokens[index].tok != token.IDENT || tokens[index].lit != "is" {
			continue
		}
		if index > 0 && tokens[index-1].tok == token.PERIOD {
			continue
		}
		end, goType, err := parseAssertionType(source, tokens, positions, index+1)
		if err != nil {
			return nil, positions.errorAt(tokens[index].pos, err.Error())
		}
		if end <= index+1 {
			continue
		}
		leftStart := expressionStart(tokens, index)
		if leftStart < 0 {
			return nil, positions.errorAt(tokens[index].pos, "is assertion has no left expression")
		}
		left := string(source[positions.offset(tokens[leftStart].pos):positions.offset(tokens[index].pos)])
		left = strings.TrimSpace(left)
		typeEnd := positions.offset(tokens[end-1].pos) + tokenWidth(tokens[end-1])
		spanStart := positions.offset(tokens[leftStart].pos)
		if bytes.Count(source[spanStart:typeEnd], []byte{'\n'}) > 0 {
			return nil, positions.errorAt(tokens[index].pos, "is assertion must be on one line")
		}
		replacement := "func() bool { _, fgoOk := " + left + ".(" + goType + "); return fgoOk }()"
		edits = append(edits, Edit{Start: spanStart, End: typeEnd, Replace: []byte(replacement)})
		index = end - 1
	}
	return applyEdits(source, edits), nil
}

/// Agent:::rewriteTypeSwitchHeader translate switch oftype/typeof headers
func rewriteTypeSwitchHeader(filename string, source []byte, tokens []tokenInfo, positions tokenPositions, switchIndex int, edits *[]Edit) (int, error) {
	keywordIndex := switchIndex + 1
	parenthesized := false
	if keywordIndex < len(tokens) && tokens[keywordIndex].tok == token.LPAREN {
		parenthesized = true
		keywordIndex++
	}
	if keywordIndex >= len(tokens) || tokens[keywordIndex].tok != token.IDENT {
		return switchIndex, nil
	}
	keyword := tokens[keywordIndex].lit
	if keyword != "oftype" && keyword != "typeof" {
		return switchIndex, nil
	}
	if keywordIndex+1 >= len(tokens) || tokens[keywordIndex+1].tok != token.IDENT {
		return switchIndex, positions.errorAt(tokens[keywordIndex].pos, keyword+" requires a variable name")
	}
	name := tokens[keywordIndex+1].lit
	if name == "_" {
		return switchIndex, positions.errorAt(tokens[keywordIndex+1].pos, keyword+" variable name must not be blank")
	}
	next := keywordIndex + 2
	startToken := tokens[keywordIndex]
	stopToken := tokens[keywordIndex+1]
	if parenthesized {
		if next >= len(tokens) || tokens[next].tok != token.RPAREN {
			return switchIndex, positions.errorAt(tokens[keywordIndex].pos, keyword+" parenthesized header requires ')' after the variable name")
		}
		startToken = tokens[switchIndex+1]
		stopToken = tokens[next]
		next++
	}
	if next >= len(tokens) || tokens[next].tok != token.LBRACE {
		return switchIndex, positions.errorAt(tokens[keywordIndex].pos, keyword+" must be followed by a variable name and a switch block")
	}
	start := positions.offset(startToken.pos)
	stop := positions.offset(stopToken.pos) + tokenWidth(stopToken)
	replacement := name + ".(type)"
	if keyword == "oftype" {
		replacement = name + " := " + replacement
	}
	*edits = append(*edits, Edit{Start: start, End: stop, Replace: []byte(replacement)}) // rewrite the guarded type switch header
	return next, nil
}

/// Agent:::rewriteUsingHeader rewrite if using (v, ok = expr) / (r = recover())
func rewriteUsingHeader(filename string, source []byte, tokens []tokenInfo, positions tokenPositions, ifIndex int, edits *[]Edit) (int, error) {
	open := ifIndex + 2
	closeIndex := matchDelimiter(tokens, open, token.LPAREN, token.RPAREN)
	if closeIndex < 0 || closeIndex+1 >= len(tokens) || tokens[closeIndex+1].tok != token.LBRACE {
		return ifIndex, positions.errorAt(tokens[ifIndex].pos, "using header must end with a block")
	}
	assignment := -1
	depth := 0
	for index := open + 1; index < closeIndex; index++ {
		switch tokens[index].tok {
		case token.LPAREN, token.LBRACK, token.LBRACE:
			depth++
		case token.RPAREN, token.RBRACK, token.RBRACE:
			if depth > 0 {
				depth--
			}
		case token.ASSIGN:
			if depth == 0 {
				assignment = index
			}
		}
		if assignment >= 0 {
			break
		}
	}
	if assignment < 0 {
		return ifIndex, positions.errorAt(tokens[ifIndex].pos, "using header requires name = expression")
	}
	names := make([]string, 0, 2)
	expectName := true
	for index := open + 1; index < assignment; index++ {
		current := tokens[index]
		if current.tok == token.SEMICOLON {
			continue
		}
		if expectName {
			if current.tok != token.IDENT {
				return ifIndex, positions.errorAt(current.pos, "using header expects a variable name")
			}
			if current.lit == "_" {
				return ifIndex, positions.errorAt(current.pos, "using header variables must not be blank")
			}
			names = append(names, current.lit)
			expectName = false
			continue
		}
		if current.tok != token.COMMA {
			return ifIndex, positions.errorAt(current.pos, "using header expects ',' between variables")
		}
		expectName = true
	}
	if expectName || len(names) == 0 || len(names) > 2 {
		return ifIndex, positions.errorAt(tokens[ifIndex].pos, "using header expects one variable or a value, ok pair")
	}
	condition := ""
	if len(names) == 1 {
		condition = names[0] + " != nil"
	} else {
		condition = names[1]
	}
	editsAppend(edits,
		blankToken(positions, tokens[ifIndex+1]),
		blankToken(positions, tokens[open]),
		replaceToken(positions, tokens[assignment], []byte(":=")),
		replaceToken(positions, tokens[closeIndex], []byte("; "+condition)),
	)
	return closeIndex, nil
}

/// Agent:::editsAppend append several edits
func editsAppend(target *[]Edit, edits ...Edit) {
	*target = append(*target, edits...)
}

/// Agent:::expressionStart find the start of the left side of an is assertion
func expressionStart(tokens []tokenInfo, isIndex int) int {
	depth := 0
	for index := isIndex - 1; index >= 0; index-- {
		switch tokens[index].tok {
		case token.RPAREN, token.RBRACK, token.RBRACE:
			depth++
		case token.LPAREN, token.LBRACK, token.LBRACE:
			if depth == 0 {
				return index + 1
			}
			depth--
		}
		if depth != 0 {
			continue
		}
		switch tokens[index].tok {
		case token.COMMA, token.ASSIGN, token.DEFINE, token.SEMICOLON, token.COLON,
			token.RETURN, token.IF, token.FOR, token.SWITCH, token.CASE, token.ARROW,
			token.LAND, token.LOR, token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ,
			token.ADD, token.SUB, token.MUL, token.QUO, token.REM, token.NOT:
			return index + 1
		}
	}
	return 0
}

/// Agent:::parseAssertionType parse a simple type for x is T
func parseAssertionType(source []byte, tokens []tokenInfo, positions tokenPositions, start int) (int, string, error) {
	if start >= len(tokens) {
		return start, "", fmt.Errorf("is requires a type")
	}
	index := start
	goType := ""
	switch tokens[index].tok {
	case token.IDENT:
		goType = tokens[index].lit
		index++
		for index+1 < len(tokens) && tokens[index].tok == token.PERIOD && tokens[index+1].tok == token.IDENT {
			goType += "." + tokens[index+1].lit
			index += 2
		}
	case token.MUL:
		index++
		end, inner, err := parseAssertionType(source, tokens, positions, index)
		if err != nil {
			return start, "", err
		}
		goType = "*" + inner
		index = end
	default:
		return start, "", fmt.Errorf("is requires a type name")
	}
	for index < len(tokens) {
		if tokens[index].tok == token.QUO && index+2 < len(tokens) && tokens[index+1].tok == token.LBRACK && tokens[index+2].tok == token.RBRACK {
			goType = "[]" + goType
			index += 3
			continue
		}
		if tokens[index].tok == token.LBRACK {
			if index+1 < len(tokens) && tokens[index+1].tok == token.RBRACK {
				goType = "[]" + goType
				index += 2
				continue
			}
			closeIndex := matchDelimiter(tokens, index, token.LBRACK, token.RBRACK)
			if closeIndex < 0 {
				return start, "", fmt.Errorf("unterminated array type")
			}
			openOffset := positions.offset(tokens[index].pos)
			closeOffset := positions.offset(tokens[closeIndex].pos)
			goType = "[" + string(source[openOffset+1:closeOffset]) + "]" + goType
			index = closeIndex + 1
			continue
		}
		break
	}
	return index, goType, nil
}
