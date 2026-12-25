package dialect

import (
	"fmt"
	"go/token"

	"github.com/fr1g/fgo/internal/fgoflags"
)

/// Agent:::checkModeSource validate pure mode and collect learner warnings
func checkModeSource(filename string, masked []byte, blocks []Block, mode fgoflags.Mode, warnings *[]string) error {
	if mode == fgoflags.ModePure {
		for _, block := range blocks {
			*warnings = append(*warnings, fmt.Sprintf("%s:%d: pure mode: Go raw block is kept with a warning only; prefer FGO syntax", filename, block.Line))
		}
	}
	if mode != fgoflags.ModePure && mode != fgoflags.ModeLearner {
		return nil
	}
	tokens, positions, err := scanTemplateSource(filename, masked)
	if err != nil {
		return nil
	}
	if mode == fgoflags.ModePure {
		return validatePureTokens(filename, masked, tokens, positions)
	}
	collectLearnerWarnings(filename, tokens, positions, warnings)
	return nil
}

/// Agent:::validatePureTokens reject Go-native syntax in pure FGO mode
func validatePureTokens(filename string, masked []byte, tokens []tokenInfo, positions tokenPositions) error {
	for index := 0; index < len(tokens); index++ {
		current := tokens[index]
		switch current.tok {
		case token.IMPORT:
			if index+1 >= len(tokens) || tokens[index+1].tok != token.LBRACE {
				return positions.errorAt(current.pos, "pure mode: native Go imports are not allowed; use FGO import { Package }")
			}
			closeIndex := matchDelimiter(tokens, index+1, token.LBRACE, token.RBRACE)
			if closeIndex < 0 {
				return positions.errorAt(tokens[index+1].pos, "unterminated formal import list")
			}
			for cursor := index + 2; cursor < closeIndex; cursor++ {
				candidate := tokens[cursor]
				if candidate.tok == token.STRING || (candidate.tok == token.ILLEGAL && candidate.lit == "@") {
					return positions.errorAt(candidate.pos, "pure mode: native import paths are not allowed; import FGO package names only")
				}
			}
			index = closeIndex
		case token.FUNC:
			return positions.errorAt(current.pos, "pure mode requires the FGO keyword \"function\" instead of Go \"func\"")
		case token.CHAN:
			return positions.errorAt(current.pos, "pure mode requires the FGO keyword \"channel\" instead of Go \"chan\"")
		}
	}
	return nil
}

/// Agent:::collectLearnerWarnings explain FGO fallbacks in Go terms
func collectLearnerWarnings(filename string, tokens []tokenInfo, positions tokenPositions, warnings *[]string) {
	warn := func(pos token.Pos, message string) {
		location := positions.fset.Position(pos)
		*warnings = append(*warnings, fmt.Sprintf("%s:%d:%d: learner mode: %s", filename, location.Line, location.Column, message))
	}
	warnedQuestionLines := map[int]bool{}
	for index := 0; index < len(tokens); index++ {
		current := tokens[index]
		line := positions.fset.Position(current.pos).Line
		if current.tok == token.ILLEGAL && current.lit == "$" {
			warn(current.pos, "template strings are FGO sugar; Go raw strings do not interpolate and require explicit conversion such as fmt.Sprint")
			continue
		}
		if current.tok == token.ILLEGAL && current.lit == "?" {
			if !warnedQuestionLines[line] {
				warn(current.pos, "ternary/null-coalescing syntax is FGO sugar; Go requires explicit if statements")
				warnedQuestionLines[line] = true
			}
			continue
		}
		if current.tok == token.FUNC {
			warn(current.pos, "Go keyword func is accepted here, but FGO's formal spelling is function")
			continue
		}
		if current.tok == token.CHAN {
			warn(current.pos, "Go keyword chan is accepted here, but FGO's formal spelling is channel")
			continue
		}
		if current.tok != token.IDENT {
			continue
		}
		switch current.lit {
		case "let":
			warn(current.pos, "let is FGO sugar; Go uses := and requires at least one new variable on the left")
		case "catch":
			warn(current.pos, "catch is FGO sugar; Go requires an explicit if err != nil check")
		case "returns", "throws", "throwable":
			warn(current.pos, "returns/throws is FGO sugar; Go requires explicit result lists and error handling")
		case "while":
			warn(current.pos, "while is FGO sugar; Go has no while and FGO lowers it to for")
		case "predict":
			warn(current.pos, "predict is FGO sugar; Go uses defer func() { ... }() with recover")
		case "using":
			warn(current.pos, "using is FGO sugar; Go requires explicit init statements and comma-ok checks")
		case "oftype":
			if index > 0 && tokens[index-1].tok == token.SWITCH {
				warn(current.pos, "oftype is FGO sugar; Go writes name := name.(type) in a type switch header")
			}
		case "typeof":
			if index > 0 && tokens[index-1].tok == token.SWITCH {
				warn(current.pos, "typeof is FGO sugar; Go writes name.(type) in a type switch header only")
			}
		case "out":
			if index+1 < len(tokens) && tokens[index+1].tok == token.IDENT && (index == 0 || tokens[index-1].tok != token.PERIOD) {
				warn(current.pos, "out is FGO sugar; Go passes an explicit &address argument")
			}
		case "is":
			warn(current.pos, "is is FGO sugar; Go type assertions panic unless using the comma-ok form")
		case "null":
			warn(current.pos, "null is FGO sugar; Go uses nil, which is only valid for nilable types")
		case "from":
			if index >= 2 && tokens[index-2].tok == token.TYPE && tokens[index-1].tok == token.IDENT {
				warn(current.pos, "from in type definitions is FGO sugar; Go writes type Name Target")
			} else {
				warn(current.pos, "from is FGO sugar; Go generic instantiation uses brackets")
			}
		case "function":
			warn(current.pos, "FGO function lowers to Go func")
		case "channel":
			warn(current.pos, "FGO channel lowers to Go chan")
		case "new":
			if index > 0 && tokens[index-1].tok == token.PERIOD {
				break
			}
			if index+2 < len(tokens) && tokens[index+1].tok == token.IDENT && tokens[index+2].tok == token.LPAREN {
				warn(current.pos, "new Type() is FGO class constructor sugar; Go calls the generated ___ConstructorType(...) function")
			} else if index+2 < len(tokens) && tokens[index+1].tok == token.IDENT && tokens[index+2].tok == token.LBRACE {
				warn(current.pos, "new Type{...} is FGO class literal sugar; Go uses &Type{...}")
			}
		case "class", "servantof", "realize":
			warn(current.pos, "fake class syntax is FGO sugar; Go uses structs, embedding, interfaces and explicit method calls")
		case "base":
			if index+3 < len(tokens) &&
				tokens[index+1].tok == token.PERIOD &&
				tokens[index+2].tok == token.IDENT &&
				tokens[index+3].tok == token.LPAREN {
				warn(current.pos, "fake class syntax is FGO sugar; Go uses structs, embedding, interfaces and explicit method calls")
			}
		}
	}
}
