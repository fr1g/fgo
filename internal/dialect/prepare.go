package dialect

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"go/scanner"
	"go/token"
	"sort"
	"strings"

	"github.com/fr1g/fgo/internal/fgoflags"
)

var keywordAliases = map[string]string{
	"function": "func",
	"channel":  "chan",
	"alike":    "~",
}

// Edit replaces a half-open byte range in the source.
type Edit struct {
	Start   int
	End     int
	Replace []byte
}

// Block is one verbatim @`...`@ region.
type Block struct {
	Marker  string
	Content []byte
	Line    int
}

// Prepared is a parsed-ready FGO source plus verbatim blocks that must be
// restored after AST rewriting.
type Prepared struct {
	Filename string
	Source   []byte
	Blocks   []Block
	Warnings []string
}

// PrepareOptions configure preprocessing behavior.
type PrepareOptions struct {
	Resolver          ImportNameResolver
	CallResults       CallResultResolver
	CallResultTypes   CallResultTypeResolver
	TypeMethodResults TypeMethodResultResolver
	Mode              fgoflags.Mode
}

// CallResultResolver resolves a package member's result list.
type CallResultResolver func(importPath string, member string) (count int, lastIsError bool, ok bool)

// CallResultTypeResolver resolves the first named result type of a package function.
type CallResultTypeResolver func(importPath string, member string) (typeImportPath string, typeName string, pointer bool, ok bool)

// TypeMethodResultResolver resolves a named type method's result list.
type TypeMethodResultResolver func(importPath string, typeName string, method string) (count int, lastIsError bool, ok bool)

// Error is a dialect error with a source location.
type Error struct {
	File     string
	Line     int
	Column   int
	Msg      string
	LineText string
}

/// Agent:::Error render a dialect error
func (e *Error) Error() string {
	var message string
	if e.Column > 0 {
		message = fmt.Sprintf("%s:%d:%d: %s", e.File, e.Line, e.Column, e.Msg)
	} else {
		message = fmt.Sprintf("%s:%d: %s", e.File, e.Line, e.Msg)
	}
	if e.LineText != "" {
		message += "\n    " + e.LineText
	}
	return message
}

/// Agent:::Prepare rewrite FGO sugar so go/parser can read it
func Prepare(filename string, source []byte) (*Prepared, error) {
	return PrepareWithResolver(filename, source, nil)
}

/// Agent:::PrepareWithResolver prepare source with an FGO import resolver
func PrepareWithResolver(filename string, source []byte, resolver ImportNameResolver) (*Prepared, error) {
	return PrepareWithOptions(filename, source, PrepareOptions{Resolver: resolver})
}

