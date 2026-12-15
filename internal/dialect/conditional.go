package dialect

import (
	"go/scanner"
	"go/token"
	"sort"
	"strconv"
	"strings"
)

/// Agent:::rewriteConditionalSyntax rewrite ?? assignments and typed ternary declarations
func rewriteConditionalSyntax(filename string, source []byte) ([]byte, error) {
	tokens, positions, err := scanTokensAllowQuestions(filename, source)
	if err != nil {
		return nil, err
	}
	lineTokens := make(map[int][]tokenInfo)
	lineFirstIndex := make(map[int]int)
	questionLines := make(map[int]bool)
	for index, current := range tokens {
		if current.tok == token.EOF {
			continue
		}
		line := positions.fset.Position(current.pos).Line
		if isQuestionToken(current) {
			questionLines[line] = true
		}
		if current.tok == token.SEMICOLON && current.lit == "\n" {
			continue
		}
		if _, exists := lineFirstIndex[line]; !exists {
			lineFirstIndex[line] = index
		}
		lineTokens[line] = append(lineTokens[line], current)
	}
	if len(questionLines) == 0 {
		return source, nil
	}
	lines := make([]int, 0, len(questionLines))
	for line := range questionLines {
		lines = append(lines, line)
	}
	sort.Ints(lines)
	lineStarts := sourceLineStarts(source)
	edits := make([]Edit, 0, len(lines))
	usedNames := make(map[string]bool)
	for _, current := range tokens {
		if current.tok == token.IDENT {
			usedNames[current.lit] = true
		}
	}
	tempCounter := 0
	for _, line := range lines {
		tokensOnLine := lineTokens[line]
		if len(tokensOnLine) == 0 {
			continue
		}
		firstToken := tokensOnLine[0]
		firstOffset := positions.offset(firstToken.pos)
		if line < 1 || line > len(lineStarts) {
			return nil, positions.errorAt(firstToken.pos, "conditional syntax has an invalid source line")
		}
		if strings.TrimSpace(string(source[lineStarts[line-1]:firstOffset])) != "" {
			return nil, positions.errorAt(firstToken.pos, "conditional syntax must be a standalone statement on one line")
		}
		firstIndex := lineFirstIndex[line]
		if firstIndex > 0 {
			previous := tokens[firstIndex-1]
			switch previous.tok {
			case token.SEMICOLON, token.LBRACE, token.RBRACE, token.COLON:
			default:
				return nil, positions.errorAt(firstToken.pos, "conditional syntax must be a standalone statement on one line")
			}
		}
		for _, current := range tokensOnLine {
			if current.tok == token.SEMICOLON {
				return nil, positions.errorAt(current.pos, "conditional syntax must be a standalone statement on one line")
			}
		}
		hasCoalesce := lineContainsCoalesce(tokensOnLine, positions)
		assignIndex := topLevelToken(tokensOnLine, 0, len(tokensOnLine), token.ASSIGN)
		var edit Edit
		if tokensOnLine[0].tok == token.VAR {
			if hasCoalesce {
				return nil, positions.errorAt(firstToken.pos, "?? is only supported in let or simple assignment statements")
			}
			edit, err = buildTernaryEdit(source, tokensOnLine, positions)
		} else if hasCoalesce {
			edit, err = buildCoalesceEdit(source, tokensOnLine, positions)
		} else if tokensOnLine[0].tok == token.IDENT && tokensOnLine[0].lit != "let" && assignIndex > 0 {
			edit, err = buildTernaryAssignmentEdit(source, tokensOnLine, assignIndex, positions, usedNames, &tempCounter)
		} else {
			edit, err = buildTernaryEdit(source, tokensOnLine, positions)
		}
		if err != nil {
			return nil, err
		}
		edits = append(edits, edit)
	}
	return applyEdits(source, edits), nil
}

