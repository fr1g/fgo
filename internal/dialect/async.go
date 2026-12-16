package dialect

import "go/token"

// asyncDecl records one async function declaration in the source.
type asyncDecl struct {
	asyncIndex       int
	bodyOpen         int
	bodyClose        int
	hasDispatchBlock bool
}

/// Agent:::rewriteAsyncAndDispatch translate async signatures and dispatch statements
func rewriteAsyncAndDispatch(filename string, source []byte) ([]byte, error) {
	tokens, positions, err := scanTokens(filename, source)
	if err != nil {
		return nil, err
	}
	asyncFunctions := make([]asyncDecl, 0)
	for index := 0; index < len(tokens); index++ {
		if tokens[index].tok != token.IDENT || tokens[index].lit != "async" {
			continue
		}
		if index > 0 && tokens[index-1].tok == token.PERIOD {
			continue
		}
		if index+1 >= len(tokens) || tokens[index+1].tok != token.FUNC {
			continue
		}
		_, paramsClose, ok := functionParamList(tokens, index+1)
		if !ok {
			return nil, positions.errorAt(tokens[index].pos, "async function requires a parameter list")
		}
		bodyOpen := findFunctionBodyOpen(tokens, paramsClose+1)
		if bodyOpen < 0 {
			return nil, positions.errorAt(tokens[index].pos, "async function requires a body")
		}
		if bodyOpen != paramsClose+1 {
			return nil, positions.errorAt(tokens[paramsClose].pos, "async function cannot declare returns or throws; pass results and errors through a callback parameter")
		}
		bodyClose := matchDelimiter(tokens, bodyOpen, token.LBRACE, token.RBRACE)
		if bodyClose < 0 {
			return nil, positions.errorAt(tokens[bodyOpen].pos, "unterminated async function body")
		}
		asyncFunctions = append(asyncFunctions, asyncDecl{
			asyncIndex:       index,
			bodyOpen:         bodyOpen,
			bodyClose:        bodyClose,
			hasDispatchBlock: containsDispatchBlock(tokens, bodyOpen+1, bodyClose),
		})
	}
	edits := make([]Edit, 0)
	for _, declaration := range asyncFunctions {
		edits = append(edits, blankToken(positions, tokens[declaration.asyncIndex]))
		if declaration.hasDispatchBlock {
			continue
		}
		openOffset := positions.offset(tokens[declaration.bodyOpen].pos) + tokenWidth(tokens[declaration.bodyOpen])
		edits = append(edits, Edit{Start: openOffset, End: openOffset, Replace: []byte(" go func() {")})
		edits = append(edits, replaceToken(positions, tokens[declaration.bodyClose], []byte("}() }")))
	}
	for index := 0; index < len(tokens); index++ {
		if tokens[index].tok != token.IDENT || tokens[index].lit != "dispatch" {
			continue
		}
		if !isStatementKeywordStart(tokens, index) {
			continue
		}
		if index+1 < len(tokens) && tokens[index+1].tok == token.LPAREN {
			continue
		}
		if index+1 < len(tokens) && tokens[index+1].tok == token.LBRACE {
			closeIndex := matchDelimiter(tokens, index+1, token.LBRACE, token.RBRACE)
			if closeIndex < 0 {
				return nil, positions.errorAt(tokens[index].pos, "unterminated dispatch block")
			}
			edits = append(edits, replaceToken(positions, tokens[index], []byte("go func()")))
			edits = append(edits, replaceToken(positions, tokens[closeIndex], []byte("}()")))
			continue
		}
		edits = append(edits, replaceToken(positions, tokens[index], []byte("go")))
	}
	return applyEdits(source, edits), nil
}

/// Agent:::isStatementKeywordStart report whether an identifier starts a statement
func isStatementKeywordStart(tokens []tokenInfo, index int) bool {
	if index == 0 {
		return true
	}
	previous := tokens[index-1]
	switch previous.tok {
	case token.LBRACE, token.RBRACE, token.SEMICOLON, token.COLON:
		return true
	case token.IDENT:
		return previous.lit == "else"
	default:
		return false
	}
}

/// Agent:::containsDispatchBlock report whether a body contains dispatch { ... }
func containsDispatchBlock(tokens []tokenInfo, start, end int) bool {
	for index := start; index < end; index++ {
		if tokens[index].tok != token.IDENT || tokens[index].lit != "dispatch" {
			continue
		}
		if !isStatementKeywordStart(tokens, index) {
			continue
		}
		if index+1 < end && tokens[index+1].tok == token.LBRACE {
			return true
		}
	}
	return false
}
