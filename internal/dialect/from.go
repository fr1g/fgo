package dialect

import (
	"fmt"
	"go/token"
)

/// Agent:::rewriteFromInstantiation replace from Foo<T> with a placeholder
func rewriteFromInstantiation(filename string, source []byte) ([]byte, map[string]string, error) {
	tokens, positions, err := scanTokens(filename, source)
	if err != nil {
		return nil, nil, err
	}
	placeholders := map[string]string{}
	edits := make([]Edit, 0)
	nonce := markerNonce()
	for index := 0; index < len(tokens); index++ {
		if tokens[index].tok != token.IDENT || tokens[index].lit != "from" {
			continue
		}
		if index > 0 && tokens[index-1].tok == token.RETURN {
			continue
		}
		if index+1 >= len(tokens) {
			continue
		}
		parsed, err := parseTypeAt(source, tokens, positions, index+1)
		if err != nil {
			return nil, nil, err
		}
		sawAngle := false
		for cursor := index + 1; cursor < parsed.end; cursor++ {
			if tokens[cursor].tok == token.LSS {
				sawAngle = true
				break
			}
		}
		if !sawAngle {
			continue
		}
		start := positions.offset(tokens[index].pos)
		stop := positions.offset(tokens[parsed.end-1].pos) + tokenWidth(tokens[parsed.end-1])
		placeholder := fmt.Sprintf("__fgo_generic_%s_%d", nonce, len(placeholders))
		placeholders[placeholder] = parsed.goText
		edits = append(edits, Edit{Start: start, End: stop, Replace: []byte(placeholder)})
		index = parsed.end - 1
	}
	return applyEdits(source, edits), placeholders, nil
}

/// Agent:::restoreFromInstantiations replace generic placeholders with Go text
func restoreFromInstantiations(filename string, source []byte, placeholders map[string]string) ([]byte, error) {
	if len(placeholders) == 0 {
		return source, nil
	}
	tokens, positions, err := scanTokens(filename, source)
	if err != nil {
		return nil, err
	}
	edits := make([]Edit, 0)
	for _, current := range tokens {
		if current.tok != token.IDENT {
			continue
		}
		replacement, ok := placeholders[current.lit]
		if !ok {
			continue
		}
		start := positions.offset(current.pos)
		edits = append(edits, Edit{Start: start, End: start + tokenWidth(current), Replace: []byte(replacement)})
	}
	return applyEdits(source, edits), nil
}
