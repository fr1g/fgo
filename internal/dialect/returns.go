package dialect

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"

	"github.com/fr1g/fgo/internal/fgoflags"
)

// rewriteReturns translates FGO return clauses into Go signatures.
//
// Supported forms after the parameter list:
//
//	returns (T, U) throwable   -> (T, U, error)
//	returns T throwable        -> (T, error)
//	returns (T) / returns T    -> T-style result list
//	returns () / returns       -> no result
//	returns throwable          -> error
//	returns void throwable     -> error
//	returns void               -> no result
//	void throwable             -> error
//	void                       -> no result
//	throwable                  -> error
//
// A name after throwable creates a named error result. Unnamed ordinary
// results receive generated names ___anonymous_return_value_1, _2, ...:
//
//	returns (T) throwable err  -> (___anonymous_return_value_1 T, err error)
//	throwable err              -> (err error)
//
// In functions using throws/throwable, a return statement that lists only the
// ordinary results appends the named error result when present, otherwise nil.
//
/// Agent:::rewriteReturns translate returns/throwable/void signatures
func rewriteReturns(filename string, source []byte, mode fgoflags.Mode, warnings *[]string) ([]byte, error) {
	tokens, positions, err := scanTokens(filename, source)
	if err != nil {
		return nil, err
	}
	edits := make([]Edit, 0)
	functions := make(map[int]functionBodyInfo)
	for index := 0; index < len(tokens); index++ {
		if tokens[index].tok != token.FUNC {
			continue
		}
		_, paramsClose, ok := functionParamList(tokens, index)
		if !ok {
			continue
		}
		info := functionBodyInfo{}
		if open, closeIndex := findFunctionBodyRange(tokens, paramsClose+1); open >= 0 {
			info.open = open
			info.close = closeIndex
		}
		resultStart := paramsClose + 1
		if resultStart < len(tokens) && tokens[resultStart].tok == token.IDENT {
			switch tokens[resultStart].lit {
			case "returns":
				hasFgo, hasThrows, ordinary, namedResults, errorName := fgoReturnClauseInfo(source, tokens, positions, resultStart)
				if hasFgo {
					info.hasFgo = true
					info.hasThrows = hasThrows
					info.ordinary = ordinary
					info.namedResults = namedResults
					info.errorName = errorName
				}
				end, err := rewriteReturnsClause(filename, source, tokens, positions, resultStart, &edits)
				if err != nil {
					return nil, err
				}
				if end > index {
					index = end
				}
			case "throwable", "throws":
				name, end, err := throwableName(tokens, positions, resultStart)
				if err != nil {
					return nil, err
				}
				text := "error"
				if name != "" {
					text = "(" + name + " error)"
				}
				edits = append(edits, replaceToken(positions, tokens[resultStart], []byte(text)))
				if name != "" {
					edits = append(edits, blankToken(positions, tokens[end]))
				}
				info.hasFgo = true
				info.hasThrows = true
				info.namedResults = name != ""
				info.errorName = name
				index = end
			case "void":
				info.hasFgo = true
				if resultStart+1 < len(tokens) && tokens[resultStart+1].tok == token.IDENT && isThrowsKeyword(tokens[resultStart+1].lit) {
					name, end, err := throwableName(tokens, positions, resultStart+1)
					if err != nil {
						return nil, err
					}
					text := "error"
					if name != "" {
						text = "(" + name + " error)"
					}
					edits = append(edits,
						replaceToken(positions, tokens[resultStart], []byte(text)),
						blankToken(positions, tokens[resultStart+1]),
					)
					if name != "" {
						edits = append(edits, blankToken(positions, tokens[end]))
					}
					info.hasFgo = true
					info.hasThrows = true
					info.namedResults = name != ""
					info.errorName = name
					index = end
				} else {
					edits = append(edits, blankToken(positions, tokens[resultStart]))
					index = resultStart
				}
			}
		}
		if info.open >= 0 && info.close >= 0 {
			if existing, exists := functions[info.open]; exists {
				if !existing.hasThrows && info.hasThrows {
					functions[info.open] = info
				}
			} else {
				functions[info.open] = info
			}
		}
	}
	returnEdits, err := rewriteFgoReturnStatements(filename, tokens, positions, functions, mode, warnings)
	if err != nil {
		return nil, err
	}
	edits = append(edits, returnEdits...)
	edits = append(edits, rewriteImplicitReturns(filename, tokens, positions, functions, mode, warnings)...)
	fromEdits, err := rewriteReturnFromMarkers(filename, tokens, positions)
	if err != nil {
		return nil, err
	}
	edits = append(edits, fromEdits...)
	return applyEdits(source, edits), nil
}