/// Agent:::scanTokensAllowQuestions scan source while accepting ? operator tokens
func scanTokensAllowQuestions(filename string, source []byte) ([]tokenInfo, tokenPositions, error) {
	fset := token.NewFileSet()
	file := fset.AddFile(filename, -1, len(source))
	var scanErrors []error
	handler := func(pos token.Position, message string) {
		if pos.Offset >= 0 && pos.Offset < len(source) && source[pos.Offset] == '?' {
			return
		}
		scanErrors = append(scanErrors, &Error{File: filename, Line: pos.Line, Column: pos.Column, Msg: message})
	}
	var lexer scanner.Scanner
	lexer.Init(file, source, handler, 0)
	tokens := make([]tokenInfo, 0, len(source)/4)
	for {
		pos, tok, lit := lexer.Scan()
		tokens = append(tokens, tokenInfo{pos: pos, tok: tok, lit: lit})
		if tok == token.EOF {
			break
		}
	}
	if len(scanErrors) > 0 {
		return nil, tokenPositions{}, scanErrors[0]
	}
	return tokens, tokenPositions{file: file, fset: fset}, nil
}

/// Agent:::isQuestionToken report whether a token is an FGO question mark
func isQuestionToken(current tokenInfo) bool {
	return current.tok == token.ILLEGAL && current.lit == "?"
}

/// Agent:::sourceLineStarts collect byte offsets for each source line
func sourceLineStarts(source []byte) []int {
	starts := []int{0}
	for index, value := range source {
		if value == '\n' {
			starts = append(starts, index+1)
		}
	}
	return starts
}

/// Agent:::lineContainsCoalesce report whether a line has an adjacent ?? pair
func lineContainsCoalesce(tokens []tokenInfo, positions tokenPositions) bool {
	for index := 0; index+1 < len(tokens); index++ {
		if !isQuestionToken(tokens[index]) || !isQuestionToken(tokens[index+1]) {
			continue
		}
		if positions.offset(tokens[index+1].pos) == positions.offset(tokens[index].pos)+1 {
			return true
		}
	}
	return false
}

/// Agent:::buildTernaryEdit capture condition, type and both branch values
func buildTernaryEdit(source []byte, tokens []tokenInfo, positions tokenPositions) (Edit, error) {
	if tokens[0].tok != token.VAR {
		return Edit{}, positions.errorAt(tokens[0].pos, "ternary expressions require a var declaration with an explicit type or a variable assignment")
	}
	assign := topLevelToken(tokens, 1, len(tokens), token.ASSIGN)
	if assign < 0 {
		return Edit{}, positions.errorAt(tokens[0].pos, "ternary var declaration requires '='")
	}
	if assign == 1 || assign+1 >= len(tokens) {
		return Edit{}, positions.errorAt(tokens[0].pos, "ternary var declaration is incomplete")
	}
	name, typeText, err := parseTypedDeclarationLHS(source, tokens[1:assign], positions)
	if err != nil {
		return Edit{}, err
	}
	rhs := tokens[assign+1:]
	condition, trueValue, falseValue, err := parseTernaryRHS(source, rhs, positions, tokens[0].pos)
	if err != nil {
		return Edit{}, err
	}
	replacement := "var " + name + ": " + typeText + "; if " + condition + " { " + name + " = " + trueValue + " } else { " + name + " = " + falseValue + " }"
	return tokenRangeEdit(source, tokens, positions, replacement), nil
}

/// Agent:::buildTernaryAssignmentEdit rewrite ternary assignment to variable or selector
func buildTernaryAssignmentEdit(source []byte, tokens []tokenInfo, assignIndex int, positions tokenPositions, usedNames map[string]bool, tempCounter *int) (Edit, error) {
	if assignIndex <= 0 || assignIndex+1 >= len(tokens) {
		return Edit{}, positions.errorAt(tokens[0].pos, "ternary assignment requires a left target and right expression")
	}
	target := tokens[:assignIndex]
	rhs := tokens[assignIndex+1:]
	lhsText := tokenSliceText(source, target, positions, 0, len(target)-1)
	if len(target) == 1 && target[0].tok == token.IDENT {
		if target[0].lit == "_" {
			return Edit{}, positions.errorAt(target[0].pos, "ternary assignment requires a variable name on the left")
		}
		condition, trueValue, falseValue, err := parseTernaryRHS(source, rhs, positions, tokens[0].pos)
		if err != nil {
			return Edit{}, err
		}
		replacement := "if " + condition + " { " + target[0].lit + " = " + trueValue + " } else { " + target[0].lit + " = " + falseValue + " }"
		return tokenRangeEdit(source, tokens, positions, replacement), nil
	}
	if !isSelectorTarget(target) {
		return Edit{}, positions.errorAt(target[0].pos, "ternary assignment target must be a variable name or simple selector such as obj.field")
	}
	condition, trueValue, falseValue, err := parseTernaryRHS(source, rhs, positions, tokens[0].pos)
	if err != nil {
		return Edit{}, err
	}
	tempName := nextPickTempName(usedNames, tempCounter)
	replacement := "let " + tempName + " = " + lhsText + "; if " + condition + " { " + tempName + " = " + trueValue + " } else { " + tempName + " = " + falseValue + " }; " + lhsText + " = " + tempName
	return tokenRangeEdit(source, tokens, positions, replacement), nil
}