/// Agent:::PrepareWithOptions prepare source with mode and resolver options
func PrepareWithOptions(filename string, source []byte, options PrepareOptions) (prepared *Prepared, err error) {
	defer func() {
		var dialectErr *Error
		if err != nil && errors.As(err, &dialectErr) && dialectErr.LineText == "" {
			dialectErr.LineText = sourceLineText(source, dialectErr.Line)
		}
	}()
	resolver := options.Resolver
	mode := options.Mode
	if mode == "" {
		mode = fgoflags.ModeWild
	}
	masked, blocks, err := extractVerbatim(filename, source)
	if err != nil {
		return nil, err
	}
	warnings := make([]string, 0)
	if err := checkModeSource(filename, masked, blocks, mode, &warnings); err != nil {
		return nil, err
	}
	withoutTemplates, templates, err := maskTemplateLiterals(filename, masked)
	if err != nil {
		return nil, err
	}
	withoutImportMarkers, err := stripNativeImportMarkers(filename, withoutTemplates)
	if err != nil {
		return nil, err
	}
	withConditionals, err := rewriteConditionalSyntax(filename, withoutImportMarkers)
	if err != nil {
		return nil, err
	}
	withImports, err := rewriteImportLists(filename, withConditionals, resolver)
	if err != nil {
		return nil, err
	}
	withKeywords, err := rewriteKeywords(filename, withImports)
	if err != nil {
		return nil, err
	}
	withTildes, err := normalizeTildePrefix(filename, withKeywords)
	if err != nil {
		return nil, err
	}
	withAsync, err := rewriteAsyncAndDispatch(filename, withTildes)
	if err != nil {
		return nil, err
	}
	withOut, err := rewriteOutArguments(filename, withAsync)
	if err != nil {
		return nil, err
	}
	withNull, err := rewriteNull(filename, withOut)
	if err != nil {
		return nil, err
	}
	withFrom, fromPlaceholders, err := rewriteFromInstantiation(filename, withNull)
	if err != nil {
		return nil, err
	}
	withGenerics, err := rewriteGenericParams(filename, withFrom)
	if err != nil {
		return nil, err
	}
	withTypeFroms, err := rewriteTypeFromDefinitions(filename, withGenerics)
	if err != nil {
		return nil, err
	}
	withSignatures, err := rewriteSignatures(filename, withTypeFroms)
	if err != nil {
		return nil, err
	}
	withInterfaces, err := rewriteInterfaceMethods(filename, withSignatures)
	if err != nil {
		return nil, err
	}
	withStructs, err := rewriteStructFields(filename, withInterfaces)
	if err != nil {
		return nil, err
	}
	withReturnTypes, err := rewriteReturnTypes(filename, withStructs)
	if err != nil {
		return nil, err
	}
	withReturns, err := rewriteReturns(filename, withReturnTypes, mode, &warnings)
	if err != nil {
		return nil, err
	}
	withoutLet, catches, err := rewriteLet(filename, withReturns)
	if err != nil {
		return nil, err
	}
	withTyped, err := rewriteTypedDeclarations(filename, withoutLet)
	if err != nil {
		return nil, err
	}
	withDestructure, err := rewriteDestructuring(filename, withTyped)
	if err != nil {
		return nil, err
	}
	withControls, err := normalizeControlHeaders(filename, withDestructure)
	if err != nil {
		return nil, err
	}
	withExpressions, err := normalizeExpressions(filename, withControls)
	if err != nil {
		return nil, err
	}
	withTypeExprs, err := rewriteTypeExpressions(filename, withExpressions)
	if err != nil {
		return nil, err
	}
	withNewCalls, err := rewriteClassNewCalls(filename, withTypeExprs)
	if err != nil {
		return nil, err
	}
	withClasses, err := rewriteClasses(filename, withNewCalls, mode, &warnings)
	if err != nil {
		return nil, err
	}
	withoutCatch, err := resolveCatches(filename, withClasses, catches, resolver, options.CallResults, options.CallResultTypes, options.TypeMethodResults)
	if err != nil {
		return nil, err
	}
	withFromRestored, err := restoreFromInstantiations(filename, withoutCatch, fromPlaceholders)
	if err != nil {
		return nil, err
	}
	withoutCatch = withFromRestored
	withoutCatch, err = expandTemplateLiterals(filename, withoutCatch, templates, mode, &warnings)
	if err != nil {
		return nil, err
	}
	if countLines(source) != countLines(withoutCatch) {
		return nil, &Error{File: filename, Msg: "internal error: preprocessing changed the line count"}
	}
	return &Prepared{Filename: filename, Source: withoutCatch, Blocks: blocks, Warnings: warnings}, nil
}

/// Agent:::Restore replace verbatim markers with their original content
func (p *Prepared) Restore(generated []byte) ([]byte, error) {
	result := generated
	for _, block := range p.Blocks {
		index := bytes.Index(result, []byte(block.Marker))
		if index < 0 {
			return nil, fmt.Errorf("%s: internal error: verbatim marker was lost", p.Filename)
		}
		var next bytes.Buffer
		next.Write(result[:index])
		next.Write(block.Content)
		next.Write(result[index+len(block.Marker):])
		result = next.Bytes()
	}
	return result, nil
}