/// Agent:::rewriteReturnFromMarkers strip the from marker in return from statements
func rewriteReturnFromMarkers(filename string, tokens []tokenInfo, positions tokenPositions) ([]Edit, error) {
	edits := make([]Edit, 0)
	for index, current := range tokens {
		if current.tok != token.RETURN {
			continue
		}
		if index+1 >= len(tokens) || tokens[index+1].tok != token.IDENT || tokens[index+1].lit != "from" {
			continue
		}
		next := index + 2
		if next >= len(tokens) || tokens[next].tok == token.SEMICOLON || tokens[next].tok == token.RBRACE || tokens[next].tok == token.EOF {
			return nil, positions.errorAt(tokens[index+1].pos, "return from requires an expression")
		}
		edits = append(edits, blankToken(positions, tokens[index+1]))
	}
	return edits, nil
}

/// Agent:::functionBodyInfo records a function body range and throws arity
type functionBodyInfo struct {
	open         int
	close        int
	hasFgo       bool
	hasThrows    bool
	ordinary     int
	namedResults bool
	errorName    string
}

/// Agent:::findFunctionBodyRange locate a function body and its closing brace
func findFunctionBodyRange(tokens []tokenInfo, start int) (int, int) {
	open := findFunctionBodyOpen(tokens, start)
	if open < 0 {
		return -1, -1
	}
	closeIndex := matchDelimiter(tokens, open, token.LBRACE, token.RBRACE)
	if closeIndex < 0 {
		return -1, -1
	}
	return open, closeIndex
}

/// Agent:::findFunctionBodyOpen find the opening brace of a function body
func findFunctionBodyOpen(tokens []tokenInfo, start int) int {
	depth := 0
	for index := start; index < len(tokens); index++ {
		switch tokens[index].tok {
		case token.LPAREN, token.LBRACK:
			depth++
		case token.RPAREN, token.RBRACK:
			if depth == 0 {
				return -1
			}
			depth--
		case token.LBRACE:
			if depth == 0 {
				previous := previousSignificantToken(tokens, index)
				if previous >= start && (tokens[previous].tok == token.STRUCT || tokens[previous].tok == token.INTERFACE) {
					depth++
					continue
				}
				return index
			}
			depth++
		case token.RBRACE:
			if depth == 0 {
				return -1
			}
			depth--
		case token.SEMICOLON:
			if depth == 0 {
				return -1
			}
		case token.EOF:
			return -1
		}
	}
	return -1
}