/// Agent:::isSelectorTarget report whether a target is ident(.ident)+
func isSelectorTarget(tokens []tokenInfo) bool {
	if len(tokens) < 3 || len(tokens)%2 == 0 {
		return false
	}
	for index, current := range tokens {
		if index%2 == 0 {
			if current.tok != token.IDENT || current.lit == "_" {
				return false
			}
			continue
		}
		if current.tok != token.PERIOD {
			return false
		}
	}
	return true
}

/// Agent:::nextPickTempName allocate a unique ternary temporary variable name
func nextPickTempName(usedNames map[string]bool, counter *int) string {
	for {
		*counter = *counter + 1
		name := "___temp_variable_pick_teritary_" + strconv.Itoa(*counter)
		if !usedNames[name] {
			usedNames[name] = true
			return name
		}
	}
}

/// Agent:::parseTernaryRHS parse condition ? true : false expression tokens
func parseTernaryRHS(source []byte, rhs []tokenInfo, positions tokenPositions, anchorPos token.Pos) (string, string, string, error) {
	if len(rhs) == 0 {
		return "", "", "", positions.errorAt(anchorPos, "ternary requires an expression")
	}
	depth := 0
	questionIndex := -1
	colonIndex := -1
	for index, current := range rhs {
		if isQuestionToken(current) {
			if depth != 0 {
				return "", "", "", positions.errorAt(current.pos, "ternary must be at the top level of its expression")
			}
			if questionIndex >= 0 {
				return "", "", "", positions.errorAt(current.pos, "ternary cannot be nested or repeated")
			}
			questionIndex = index
			continue
		}
		switch current.tok {
		case token.LPAREN, token.LBRACK, token.LBRACE:
			depth++
		case token.RPAREN, token.RBRACK, token.RBRACE:
			if depth > 0 {
				depth--
			}
		case token.COLON:
			if depth == 0 {
				if questionIndex < 0 {
					return "", "", "", positions.errorAt(current.pos, "ternary ':' has no matching '?'")
				}
				if colonIndex >= 0 {
					return "", "", "", positions.errorAt(current.pos, "ternary must have exactly one ':'")
				}
				colonIndex = index
			}
		}
	}
	if questionIndex < 0 {
		return "", "", "", positions.errorAt(anchorPos, "ternary requires '?'")
	}
	if colonIndex < 0 {
		return "", "", "", positions.errorAt(rhs[questionIndex].pos, "ternary requires ':' after the true branch")
	}
	if questionIndex == 0 || colonIndex == questionIndex+1 || colonIndex == len(rhs)-1 {
		return "", "", "", positions.errorAt(rhs[questionIndex].pos, "ternary condition and both branches must be non-empty")
	}
	condition := tokenSliceText(source, rhs, positions, 0, questionIndex-1)
	trueValue := tokenSliceText(source, rhs, positions, questionIndex+1, colonIndex-1)
	falseValue := tokenSliceText(source, rhs, positions, colonIndex+1, len(rhs)-1)
	return condition, trueValue, falseValue, nil
}