/// Agent:::extractVerbatim mask every @`...`@ block with a unique comment
func extractVerbatim(filename string, source []byte) ([]byte, []Block, error) {
	var out bytes.Buffer
	blocks := make([]Block, 0)
	nonce := markerNonce()
	line := 1
	for index := 0; index < len(source); {
		switch source[index] {
		case '\n':
			out.WriteByte(source[index])
			line++
			index++
			continue
		case '/':
			if index+1 < len(source) && source[index+1] == '/' {
				end := index + 2
				for end < len(source) && source[end] != '\n' {
					end++
				}
				out.Write(source[index:end])
				index = end
				continue
			}
			if index+1 < len(source) && source[index+1] == '*' {
				end := index + 2
				for end+1 < len(source) && !(source[end] == '*' && source[end+1] == '/') {
					if source[end] == '\n' {
						line++
					}
					end++
				}
				if end+1 >= len(source) {
					return nil, nil, &Error{File: filename, Line: line, Msg: "unterminated block comment"}
				}
				out.Write(source[index : end+2])
				index = end + 2
				continue
			}
		case '"', '\'':
			end, err := scanQuoted(source, index)
			if err != nil {
				return nil, nil, &Error{File: filename, Line: line, Msg: err.Error()}
			}
			out.Write(source[index:end])
			line += bytes.Count(source[index:end], []byte{'\n'})
			index = end
			continue
		case '`':
			end := index + 1
			for end < len(source) && source[end] != '`' {
				end++
			}
			if end >= len(source) {
				return nil, nil, &Error{File: filename, Line: line, Msg: "unterminated raw string"}
			}
			out.Write(source[index : end+1])
			line += bytes.Count(source[index:end+1], []byte{'\n'})
			index = end + 1
			continue
		case '@':
			if index+1 < len(source) && source[index+1] == '`' {
				contentStart := index + 2
				closeIndex := bytes.Index(source[contentStart:], []byte("`@"))
				if closeIndex < 0 {
					return nil, nil, &Error{File: filename, Line: line, Msg: "unterminated verbatim block"}
				}
				closeIndex += contentStart
				span := source[index : closeIndex+2]
				marker := fmt.Sprintf("/*__FGO_RAW_%s_%d__", nonce, len(blocks))
				marker += string(bytes.Repeat([]byte{'\n'}, bytes.Count(span, []byte{'\n'})))
				marker += "*/"
				for bytes.Contains(source, []byte(marker)) {
					marker = fmt.Sprintf("/*__FGO_RAW_%s_%d_X__", nonce, len(blocks))
					marker += string(bytes.Repeat([]byte{'\n'}, bytes.Count(span, []byte{'\n'})))
					marker += "*/"
					nonce = markerNonce()
				}
				blocks = append(blocks, Block{
					Marker:  marker,
					Content: append([]byte(nil), source[contentStart:closeIndex]...),
					Line:    line,
				})
				out.WriteString(marker)
				line += bytes.Count(span, []byte{'\n'})
				index = closeIndex + 2
				continue
			}
		}
		out.WriteByte(source[index])
		if source[index] == '\n' {
			line++
		}
		index++
	}
	return out.Bytes(), blocks, nil
}

/// Agent:::scanQuoted find the end of an interpreted string or rune literal
func scanQuoted(source []byte, start int) (int, error) {
	quote := source[start]
	index := start + 1
	for index < len(source) {
		switch source[index] {
		case '\\':
			index += 2
			continue
		case quote:
			return index + 1, nil
		case '\n':
			return 0, fmt.Errorf("unterminated quoted literal")
		}
		index++
	}
	return 0, fmt.Errorf("unterminated quoted literal")
}

// catchPlaceholder is a catch header that has been replaced by an if marker.
type catchPlaceholder struct {
	Marker     string
	Binding    string
	ErrorName  string
	Expression string
	Line       int
}

