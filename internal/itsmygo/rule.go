package itsmygo

import (
	"fmt"
	"go/token"
	"strings"
)

// Pattern is one side of an itsmygo rule. The last segment is the member name;
// preceding segments name the package qualifier and may use "*".
type Pattern struct {
	segments []string
}

/// Agent:::Segments return the pattern segments
func (p Pattern) Segments() []string {
	return p.segments
}

/// Agent:::String render the pattern back to text
func (p Pattern) String() string {
	return strings.Join(p.segments, ".")
}

/// Agent:::Member return the final non-wildcard segment
func (p Pattern) Member() string {
	if len(p.segments) == 0 {
		return ""
	}
	return p.segments[len(p.segments)-1]
}

/// Agent:::Qualifier return the package qualifier segments
func (p Pattern) Qualifier() []string {
	if len(p.segments) <= 1 {
		return nil
	}
	return p.segments[:len(p.segments)-1]
}

// Rule is a single line in an itsmygo table.
type Rule struct {
	LHS      Pattern
	RHS      Pattern
	File     string
	Line     int
	Text     string
	Priority int
	Global   bool
	Alias    bool
}

/// Agent:::Source describe where a rule came from
func (r Rule) Source() string {
	if r.Line <= 0 {
		return r.File
	}
	return fmt.Sprintf("%s:%d", r.File, r.Line)
}

// Table groups the rules that belong to one Go import path.
type Table struct {
	ImportPath string
	Rules      []Rule
}

// Registry contains all loaded tables and global rules.
type Registry struct {
	Tables  map[string]*Table
	Global  []Rule
	Sources []string
}

/// Agent:::ParseTable parse one .itsmygo file
func ParseTable(name string, data []byte, priority int, global bool) ([]Rule, error) {
	lines := strings.Split(string(data), "\n")
	rules := make([]Rule, 0, len(lines))
	for index, raw := range lines {
		lineNumber := index + 1
		line := strings.TrimSuffix(raw, "\r")
		if comment := strings.Index(line, "//"); comment >= 0 {
			line = line[:comment]
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		operatorIndex := strings.Index(line, "=")
		if operatorIndex < 0 {
			return nil, &Error{File: name, Line: lineNumber, Msg: "expected '=' or '+=' in rule"}
		}
		aliasRule := false
		lhsPart := line[:operatorIndex]
		rhsPart := line[operatorIndex+1:]
		if operatorIndex > 0 && line[operatorIndex-1] == '+' {
			aliasRule = true
			lhsPart = line[:operatorIndex-1]
		}
		if strings.Contains(rhsPart, "=") {
			return nil, &Error{File: name, Line: lineNumber, Msg: "expected exactly one rule operator in line"}
		}
		lhsText := strings.TrimSpace(lhsPart)
		rhsText := strings.TrimSpace(rhsPart)
		if lhsText == "" || rhsText == "" {
			return nil, &Error{File: name, Line: lineNumber, Msg: "both sides of the rule must be non-empty"}
		}

		lhs, err := parsePattern(lhsText)
		if err != nil {
			return nil, &Error{File: name, Line: lineNumber, Msg: "invalid left side: " + err.Error()}
		}
		rhs, err := parsePattern(rhsText)
		if err != nil {
			return nil, &Error{File: name, Line: lineNumber, Msg: "invalid right side: " + err.Error()}
		}
		if len(lhs.segments) > 2 || len(rhs.segments) > 2 {
			return nil, &Error{File: name, Line: lineNumber, Msg: "method rules are not supported in this version; rules may have at most one package qualifier"}
		}
		if countWildcards(lhs) != countWildcards(rhs) {
			return nil, &Error{File: name, Line: lineNumber, Msg: "wildcard count must match on both sides"}
		}
		if global {
			if len(lhs.segments) != 2 || len(rhs.segments) != 2 {
				return nil, &Error{File: name, Line: lineNumber, Msg: "core.itsmygo rules must be written as *.Member = *.Member"}
			}
			if lhs.segments[0] != "*" || rhs.segments[0] != "*" {
				return nil, &Error{File: name, Line: lineNumber, Msg: "core.itsmygo rules must use '*' as the package qualifier"}
			}
		}

		rules = append(rules, Rule{
			LHS:      lhs,
			RHS:      rhs,
			File:     name,
			Line:     lineNumber,
			Text:     line,
			Priority: priority,
			Global:   global,
			Alias:    aliasRule,
		})
	}
	return rules, nil
}

/// Agent:::parsePattern parse a dotted name pattern
func parsePattern(text string) (Pattern, error) {
	if text == "" {
		return Pattern{}, fmt.Errorf("empty pattern")
	}
	segments := strings.Split(text, ".")
	for index, segment := range segments {
		if segment == "" {
			return Pattern{}, fmt.Errorf("empty segment in %q", text)
		}
		if segment == "*" {
			if index == len(segments)-1 {
				return Pattern{}, fmt.Errorf("wildcard is only allowed as a package qualifier")
			}
			continue
		}
		if !token.IsIdentifier(segment) {
			return Pattern{}, fmt.Errorf("%q is not a valid identifier segment", segment)
		}
	}
	return Pattern{segments: segments}, nil
}

/// Agent:::countWildcards count wildcard segments in a pattern
func countWildcards(pattern Pattern) int {
	count := 0
	for _, segment := range pattern.segments {
		if segment == "*" {
			count++
		}
	}
	return count
}

// Error is a user-facing table error with source location.
type Error struct {
	File string
	Line int
	Msg  string
}

/// Agent:::Error render a table error with location
func (e *Error) Error() string {
	if e.Line > 0 {
		return fmt.Sprintf("%s:%d: %s", e.File, e.Line, e.Msg)
	}
	return fmt.Sprintf("%s: %s", e.File, e.Msg)
}