/// Agent:::fgoReturnClauseInfo inspect an FGO result clause count and throws flag
func fgoReturnClauseInfo(source []byte, tokens []tokenInfo, positions tokenPositions, resultStart int) (bool, bool, int, bool, string) {
	payload := resultStart + 1
	if payload >= len(tokens) || tokens[payload].tok == token.SEMICOLON || tokens[payload].tok == token.LBRACE || tokens[payload].tok == token.EOF {
		return true, false, 0, false, ""
	}
	if tokens[payload].tok == token.IDENT {
		switch tokens[payload].lit {
		case "throwable", "throws":
			name, _, _ := throwableName(tokens, positions, payload)
			return true, true, 0, name != "", name
		case "void":
			if payload+1 < len(tokens) && tokens[payload+1].tok == token.IDENT && isThrowsKeyword(tokens[payload+1].lit) {
				name, _, _ := throwableName(tokens, positions, payload+1)
				return true, true, 0, name != "", name
			}
			return true, false, 0, false, ""
		}
	}
	if tokens[payload].tok == token.LPAREN {
		closeIndex := matchDelimiter(tokens, payload, token.LPAREN, token.RPAREN)
		if closeIndex < 0 {
			return true, false, 0, false, ""
		}
		after := closeIndex + 1
		hasThrows := after < len(tokens) && tokens[after].tok == token.IDENT && isThrowsKeyword(tokens[after].lit)
		errorName := ""
		if hasThrows {
			name, _, _ := throwableName(tokens, positions, after)
			errorName = name
		}
		openOffset := positions.offset(tokens[payload].pos)
		closeOffset := positions.offset(tokens[closeIndex].pos)
		raw := string(source[openOffset+1 : closeOffset])
		_, _, _, count, err := analyzeReturnList(raw, true)
		if err != nil {
			return true, hasThrows, 0, false, ""
		}
		return true, hasThrows, count, hasThrows && errorName != "", errorName
	}
	_, throwableIndex, sawType, _, message := scanSingleReturnType(tokens, payload)
	if message != "" {
		return true, false, 0, false, ""
	}
	hasThrows := throwableIndex >= 0
	errorName := ""
	if hasThrows {
		name, _, _ := throwableName(tokens, positions, throwableIndex)
		errorName = name
	}
	if sawType {
		return true, hasThrows, 1, hasThrows && errorName != "", errorName
	}
	return true, hasThrows, 0, hasThrows && errorName != "", errorName
}

/// Agent:::rewriteImplicitReturns append naked return to named throws functions
func rewriteImplicitReturns(filename string, tokens []tokenInfo, positions tokenPositions, functions map[int]functionBodyInfo, mode fgoflags.Mode, warnings *[]string) []Edit {
	edits := make([]Edit, 0)
	for _, info := range functions {
		if !info.hasThrows || !info.namedResults || info.open < 0 || info.close < 0 {
			continue
		}
		if bodyEndsWithReturn(tokens, info.open, info.close) {
			continue
		}
		position := positions.offset(tokens[info.close].pos)
		if mode == fgoflags.ModeLearner && warnings != nil {
			location := positions.fset.Position(tokens[info.close].pos)
			*warnings = append(*warnings, fmt.Sprintf("%s:%d:%d: learner mode: Go requires an explicit return; FGO inserts a naked return", filename, location.Line, location.Column))
		}
		edits = append(edits, Edit{Start: position, End: position, Replace: []byte("return ")})
	}
	return edits
}