// catchExpressionHeader describes catch <expression> as <error> { ... }.
type catchExpressionHeader struct {
	ExprStart  int
	ExprEnd    int
	ErrorIndex int
	BraceIndex int
}

/// Agent:::parseCatchExpressionHeader parse catch <expression> as <error> {
func parseCatchExpressionHeader(tokens []tokenInfo, positions tokenPositions, catchIndex int) (catchExpressionHeader, bool, error) {
	header := catchExpressionHeader{}
	depth := 0
	for index := catchIndex + 1; index < len(tokens); index++ {
		current := tokens[index]
		if current.tok == token.EOF {
			break
		}
		if depth == 0 && current.tok == token.IDENT && current.lit == "as" {
			if index+1 < len(tokens) && tokens[index+1].tok == token.IDENT {
				errorIndex := index + 1
				braceIndex := errorIndex + 1
				if braceIndex < len(tokens) && tokens[braceIndex].tok == token.LBRACE {
					if index-1 < catchIndex+1 {
						return header, false, positions.errorAt(tokens[catchIndex].pos, "catch expression is required before as")
					}
					startLine := positions.fset.Position(tokens[catchIndex].pos).Line
					braceLine := positions.fset.Position(tokens[braceIndex].pos).Line
					if startLine != braceLine {
						return header, false, positions.errorAt(tokens[catchIndex].pos, "catch header must be on one line")
					}
					header.ExprStart = catchIndex + 1
					header.ExprEnd = index - 1
					header.ErrorIndex = errorIndex
					header.BraceIndex = braceIndex
					return header, true, nil
				}
				if braceIndex < len(tokens) && tokens[braceIndex].tok == token.SEMICOLON &&
					braceIndex+1 < len(tokens) && tokens[braceIndex+1].tok == token.LBRACE {
					return header, false, positions.errorAt(tokens[catchIndex].pos, "catch header must be on one line")
				}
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
	return header, false, nil
}

/// Agent:::rewriteLet reject :=, turn let into :=, and mark catch headers
func rewriteLet(filename string, source []byte) ([]byte, []catchPlaceholder, error) {
	tokens, positions, err := scanTokens(filename, source)
	if err != nil {
		return nil, nil, err
	}
	for _, tokenInfo := range tokens {
		if tokenInfo.tok == token.DEFINE {
			return nil, nil, positions.errorAt(tokenInfo.pos, "FGO does not support :=; use let instead")
		}
	}
	edits := make([]Edit, 0)
	catches := make([]catchPlaceholder, 0)
	nonce := markerNonce()
	for index := 0; index < len(tokens); index++ {
		if tokens[index].tok == token.IDENT && tokens[index].lit == "catch" {
			if index > 0 && tokens[index-1].tok == token.PERIOD {
				continue
			}
			if index+4 < len(tokens) &&
				tokens[index+1].tok == token.IDENT &&
				tokens[index+2].tok == token.IDENT && tokens[index+2].lit == "as" &&
				tokens[index+3].tok == token.IDENT {
				braceIndex := index + 4
				if tokens[braceIndex].tok == token.SEMICOLON && braceIndex+1 < len(tokens) && tokens[braceIndex+1].tok == token.LBRACE {
					return nil, nil, positions.errorAt(tokens[index].pos, "catch header must be on one line")
				}
				if tokens[braceIndex].tok != token.LBRACE {
					continue
				}
				binding := tokens[index+1].lit
				errorName := tokens[index+3].lit
				startLine := positions.fset.Position(tokens[index].pos).Line
				braceLine := positions.fset.Position(tokens[braceIndex].pos).Line
				if startLine != braceLine {
					return nil, nil, positions.errorAt(tokens[index].pos, "catch header must be on one line")
				}
				if errorName == "_" {
					return nil, nil, positions.errorAt(tokens[index+3].pos, "catch error variable must not be blank")
				}
				if errorName == "let" || errorName == "catch" {
					return nil, nil, positions.errorAt(tokens[index+3].pos, "catch error variable must not use an FGO reserved word")
				}
				if binding == errorName {
					return nil, nil, positions.errorAt(tokens[index+3].pos, "catch error variable must differ from the bound value")
				}
				marker := fmt.Sprintf("__fgo_catch_%s_%d", nonce, len(catches))
				for bytes.Contains(source, []byte(marker)) {
					nonce = markerNonce()
					marker = fmt.Sprintf("__fgo_catch_%s_%d", nonce, len(catches))
				}
				start := positions.offset(tokens[index].pos)
				end := positions.offset(tokens[braceIndex].pos) + 1
				edits = append(edits, Edit{Start: start, End: end, Replace: []byte("if " + marker + " {")})
				catches = append(catches, catchPlaceholder{
					Marker:    marker,
					Binding:   binding,
					ErrorName: errorName,
					Line:      startLine,
				})
				index = braceIndex
				continue
			}
			header, ok, err := parseCatchExpressionHeader(tokens, positions, index)
			if err != nil {
				return nil, nil, err
			}
			if ok {
				errorName := tokens[header.ErrorIndex].lit
				if errorName == "_" {
					return nil, nil, positions.errorAt(tokens[header.ErrorIndex].pos, "catch error variable must not be blank")
				}
				if errorName == "let" || errorName == "catch" {
					return nil, nil, positions.errorAt(tokens[header.ErrorIndex].pos, "catch error variable must not use an FGO reserved word")
				}
				exprStart := positions.offset(tokens[header.ExprStart].pos)
				last := tokens[header.ExprEnd]
				exprEnd := positions.offset(last.pos) + tokenWidth(last)
				exprText := string(source[exprStart:exprEnd])
				start := positions.offset(tokens[index].pos)
				end := positions.offset(tokens[header.BraceIndex].pos) + 1
				marker := fmt.Sprintf("__fgo_catch_%s_%d", nonce, len(catches))
				for bytes.Contains(source, []byte(marker)) {
					nonce = markerNonce()
					marker = fmt.Sprintf("__fgo_catch_%s_%d", nonce, len(catches))
				}
				edits = append(edits, Edit{Start: start, End: end, Replace: []byte("if " + marker + " {")})
				catches = append(catches, catchPlaceholder{
					Marker:     marker,
					ErrorName:  errorName,
					Expression: exprText,
					Line:       positions.fset.Position(tokens[index].pos).Line,
				})
				index = header.BraceIndex
				continue
			}
		}
		if tokens[index].tok != token.IDENT || tokens[index].lit != "let" {
			continue
		}
		if index > 0 && tokens[index-1].tok == token.PERIOD {
			return nil, nil, positions.errorAt(tokens[index].pos, "let is a reserved word and cannot be used as a selector")
		}
		if index+1 < len(tokens) && tokens[index+1].tok == token.LBRACK {
			continue
		}
		assignment := -1
		expectName := true
		seenName := false
		for next := index + 1; next < len(tokens); next++ {
			current := tokens[next]
			switch {
			case current.tok == token.IDENT:
				if !expectName {
					return nil, nil, positions.errorAt(current.pos, "let expects a comma or '=' after a variable name")
				}
				expectName = false
				seenName = true
			case current.tok == token.COMMA:
				if expectName {
					return nil, nil, positions.errorAt(current.pos, "let has an empty or misplaced comma in its variable list")
				}
				expectName = true
			case current.tok == token.ASSIGN:
				if expectName || !seenName {
					return nil, nil, positions.errorAt(current.pos, "let requires at least one variable before '='")
				}
				assignment = next
			case current.tok == token.SEMICOLON || current.tok == token.EOF:
				return nil, nil, positions.errorAt(tokens[index].pos, "let statement must contain '='")
			default:
				if assignment < 0 {
					return nil, nil, positions.errorAt(current.pos, "let only supports a variable list before '='")
				}
			}
			if assignment >= 0 {
				break
			}
		}
		if assignment < 0 {
			return nil, nil, positions.errorAt(tokens[index].pos, "let statement must contain '='")
		}
		letStart := positions.offset(tokens[index].pos)
		assignStart := positions.offset(tokens[assignment].pos)
		letEnd := letStart + len("let")
		if letEnd < len(source) && (source[letEnd] == ' ' || source[letEnd] == '\t') {
			letEnd++
		}
		edits = append(edits,
			Edit{Start: letStart, End: letEnd, Replace: nil},
			Edit{Start: assignStart, End: assignStart + 1, Replace: []byte(":=")},
		)
	}
	return applyEdits(source, edits), catches, nil
}

/// Agent:::rewriteKeywords replace long keyword spellings with Go keywords
func rewriteKeywords(filename string, source []byte) ([]byte, error) {
	tokens, positions, err := scanTokens(filename, source)
	if err != nil {
		return nil, err
	}
	edits := make([]Edit, 0)
	for _, tokenInfo := range tokens {
		if tokenInfo.tok != token.IDENT {
			continue
		}
		replacement, ok := keywordAliases[tokenInfo.lit]
		if !ok {
			continue
		}
		start := positions.offset(tokenInfo.pos)
		edits = append(edits, Edit{Start: start, End: start + len(tokenInfo.lit), Replace: []byte(replacement)})
	}
	return applyEdits(source, edits), nil
}

// tokenInfo is a scanned token with its literal text.
type tokenInfo struct {
	pos token.Pos
	tok token.Token
	lit string
}

// tokenPositions maps token.Pos back to byte offsets and locations.
type tokenPositions struct {
	file *token.File
	fset *token.FileSet
}

/// Agent:::offset convert token.Pos to a byte offset
func (p tokenPositions) offset(pos token.Pos) int {
	return p.file.Offset(pos)
}

/// Agent:::errorAt build a dialect error at a token position
func (p tokenPositions) errorAt(pos token.Pos, message string) error {
	location := p.fset.Position(pos)
	return &Error{File: location.Filename, Line: location.Line, Column: location.Column, Msg: message}
}

/// Agent:::scanTokens scan source and collect errors as dialect errors
func scanTokens(filename string, source []byte) ([]tokenInfo, tokenPositions, error) {
	fset := token.NewFileSet()
	file := fset.AddFile(filename, -1, len(source))
	var scanErrors []error
	handler := func(pos token.Position, message string) {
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

/// Agent:::applyEdits apply non-overlapping edits from the end backwards
func applyEdits(source []byte, edits []Edit) []byte {
	if len(edits) == 0 {
		return source
	}
	sort.Slice(edits, func(left, right int) bool { return edits[left].Start < edits[right].Start })
	result := append([]byte(nil), source...)
	for index := len(edits) - 1; index >= 0; index-- {
		edit := edits[index]
		if edit.Start < 0 || edit.End < edit.Start || edit.End > len(result) {
			continue
		}
		next := make([]byte, 0, len(result)-(edit.End-edit.Start)+len(edit.Replace))
		next = append(next, result[:edit.Start]...)
		next = append(next, edit.Replace...)
		next = append(next, result[edit.End:]...)
		result = next
	}
	return result
}

/// Agent:::markerNonce generate a marker nonce that does not collide with source
func markerNonce() string {
	buffer := make([]byte, 8)
	if _, err := rand.Read(buffer); err != nil {
		return "fallback"
	}
	return hex.EncodeToString(buffer)
}

/// Agent:::sourceLineText return the full source line for an error
func sourceLineText(source []byte, line int) string {
	if line < 1 {
		return ""
	}
	lines := bytes.Split(source, []byte{'\n'})
	if line > len(lines) {
		return ""
	}
	return strings.TrimSuffix(string(lines[line-1]), "\r")
}

/// Agent:::countLines count newline characters
func countLines(source []byte) int {
	return bytes.Count(source, []byte{'\n'})
}
