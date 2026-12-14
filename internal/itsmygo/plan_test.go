package itsmygo

import (
	"go/importer"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

/// Agent:::TestPlanAllBuiltinTables resolve every builtin table
func TestPlanAllBuiltinTables(t *testing.T) {
	registry, err := Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(registry.Tables) != 25 {
		t.Fatalf("got %d tables, want 25", len(registry.Tables))
	}
	imports := importer.Default()
	for tablePath, table := range registry.Tables {
		_ = table
		plan, err := PlanPackage(registry, tablePath, imports)
		if err != nil {
			t.Fatalf("PlanPackage(%s): %v", tablePath, err)
		}
		if plan == nil {
			t.Fatalf("PlanPackage(%s) returned nil", tablePath)
		}
		if plan.DisplayName == "" {
			t.Fatalf("PlanPackage(%s) has no display name", tablePath)
		}
	}
}

/// Agent:::TestExpectedFgoNames verify key naming decisions
func TestExpectedFgoNames(t *testing.T) {
	registry, err := Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	imports := importer.Default()
	strconvPlan, err := PlanPackage(registry, "strconv", imports)
	if err != nil {
		t.Fatal(err)
	}
	if got := strconvPlan.Final["Atoi"]; got != "ToInteger" {
		t.Fatalf("Atoi -> %q, want ToInteger", got)
	}
	if got := strconvPlan.Final["Itoa"]; got != "ToString" {
		t.Fatalf("Itoa -> %q, want ToString", got)
	}
	stringsPlan, err := PlanPackage(registry, "strings", imports)
	if err != nil {
		t.Fatal(err)
	}
	if stringsPlan.DisplayName != "String" {
		t.Fatalf("strings display = %q, want String", stringsPlan.DisplayName)
	}
	if got := stringsPlan.Final["ToUpper"]; got != "ToUpper" {
		t.Fatalf("ToUpper -> %q", got)
	}
	fmtPlan, err := PlanPackage(registry, "fmt", imports)
	if err != nil {
		t.Fatal(err)
	}
	if got := fmtPlan.Final["Println"]; got != "PrintLine" {
		t.Fatalf("Println -> %q", got)
	}
	if got := fmtPlan.Final["Sprintf"]; got != "FormatText" {
		t.Fatalf("Sprintf -> %q", got)
	}
}

/// Agent:::TestFormalNamesKept protect already-formal standard names
func TestFormalNamesKept(t *testing.T) {
	registry, err := Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	imports := importer.Default()
	protected := map[string][]string{
		"strconv": {"ParseInt", "FormatInt", "ParseFloat", "FormatFloat", "Quote"},
		"fmt":     {"Print", "Append", "FormatString"},
		"os":      {"RemoveAll", "ReadFile", "WriteFile", "Open", "Create", "Rename", "Stat"},
		"strings": {"ToUpper", "ToLower", "Fields", "Split"},
	}
	for tablePath, names := range protected {
		plan, err := PlanPackage(registry, tablePath, imports)
		if err != nil {
			t.Fatalf("PlanPackage(%s): %v", tablePath, err)
		}
		for _, name := range names {
			if got := plan.Final[name]; got != name {
				t.Errorf("%s.%s was renamed to %s; formal names must be kept", tablePath, name, got)
			}
			if _, renamed := plan.RenamedFrom[name]; renamed {
				t.Errorf("%s.%s appears in RenamedFrom", tablePath, name)
			}
		}
	}
}

/// Agent:::TestConflictDetection reject final name collisions
func TestConflictDetection(t *testing.T) {
	registry, err := Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	strconvTable := registry.Tables["strconv"]
	lhs, _ := parsePattern("Atoi")
	rhs, _ := parsePattern("ParseInt")
	strconvTable.Rules = append(strconvTable.Rules, Rule{
		LHS: lhs, RHS: rhs, File: "project/strconv.itsmygo", Line: 1, Text: "Atoi = ParseInt", Priority: 1,
	})
	imports := importer.Default()
	if _, err := PlanPackage(registry, "strconv", imports); err == nil {
		t.Fatal("expected a collision error")
	} else if !strings.Contains(err.Error(), "ParseInt") {
		t.Fatalf("collision error does not mention ParseInt: %v", err)
	}

	registry, err = Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	fmtTable := registry.Tables["fmt"]
	lhs, _ = parsePattern("Sprintf")
	rhs, _ = parsePattern("FormatString")
	fmtTable.Rules = append(fmtTable.Rules, Rule{
		LHS: lhs, RHS: rhs, File: "project/fmt.itsmygo", Line: 1, Text: "Sprintf = FormatString", Priority: 1,
	})
	if _, err := PlanPackage(registry, "fmt", imports); err == nil {
		t.Fatal("expected a FormatString collision error")
	}
}

/// Agent:::TestMissingSymbolRejected reject rules for absent symbols
func TestMissingSymbolRejected(t *testing.T) {
	registry, err := Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	table := registry.Tables["strconv"]
	lhs, _ := parsePattern("NoSuchSymbol")
	rhs, _ := parsePattern("NoSuchName")
	table.Rules = append(table.Rules, Rule{
		LHS: lhs, RHS: rhs, File: "project/strconv.itsmygo", Line: 1, Text: "NoSuchSymbol = NoSuchName", Priority: 1,
	})
	if _, err := PlanPackage(registry, "strconv", importer.Default()); err == nil {
		t.Fatal("expected missing symbol error")
	}
}

/// Agent:::TestProjectOverride merge a project table over builtin rules
func TestProjectOverride(t *testing.T) {
	dir := t.TempDir()
	overrideDir := filepath.Join(dir, "itsmygo")
	if err := os.MkdirAll(overrideDir, 0o755); err != nil {
		t.Fatal(err)
	}
	content := "strconv = Text\nAtoi = AsInteger\n"
	if err := os.WriteFile(filepath.Join(overrideDir, "strconv.itsmygo"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	registry, err := Load(overrideDir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	plan, err := PlanPackage(registry, "strconv", importer.Default())
	if err != nil {
		t.Fatalf("PlanPackage: %v", err)
	}
	if got := plan.Final["Atoi"]; got != "AsInteger" {
		t.Fatalf("Atoi -> %q, want AsInteger", got)
	}
	if got := plan.Final["Itoa"]; got != "ToString" {
		t.Fatalf("Itoa -> %q, builtin rule should survive merge", got)
	}
	if plan.DisplayName != "Text" {
		t.Fatalf("display = %q", plan.DisplayName)
	}
}
