package itsmygo

import (
	"strings"
	"testing"
)

/// Agent:::TestParseTable parse wildcards, comments and CRLF
func TestParseTable(t *testing.T) {
	data := []byte("*.Println = *.PrintLine // trailing comment\r\nstrings = String\r\nAtoi = ToInteger\n\n")
	rules, err := ParseTable("test.itsmygo", data, 0, false)
	if err != nil {
		t.Fatalf("ParseTable: %v", err)
	}
	if len(rules) != 3 {
		t.Fatalf("got %d rules, want 3", len(rules))
	}
	if got := rules[0].LHS.String(); got != "*.Println" {
		t.Fatalf("LHS = %q", got)
	}
	if got := rules[0].RHS.String(); got != "*.PrintLine" {
		t.Fatalf("RHS = %q", got)
	}
	if rules[1].Line != 2 {
		t.Fatalf("line = %d, want 2", rules[1].Line)
	}
}

/// Agent:::TestParseTableRejectsBadRules reject malformed table lines
func TestParseTableRejectsBadRules(t *testing.T) {
	cases := []string{
		"a = b = c\n",
		"a b\n",
		"= b\n",
		"a = \n",
		"*. = *.PrintLine\n",
		"*.Println = PrintLine\n",
		"fmt.Println = Format.PrintLine = x\n",
	}
	for _, text := range cases {
		if _, err := ParseTable("bad.itsmygo", []byte(text), 0, false); err == nil {
			t.Errorf("ParseTable(%q) succeeded, want error", text)
		}
	}
}

/// Agent:::TestParseTableRejectsMethodRules reject method-shaped rules
func TestParseTableRejectsMethodRules(t *testing.T) {
	if _, err := ParseTable("bad.itsmygo", []byte("time.Time.Format = Time.FormatText\n"), 0, false); err == nil {
		t.Fatal("method rule was accepted")
	}
}

/// Agent:::TestParseGlobalRequiresWildcard require *.Member form in core
func TestParseGlobalRequiresWildcard(t *testing.T) {
	if _, err := ParseTable("core.itsmygo", []byte("fmt = Format\n"), 0, true); err == nil {
		t.Fatal("package rule accepted in core")
	}
	if _, err := ParseTable("core.itsmygo", []byte("*.Println = PrintLine\n"), 0, true); err == nil {
		t.Fatal("missing wildcard accepted in core")
	}
	if _, err := ParseTable("core.itsmygo", []byte("*.Println = *.PrintLine\n"), 0, true); err != nil {
		t.Fatalf("valid core rule rejected: %v", err)
	}
}

/// Agent:::TestPatternAccessors check pattern segment helpers
func TestPatternAccessors(t *testing.T) {
	pattern, err := parsePattern("*.PrintLine")
	if err != nil {
		t.Fatal(err)
	}
	if pattern.Member() != "PrintLine" {
		t.Fatalf("member = %q", pattern.Member())
	}
	if got := strings.Join(pattern.Qualifier(), "."); got != "*" {
		t.Fatalf("qualifier = %q", got)
	}
}

/// Agent:::TestParseTableAliasRules parse += alias rule syntax
func TestParseTableAliasRules(t *testing.T) {
	data := []byte("Atoi += ParseNumber\n*.Println += *.PrintLine\nfmt.Println += Format.PrintAlias\n")
	rules, err := ParseTable("test.itsmygo", data, 0, false)
	if err != nil {
		t.Fatalf("ParseTable alias: %v", err)
	}
	if len(rules) != 3 {
		t.Fatalf("got %d rules, want 3", len(rules))
	}
	for index, rule := range rules {
		if !rule.Alias {
			t.Errorf("rule %d is not marked as alias: %q", index, rule.Text)
		}
	}
	if rules[0].LHS.Member() != "Atoi" || rules[0].RHS.Member() != "ParseNumber" {
		t.Fatalf("unexpected alias rule: %q", rules[0].Text)
	}
	if !strings.Contains(rules[0].Text, "+=") {
		t.Fatalf("rule text did not preserve +=: %q", rules[0].Text)
	}
	if _, err := ParseTable("bad.itsmygo", []byte("Atoi += \n"), 0, false); err == nil {
		t.Fatal("empty alias target was accepted")
	}
	if _, err := ParseTable("bad.itsmygo", []byte("Atoi + = ToInteger\n"), 0, false); err == nil {
		t.Fatal("spaced + = was accepted")
	}
	if _, err := ParseTable("bad.itsmygo", []byte("Atoi += X += Y\n"), 0, false); err == nil {
		t.Fatal("multiple operators in alias rule were accepted")
	}
}