/// Agent:::bodyEndsWithReturn report whether the last top-level statement returns
func bodyEndsWithReturn(tokens []tokenInfo, open, closeIndex int) bool {
	depth := 0
	statementStart := true
	lastStatementToken := token.ILLEGAL
	for index := open + 1; index < closeIndex; index++ {
		current := tokens[index]
		if depth == 0 {
			if current.tok == token.SEMICOLON {
				statementStart = true
				continue
			}
			if statementStart {
				lastStatementToken = current.tok
				statementStart = false
			}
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
	return lastStatementToken == token.RETURN
}

/// Agent:::rewriteFgoReturnStatements normalize FGO return statements and append nil
func rewriteFgoReturnStatements(filename string, tokens []tokenInfo, positions tokenPositions, functions map[int]functionBodyInfo, mode fgoflags.Mode, warnings *[]string) ([]Edit, error) {
	edits := make([]Edit, 0)
	for index, current := range tokens {
		if current.tok != token.RETURN {
			continue
		}
		var innermost *functionBodyInfo
		for _, info := range functions {
			if info.open >= index || info.close <= index {
				continue
			}
			if innermost == nil || info.close-info.open < innermost.close-innermost.open {
				copyInfo := info
				innermost = &copyInfo
			}
		}
		if innermost == nil || !innermost.hasFgo {
			continue
		}
		if index+1 < len(tokens) && tokens[index+1].tok == token.IDENT && tokens[index+1].lit == "from" {
			continue
		}
		end := returnStatementEnd(tokens, index+1)
		if end <= index+1 {
			continue
		}
		expressionCount := 0
		hasExpression := false
		depth := 0
		for cursor := index + 1; cursor < end; cursor++ {
			tok := tokens[cursor].tok
			if tok == token.SEMICOLON {
				continue
			}
			if tok == token.COMMA && depth == 0 {
				expressionCount++
				continue
			}
			switch tok {
			case token.LPAREN, token.LBRACK, token.LBRACE:
				depth++
			case token.RPAREN, token.RBRACK, token.RBRACE:
				if depth > 0 {
					depth--
				}
			}
			hasExpression = true
		}
		if !hasExpression {
			continue
		}
		expressionCount++
		if innermost.hasThrows {
			if innermost.ordinary > 0 {
				switch expressionCount {
				case innermost.ordinary:
					last := end - 1
					for last > index && tokens[last].tok == token.SEMICOLON {
						last--
					}
					if last <= index {
						continue
					}
					appended := "nil"
					if innermost.errorName != "" {
						appended = innermost.errorName
					}
					if mode == fgoflags.ModeLearner && warnings != nil {
						location := positions.fset.Position(current.pos)
						*warnings = append(*warnings, fmt.Sprintf("%s:%d:%d: learner mode: Go requires every return value; FGO appends %s for the omitted error result", filename, location.Line, location.Column, appended))
					}
					insert := positions.offset(tokens[last].pos) + tokenWidth(tokens[last])
					edits = append(edits, Edit{Start: insert, End: insert, Replace: []byte(", " + appended)})
				case innermost.ordinary + 1:
					// explicit error value supplied
				default:
					return nil, positions.errorAt(current.pos, fmt.Sprintf("throws return must provide %d ordinary value(s), %d values including error, or use return from for multi-value passthrough", innermost.ordinary, innermost.ordinary+1))
				}
			} else if expressionCount != 1 {
				return nil, positions.errorAt(current.pos, "throws return must provide exactly one error value or use return from for multi-value passthrough")
			}
		} else if innermost.ordinary > 1 && expressionCount == 1 {
			return nil, positions.errorAt(current.pos, "multi-value return passthrough requires return from <expression>")
		}
	}
	return edits, nil
}

/// Agent:::returnStatementEnd find the end token of a return statement
func returnStatementEnd(tokens []tokenInfo, start int) int {
	depth := 0
	for index := start; index < len(tokens); index++ {
		switch tokens[index].tok {
		case token.LPAREN, token.LBRACK, token.LBRACE:
			depth++
		case token.RPAREN, token.RBRACK:
			if depth > 0 {
				depth--
			}
		case token.RBRACE:
			if depth == 0 {
				return index
			}
			depth--
		case token.SEMICOLON:
			if depth == 0 {
				return index
			}
		case token.EOF:
			return index
		}
	}
	return len(tokens) - 1
}

/// Agent:::rewriteReturnsClause handle one returns clause
func rewriteReturnsClause(filename string, source []byte, tokens []tokenInfo, positions tokenPositions, returnsIndex int, edits *[]Edit) (int, error) {
	*edits = append(*edits, blankToken(positions, tokens[returnsIndex]))
	payload := returnsIndex + 1
	if payload >= len(tokens) || tokens[payload].tok == token.SEMICOLON || tokens[payload].tok == token.LBRACE || tokens[payload].tok == token.EOF {
		return returnsIndex, nil
	}
	if tokens[payload].tok == token.IDENT {
		switch tokens[payload].lit {
		case "throwable", "throws":
			name, end, err := throwableName(tokens, positions, payload)
			if err != nil {
				return 0, err
			}
			text := "error"
			if name != "" {
				text = "(" + name + " error)"
			}
			*edits = append(*edits, replaceToken(positions, tokens[payload], []byte(text)))
			if name != "" {
				*edits = append(*edits, blankToken(positions, tokens[end]))
			}
			return end, nil
		case "void":
			if payload+1 < len(tokens) && tokens[payload+1].tok == token.IDENT && isThrowsKeyword(tokens[payload+1].lit) {
				name, end, err := throwableName(tokens, positions, payload+1)
				if err != nil {
					return 0, err
				}
				text := "error"
				if name != "" {
					text = "(" + name + " error)"
				}
				*edits = append(*edits,
					replaceToken(positions, tokens[payload], []byte(text)),
					blankToken(positions, tokens[payload+1]),
				)
				if name != "" {
					*edits = append(*edits, blankToken(positions, tokens[end]))
				}
				return end, nil
			}
			*edits = append(*edits, blankToken(positions, tokens[payload]))
			return payload, nil
		}
	}

	if tokens[payload].tok == token.LPAREN {
		closeIndex := matchDelimiter(tokens, payload, token.LPAREN, token.RPAREN)
		if closeIndex < 0 {
			return 0, positions.errorAt(tokens[payload].pos, "unterminated returns type list")
		}
		after := closeIndex + 1
		throwableIndex := -1
		errorName := ""
		end := closeIndex
		if after < len(tokens) && tokens[after].tok == token.IDENT && isThrowsKeyword(tokens[after].lit) {
			throwableIndex = after
			var err error
			errorName, end, err = throwableName(tokens, positions, after)
			if err != nil {
				return 0, err
			}
		}
		if throwableIndex >= 0 {
			*edits = append(*edits, blankToken(positions, tokens[throwableIndex]))
			if errorName != "" {
				*edits = append(*edits, blankToken(positions, tokens[end]))
			}
			openOffset := positions.offset(tokens[payload].pos)
			closeOffset := positions.offset(tokens[closeIndex].pos)
			raw := string(source[openOffset+1 : closeOffset])
			named, empty, resultNames, _, err := analyzeReturnList(raw, true)
			if err != nil {
				return 0, positions.errorAt(tokens[payload].pos, "invalid return type list: "+err.Error())
			}
			if errorName != "" {
				for _, existing := range resultNames {
					if existing == errorName {
						return 0, positions.errorAt(tokens[end].pos, fmt.Sprintf("named throwable %q conflicts with an existing result name", errorName))
					}
				}
			}
			if empty {
				text := "error"
				if errorName != "" {
					text = errorName + " error"
				}
				insert := openOffset + 1
				*edits = append(*edits, Edit{Start: insert, End: insert, Replace: []byte(text)})
			} else {
				if !named && errorName != "" {
					anonymousResultEdits(tokens, positions, payload, closeIndex, errorName, edits)
				}
				text := "error"
				if named {
					if errorName != "" {
						text = errorName + " error"
					} else {
						text = "_ error"
					}
				} else if errorName != "" {
					text = errorName + " error"
				}
				last := lastSignificantToken(tokens, payload+1, closeIndex)
				trailingComma := last >= 0 && tokens[last].tok == token.COMMA
				insertText := text
				if !trailingComma {
					insertText = ", " + text
				}
				insert := closeOffset
				*edits = append(*edits, Edit{Start: insert, End: insert, Replace: []byte(insertText)})
			}
			return end, nil
		}
		return closeIndex, nil
	}

	stop, throwableIndex, sawType, badIndex, message := scanSingleReturnType(tokens, payload)
	if message != "" {
		return 0, positions.errorAt(tokens[badIndex].pos, message)
	}
	if throwableIndex >= 0 {
		errorName, end, err := throwableName(tokens, positions, throwableIndex)
		if err != nil {
			return 0, err
		}
		if sawType {
			open := positions.offset(tokens[payload].pos)
			openText := "("
			if errorName != "" {
				counter := 1
				openText = "(" + nextAnonymousReturnName(errorName, &counter) + " "
			}
			throwableStart := positions.offset(tokens[throwableIndex].pos)
			closeAt := throwableStart
			for closeAt > 0 && (source[closeAt-1] == ' ' || source[closeAt-1] == '\t') {
				closeAt--
			}
			closeText := ", error)"
			if errorName != "" {
				closeText = ", " + errorName + " error)"
			}
			*edits = append(*edits,
				Edit{Start: open, End: open, Replace: []byte(openText)},
				Edit{Start: closeAt, End: closeAt, Replace: []byte(closeText)},
				blankToken(positions, tokens[throwableIndex]),
			)
			if errorName != "" {
				*edits = append(*edits, blankToken(positions, tokens[end]))
			}
		} else {
			text := "error"
			if errorName != "" {
				text = "(" + errorName + " error)"
			}
			*edits = append(*edits, replaceToken(positions, tokens[throwableIndex], []byte(text)))
			if errorName != "" {
				*edits = append(*edits, blankToken(positions, tokens[end]))
			}
		}
		return end, nil
	}
	if !sawType {
		return returnsIndex, nil
	}
	return stop, nil
}

/// Agent:::functionParamList find the parameter list close for a func token
func functionParamList(tokens []tokenInfo, funcIndex int) (int, int, bool) {
	next := funcIndex + 1
	if next >= len(tokens) {
		return 0, 0, false
	}
	if tokens[next].tok == token.LPAREN {
		firstClose := matchDelimiter(tokens, next, token.LPAREN, token.RPAREN)
		if firstClose < 0 {
			return 0, 0, false
		}
		after := firstClose + 1
		if after+1 < len(tokens) &&
			tokens[after].tok == token.IDENT && tokens[after].lit != "returns" &&
			tokens[after+1].tok == token.LPAREN {
			closeIndex := matchDelimiter(tokens, after+1, token.LPAREN, token.RPAREN)
			if closeIndex < 0 {
				return 0, 0, false
			}
			return after + 1, closeIndex, true
		}
		return next, firstClose, true
	}
	if tokens[next].tok == token.IDENT {
		position := next + 1
		if position < len(tokens) && tokens[position].tok == token.LBRACK {
			bracketClose := matchDelimiter(tokens, position, token.LBRACK, token.RBRACK)
			if bracketClose < 0 {
				return 0, 0, false
			}
			position = bracketClose + 1
		}
		if position < len(tokens) && tokens[position].tok == token.LPAREN {
			closeIndex := matchDelimiter(tokens, position, token.LPAREN, token.RPAREN)
			if closeIndex < 0 {
				return 0, 0, false
			}
			return position, closeIndex, true
		}
	}
	return 0, 0, false
}

/// Agent:::matchDelimiter find the closing token for an opening delimiter
func matchDelimiter(tokens []tokenInfo, openIndex int, openToken, closeToken token.Token) int {
	depth := 0
	for index := openIndex; index < len(tokens); index++ {
		switch tokens[index].tok {
		case openToken:
			depth++
		case closeToken:
			depth--
			if depth == 0 {
				return index
			}
		}
	}
	return -1
}

/// Agent:::analyzeReturnList report whether a Go result list is named or empty
func analyzeReturnList(raw string, parenthesized bool) (named bool, empty bool, names []string, count int, err error) {
	signature := "package p\nfunc __fgo_probe() "
	if parenthesized {
		signature += "(" + raw + ")"
	} else {
		signature += raw + "\n"
	}
	file, err := parser.ParseFile(token.NewFileSet(), "fgo_returns_probe.go", signature, 0)
	if err != nil {
		return false, false, nil, 0, err
	}
	declaration, ok := file.Decls[0].(*ast.FuncDecl)
	if !ok || declaration.Type == nil {
		return false, false, nil, 0, nil
	}
	results := declaration.Type.Results
	if results == nil || len(results.List) == 0 {
		return false, true, nil, 0, nil
	}
	for _, field := range results.List {
		if len(field.Names) == 0 {
			count++
		}
		for _, name := range field.Names {
			names = append(names, name.Name)
			count++
		}
	}
	return len(names) > 0, false, names, count, nil
}

/// Agent:::anonymousResultEdits name unnamed result types with generated names
func anonymousResultEdits(tokens []tokenInfo, positions tokenPositions, openIndex, closeIndex int, errorName string, edits *[]Edit) {
	depth := 0
	expectStart := true
	counter := 1
	for index := openIndex + 1; index < closeIndex; index++ {
		if depth == 0 {
			switch tokens[index].tok {
			case token.SEMICOLON:
				continue
			case token.COMMA:
				expectStart = true
				continue
			}
			if expectStart {
				insert := positions.offset(tokens[index].pos)
				name := nextAnonymousReturnName(errorName, &counter)
				*edits = append(*edits, Edit{Start: insert, End: insert, Replace: []byte(name + " ")})
				expectStart = false
			}
		}
		switch tokens[index].tok {
		case token.LPAREN, token.LBRACK, token.LBRACE:
			depth++
		case token.RPAREN, token.RBRACK, token.RBRACE:
			if depth > 0 {
				depth--
			}
		}
	}
}

/// Agent:::anonymousReturnName format one generated unnamed return name
func anonymousReturnName(index int) string {
	return fmt.Sprintf("___anonymous_return_value_%d", index)
}

/// Agent:::nextAnonymousReturnName allocate the next non-conflicting generated name
func nextAnonymousReturnName(errorName string, counter *int) string {
	for {
		name := anonymousReturnName(*counter)
		*counter = *counter + 1
		if name != errorName {
			return name
		}
	}
}

/// Agent:::lastSignificantToken find the last non-semicolon token before end
func lastSignificantToken(tokens []tokenInfo, start, end int) int {
	for index := end - 1; index >= start; index-- {
		if tokens[index].tok != token.SEMICOLON {
			return index
		}
	}
	return -1
}

/// Agent:::scanSingleReturnType find the end of an unparenthesized return type
func scanSingleReturnType(tokens []tokenInfo, start int) (stop, throwable int, sawType bool, badIndex int, message string) {
	depth := 0
	last := -1
	for index := start; index < len(tokens); index++ {
		switch tokens[index].tok {
		case token.LPAREN, token.LBRACK:
			last = index
			depth++
		case token.LBRACE:
			if depth == 0 {
				previous := previousSignificantToken(tokens, index)
				if previous >= 0 && (tokens[previous].tok == token.STRUCT || tokens[previous].tok == token.INTERFACE) {
					last = index
					depth++
					continue
				}
				return index, -1, last >= start, -1, ""
			}
			last = index
			depth++
		case token.RPAREN, token.RBRACK, token.RBRACE:
			if depth == 0 {
				return index, -1, last >= start, -1, ""
			}
			depth--
			last = index
		case token.SEMICOLON:
			if depth == 0 {
				return index, -1, last >= start, -1, ""
			}
			last = index
		case token.EOF:
			return index, -1, last >= start, -1, ""
		case token.COMMA:
			if depth == 0 {
				return index, -1, last >= start, index, "multiple return types must be parenthesized"
			}
			last = index
		case token.IDENT:
			if depth == 0 && isThrowsKeyword(tokens[index].lit) {
				return index, index, last >= start, -1, ""
			}
			last = index
		default:
			last = index
		}
	}
	return len(tokens) - 1, -1, last >= start, -1, ""
}

/// Agent:::previousSignificantToken find the previous non-semicolon token
func previousSignificantToken(tokens []tokenInfo, index int) int {
	for current := index - 1; current >= 0; current-- {
		if tokens[current].tok != token.SEMICOLON {
			return current
		}
	}
	return -1
}

/// Agent:::throwableName parse an optional name after throwable
func throwableName(tokens []tokenInfo, positions tokenPositions, throwableIndex int) (string, int, error) {
	next := throwableIndex + 1
	if next < len(tokens) && tokens[next].tok == token.IDENT {
		name := tokens[next].lit
		if name == "_" {
			return "", next, positions.errorAt(tokens[next].pos, "named throwable must not be _")
		}
		if name == "error" {
			return "", next, positions.errorAt(tokens[next].pos, "named throwable must use a variable name such as err or ex, not error")
		}
		return name, next, nil
	}
	return "", throwableIndex, nil
}

/// Agent:::replaceToken replace one token with text
func replaceToken(positions tokenPositions, tokenInfo tokenInfo, text []byte) Edit {
	start := positions.offset(tokenInfo.pos)
	return Edit{Start: start, End: start + tokenWidth(tokenInfo), Replace: text}
}

/// Agent:::blankToken replace one token with spaces
func blankToken(positions tokenPositions, tokenInfo tokenInfo) Edit {
	return replaceToken(positions, tokenInfo, bytes.Repeat([]byte{' '}, tokenWidth(tokenInfo)))
}

/// Agent:::tokenWidth compute the source width of a token
func tokenWidth(tokenInfo tokenInfo) int {
	if tokenInfo.lit != "" {
		return len(tokenInfo.lit)
	}
	return len(tokenInfo.tok.String())
}

/// Agent:::isThrowsKeyword report whether a token names the error result syntax
func isThrowsKeyword(name string) bool {
	return name == "throwable" || name == "throws"
}
