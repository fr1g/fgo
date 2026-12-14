package dialect

import (
	"go/token"
)

/// Agent:::rewriteNull require null and reject nil in FGO source
func rewriteNull(filename string, source []byte) ([]byte, error) {
	tokens, positions, err := scanTokens(filename, source)
	if err != nil {
		return nil, err
	}
	edits := make([]Edit, 0)
	for _, current := range tokens {
		if current.tok != token.IDENT {
			continue
		}
		switch current.lit {
		case "nil":
			return nil, positions.errorAt(current.pos, "FGO uses null instead of nil")
		case "null":
			start := positions.offset(current.pos)
			edits = append(edits, Edit{Start: start, End: start + tokenWidth(current), Replace: []byte("nil")})
		}
	}
	return applyEdits(source, edits), nil
}