/// Agent:::buildCoalesceEdit rewrite let/assignment null coalescing
func buildCoalesceEdit(source []byte, tokens []tokenInfo, positions tokenPositions) (Edit, error) {
	if len(tokens) < 4 {
		return Edit{}, positions.errorAt(tokens[0].pos, "?? requires an assignment expression")
	}
	name := ""
	declaration := false
	var rhs []tokenInfo
	if tokens[0].tok == token.IDENT && tokens[0].lit == "let" {
		if tokens[1].tok != token.IDENT || tokens[2].tok != token.ASSIGN {
			return Edit{}, positions.errorAt(tokens[0].pos, "?? let form expects let name = expression")
		}
		name = tokens[1].lit
		declaration = true
		rhs = tokens[3:]
	} else if tokens[0].tok == token.IDENT && tokens[1].tok == token.ASSIGN {
		name = tokens[0].lit
		rhs = tokens[2:]
	} else {
		return Edit{}, positions.errorAt(tokens[0].pos, "?? is only supported in let or simple assignment statements")
	}
	if len(rhs) == 0 {
		return Edit{}, positions.errorAt(tokens[0].pos, "?? assignment requires an initializer")
	}
	questionIndices := make([]int, 0, 2)
	depth := 0
	for index, current := range rhs {
		if isQuestionToken(current) {
			if depth != 0 {
				return Edit{}, positions.errorAt(current.pos, "?? must be at the top level of the assignment")
			}
			questionIndices = append(questionIndices, index)
			continue
		}
		switch current.tok {
		case token.LPAREN, token.LBRACK, token.LBRACE:
			depth++
		case token.RPAREN, token.RBRACK, token.RBRACE:
			if depth > 0 {
				depth--
			}
		}
	}
	if len(questionIndices) != 2 {
		return Edit{}, positions.errorAt(tokens[0].pos, "?? only supports one operator per statement")
	}
	first := questionIndices[0]
	second := questionIndices[1]
	if second != first+1 || positions.offset(rhs[second].pos) != positions.offset(rhs[first].pos)+1 {
		return Edit{}, positions.errorAt(rhs[first].pos, "?? must be written as two adjacent question marks")
	}
	if first == 0 || second == len(rhs)-1 {
		return Edit{}, positions.errorAt(rhs[first].pos, "?? requires expressions on both sides")
	}
	left := tokenSliceText(source, rhs, positions, 0, first-1)
	right := tokenSliceText(source, rhs, positions, second+1, len(rhs)-1)
	var replacement string
	if declaration {
		replacement = "let " + name + " = " + left + "; if " + name + " == null { " + name + " = " + right + " }"
	} else {
		replacement = name + " = " + left + "; if " + name + " == null { " + name + " = " + right + " }"
	}
	return tokenRangeEdit(source, tokens, positions, replacement), nil
}

/// Agent:::parseTypedDeclarationLHS parse one explicit type and variable name
func parseTypedDeclarationLHS(source []byte, lhs []tokenInfo, positions tokenPositions) (string, string, error) {
	if len(lhs) < 2 || lhs[0].tok != token.IDENT {
		return "", "", positions.errorAt(lhs[0].pos, "ternary var declaration requires one explicit type and one variable")
	}
	if lhs[1].tok == token.COLON {
		if len(lhs) < 3 {
			return "", "", positions.errorAt(lhs[0].pos, "var declaration requires an explicit type")
		}
		parsed, err := parseTypeAt(source, lhs, positions, 2)
		if err != nil {
			return "", "", err
		}
		if parsed.end != len(lhs) {
			return "", "", positions.errorAt(lhs[0].pos, "ternary var declaration accepts one variable and one explicit type")
		}
		typeText := tokenSliceText(source, lhs, positions, 2, len(lhs)-1)
		return lhs[0].lit, typeText, nil
	}
	parsed, err := parseTypeAt(source, lhs, positions, 0)
	if err != nil {
		return "", "", err
	}
	if parsed.end != len(lhs)-1 || lhs[parsed.end].tok != token.IDENT {
		return "", "", positions.errorAt(lhs[0].pos, "ternary var declaration requires one explicit type and one variable")
	}
	typeText := tokenSliceText(source, lhs, positions, 0, parsed.end-1)
	return lhs[parsed.end].lit, typeText, nil
}

/// Agent:::tokenSliceText extract trimmed source text for a token range
func tokenSliceText(source []byte, tokens []tokenInfo, positions tokenPositions, start, end int) string {
	startOffset := positions.offset(tokens[start].pos)
	last := tokens[end]
	endOffset := positions.offset(last.pos) + tokenWidth(last)
	return strings.TrimSpace(string(source[startOffset:endOffset]))
}

/// Agent:::tokenRangeEdit replace a full line token range with generated text
func tokenRangeEdit(source []byte, tokens []tokenInfo, positions tokenPositions, replacement string) Edit {
	start := positions.offset(tokens[0].pos)
	last := tokens[len(tokens)-1]
	end := positions.offset(last.pos) + tokenWidth(last)
	return Edit{Start: start, End: end, Replace: []byte(replacement)}
}
