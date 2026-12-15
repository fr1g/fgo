package itsmygo

import (
	"fmt"
	"go/token"
	"go/types"
	"sort"
)

// Plan is the resolved FGO API for one standard library package.
type Plan struct {
	ImportPath   string
	GoName       string
	DisplayName  string
	TypePkg      *types.Package
	Final        map[string]string
	RenamedFrom  map[string]string
	FinalNames   map[string]string
	PackageRule  *Rule
	MemberRules  map[string]Rule
	Aliases      map[string][]string
	AliasRules   map[string]Rule
	VirtualRules map[string]Rule
}

// appliedRule records the winning rule for one source symbol.
type appliedRule struct {
	target   string
	rule     Rule
	priority int
}

/// Agent:::PlanPackage resolve table rules against a real Go package
func PlanPackage(registry *Registry, importPath string, importer types.Importer) (*Plan, error) {
	table := registry.TableFor(importPath)
	if table == nil {
		return nil, nil
	}
	pkg, err := importer.Import(importPath) // load actual Go package symbols
	if err != nil {
		return nil, fmt.Errorf("import standard library package %s: %w (itsmygo tables currently support standard library packages only)", importPath, err)
	}

	plan := &Plan{
		ImportPath:   importPath,
		GoName:       pkg.Name(),
		DisplayName:  pkg.Name(),
		TypePkg:      pkg,
		Final:        map[string]string{},
		RenamedFrom:  map[string]string{},
		FinalNames:   map[string]string{},
		MemberRules:  map[string]Rule{},
		Aliases:      map[string][]string{},
		AliasRules:   map[string]Rule{},
		VirtualRules: map[string]Rule{},
	}

	packageRule, err := pickPackageRule(table, pkg.Name())
	if err != nil {
		return nil, err
	}
	if packageRule != nil {
		plan.PackageRule = packageRule
		plan.DisplayName = packageRule.RHS.Member()
	}
	if err := validatePackageName(plan.DisplayName, packageRule); err != nil {
		return nil, err
	}

	applied := map[string]appliedRule{}
	aliasApplied := map[string]map[string]appliedRule{}
	for _, rule := range registry.Global {
		if rule.Alias {
			if err := applyAliasRule(plan, pkg, rule, true, aliasApplied); err != nil {
				return nil, err
			}
			continue
		}
		if err := applyGlobalRule(plan, pkg, rule, applied); err != nil {
			return nil, err
		}
	}
	for _, rule := range table.Rules {
		if isPackageRule(rule, pkg.Name()) {
			if rule.Alias {
				return nil, &Error{File: rule.File, Line: rule.Line, Msg: fmt.Sprintf("package alias rules (+=) are not supported for %s; use import { Package as Alias }", pkg.Name())}
			}
			continue
		}
		if rule.Alias {
			if err := applyAliasRule(plan, pkg, rule, false, aliasApplied); err != nil {
				return nil, err
			}
			continue
		}
		if err := applyTableRule(plan, pkg, rule, applied); err != nil {
			return nil, err
		}
	}

	for _, name := range pkg.Scope().Names() {
		object := pkg.Scope().Lookup(name)
		if object == nil || !object.Exported() {
			continue
		}
		final := name
		if winner, ok := applied[name]; ok {
			final = winner.target
			plan.RenamedFrom[name] = final
			plan.MemberRules[name] = winner.rule
		}
		if err := validateMemberName(final, name, applied[name]); err != nil {
			return nil, err
		}
		if previous, exists := plan.FinalNames[final]; exists {
			previousOrigin := "kept original name"
			if winner, ok := applied[previous]; ok {
				previousOrigin = winner.rule.Source()
			}
			currentOrigin := "kept original name"
			if winner, ok := applied[name]; ok {
				currentOrigin = winner.rule.Source()
			}
			return nil, fmt.Errorf("FGO name %q in package %s is used by both %s (%s) and %s (%s); choose a different name for one of them", final, importPath, previous, previousOrigin, name, currentOrigin)
		}
		plan.Final[name] = final
		plan.FinalNames[final] = name
	}

	if importPath == "fmt" {
		if _, exists := plan.FinalNames["ReadLine"]; !exists {
			virtualRule := Rule{File: "builtin/fmt.itsmygo", Text: "ReadLine (built-in FGO prompt helper)"}
			plan.VirtualRules["ReadLine"] = virtualRule
			plan.FinalNames["ReadLine"] = "ReadLine"
			if _, hasRule := plan.MemberRules["ReadLine"]; !hasRule {
				plan.MemberRules["ReadLine"] = virtualRule
			}
		}
	}
	aliasSources := make([]string, 0, len(aliasApplied))
	for source := range aliasApplied {
		aliasSources = append(aliasSources, source)
	}
	sort.Strings(aliasSources)
	for _, source := range aliasSources {
		aliasRecords := aliasApplied[source]
		aliasTargets := make([]string, 0, len(aliasRecords))
		for target := range aliasRecords {
			aliasTargets = append(aliasTargets, target)
		}
		sort.Strings(aliasTargets)
		if _, hasRule := plan.MemberRules[source]; !hasRule {
			plan.MemberRules[source] = aliasRecords[aliasTargets[0]].rule
		}
		additional := make([]string, 0, len(aliasTargets)+1)
		if plan.Final[source] != source {
			additional = append(additional, source)
		}
		for _, target := range aliasTargets {
			if target == plan.Final[source] || target == source {
				continue
			}
			additional = append(additional, target)
		}
		for _, aliasName := range additional {
			if err := validateMemberName(aliasName, source, aliasRecords[aliasName]); err != nil {
				return nil, err
			}
			if existingSource, exists := plan.FinalNames[aliasName]; exists {
				if existingSource != source {
					return nil, fmt.Errorf("FGO alias %q in package %s is used by both %s and %s; choose a different alias", aliasName, importPath, existingSource, source)
				}
				continue
			}
			if aliasName != source {
				if object := pkg.Scope().Lookup(aliasName); object != nil && object.Exported() {
					return nil, fmt.Errorf("FGO alias %q for %s conflicts with original Go symbol %s.%s", aliasName, source, pkg.Name(), aliasName)
				}
			}
			plan.FinalNames[aliasName] = source
			plan.Aliases[source] = append(plan.Aliases[source], aliasName)
			if record, ok := aliasRecords[aliasName]; ok {
				plan.AliasRules[aliasName] = record.rule
			} else {
				plan.AliasRules[aliasName] = aliasRecords[aliasTargets[0]].rule
			}
		}
	}
	return plan, nil
}

/// Agent:::pickPackageRule choose the package rename rule for a table
func pickPackageRule(table *Table, goName string) (*Rule, error) {
	var selected *Rule
	for index := range table.Rules {
		rule := &table.Rules[index]
		if len(rule.LHS.segments) != 1 || len(rule.RHS.segments) != 1 {
			continue
		}
		if rule.LHS.Member() != goName {
			continue
		}
		if rule.Alias {
			return nil, &Error{File: rule.File, Line: rule.Line, Msg: fmt.Sprintf("package alias rules (+=) are not supported for %s; use import { Package as Alias }", goName)}
		}
		if selected == nil || rule.Priority > selected.Priority {
			selected = rule
			continue
		}
		if rule.Priority == selected.Priority && rule.RHS.Member() != selected.RHS.Member() {
			return nil, &Error{
				File: rule.File,
				Line: rule.Line,
				Msg:  fmt.Sprintf("package rename for %s conflicts with %s", goName, selected.Source()),
			}
		}
	}
	return selected, nil
}

/// Agent:::isPackageRule report whether a rule renames the package itself
func isPackageRule(rule Rule, goName string) bool {
	return len(rule.LHS.segments) == 1 && len(rule.RHS.segments) == 1 && rule.LHS.Member() == goName
}

/// Agent:::applyGlobalRule apply a *.Member rule to one package
func applyGlobalRule(plan *Plan, pkg *types.Package, rule Rule, applied map[string]appliedRule) error {
	if len(rule.LHS.segments) != 2 || len(rule.RHS.segments) != 2 {
		return &Error{File: rule.File, Line: rule.Line, Msg: "global rules must have a package qualifier"}
	}
	source := rule.LHS.Member()
	object := pkg.Scope().Lookup(source)
	if object == nil || !object.Exported() {
		return nil
	}
	return recordRule(plan, source, rule.RHS.Member(), rule, rule.Priority, applied)
}

/// Agent:::applyTableRule apply one package-specific rule
func applyTableRule(plan *Plan, pkg *types.Package, rule Rule, applied map[string]appliedRule) error {
	if len(rule.LHS.segments) == 0 || len(rule.RHS.segments) == 0 {
		return &Error{File: rule.File, Line: rule.Line, Msg: "empty rule"}
	}
	if len(rule.LHS.segments) > 2 || len(rule.RHS.segments) > 2 {
		return &Error{File: rule.File, Line: rule.Line, Msg: "method rules are not supported in this version"}
	}
	if len(rule.LHS.segments) == 2 {
		qualifier := rule.LHS.segments[0]
		if qualifier != "*" && qualifier != pkg.Name() {
			return &Error{
				File: rule.File,
				Line: rule.Line,
				Msg:  fmt.Sprintf("qualifier %q does not match package name %q", qualifier, pkg.Name()),
			}
		}
	}
	if len(rule.RHS.segments) == 2 {
		qualifier := rule.RHS.segments[0]
		if qualifier != "*" && qualifier != plan.DisplayName {
			return &Error{
				File: rule.File,
				Line: rule.Line,
				Msg:  fmt.Sprintf("FGO qualifier %q does not match package qualifier %q", qualifier, plan.DisplayName),
			}
		}
	}
	source := rule.LHS.Member()
	object := pkg.Scope().Lookup(source)
	if object == nil || !object.Exported() {
		return &Error{
			File: rule.File,
			Line: rule.Line,
			Msg:  fmt.Sprintf("symbol %s is not an exported member of package %s", source, pkg.Path()),
		}
	}
	return recordRule(plan, source, rule.RHS.Member(), rule, rule.Priority+2, applied)
}

/// Agent:::applyAliasRule apply a += alias rule to one package
func applyAliasRule(plan *Plan, pkg *types.Package, rule Rule, global bool, aliases map[string]map[string]appliedRule) error {
	if global {
		if len(rule.LHS.segments) != 2 || len(rule.RHS.segments) != 2 {
			return &Error{File: rule.File, Line: rule.Line, Msg: "global rules must have a package qualifier"}
		}
	} else {
		if len(rule.LHS.segments) == 0 || len(rule.RHS.segments) == 0 {
			return &Error{File: rule.File, Line: rule.Line, Msg: "empty rule"}
		}
		if len(rule.LHS.segments) > 2 || len(rule.RHS.segments) > 2 {
			return &Error{File: rule.File, Line: rule.Line, Msg: "method rules are not supported in this version"}
		}
		if len(rule.LHS.segments) == 2 {
			qualifier := rule.LHS.segments[0]
			if qualifier != "*" && qualifier != pkg.Name() {
				return &Error{File: rule.File, Line: rule.Line, Msg: fmt.Sprintf("qualifier %q does not match package name %q", qualifier, pkg.Name())}
			}
		}
		if len(rule.RHS.segments) == 2 {
			qualifier := rule.RHS.segments[0]
			if qualifier != "*" && qualifier != plan.DisplayName {
				return &Error{File: rule.File, Line: rule.Line, Msg: fmt.Sprintf("FGO qualifier %q does not match package qualifier %q", qualifier, plan.DisplayName)}
			}
		}
	}
	source := rule.LHS.Member()
	object := pkg.Scope().Lookup(source)
	if object == nil || !object.Exported() {
		if global {
			return nil
		}
		return &Error{File: rule.File, Line: rule.Line, Msg: fmt.Sprintf("symbol %s is not an exported member of package %s", source, pkg.Path())}
	}
	target := rule.RHS.Member()
	if err := validateMemberName(target, source, appliedRule{rule: rule}); err != nil {
		return err
	}
	priority := rule.Priority
	if !global {
		priority += 2
	}
	sourceAliases := aliases[source]
	if sourceAliases == nil {
		sourceAliases = map[string]appliedRule{}
		aliases[source] = sourceAliases
	}
	previous, exists := sourceAliases[target]
	if exists && previous.priority >= priority {
		return nil
	}
	sourceAliases[target] = appliedRule{target: target, rule: rule, priority: priority}
	return nil
}

/// Agent:::recordRule record a winning rule and detect conflicts
func recordRule(plan *Plan, source, target string, rule Rule, priority int, applied map[string]appliedRule) error {
	if err := validateMemberName(target, source, appliedRule{rule: rule}); err != nil {
		return err
	}
	previous, exists := applied[source]
	if !exists {
		applied[source] = appliedRule{target: target, rule: rule, priority: priority}
		return nil
	}
	if previous.target == target {
		if priority > previous.priority {
			applied[source] = appliedRule{target: target, rule: rule, priority: priority}
		}
		return nil
	}
	if priority > previous.priority {
		applied[source] = appliedRule{target: target, rule: rule, priority: priority}
		return nil
	}
	if priority < previous.priority {
		return nil
	}
	return &Error{
		File: rule.File,
		Line: rule.Line,
		Msg:  fmt.Sprintf("conflicting rules for %s: %q from %s and %q from %s", source, previous.target, previous.rule.Source(), target, rule.Source()),
	}
}

/// Agent:::validatePackageName validate an FGO package qualifier
func validatePackageName(name string, rule *Rule) error {
	if name == "" {
		return fmt.Errorf("empty package qualifier")
	}
	if !token.IsIdentifier(name) || token.IsKeyword(name) {
		if rule != nil {
			return &Error{File: rule.File, Line: rule.Line, Msg: fmt.Sprintf("%q is not a valid Go package name", name)}
		}
		return fmt.Errorf("%q is not a valid Go package name", name)
	}
	if name == "main" || name == "init" {
		if rule != nil {
			return &Error{File: rule.File, Line: rule.Line, Msg: fmt.Sprintf("%q cannot be used as a wrapper package name", name)}
		}
		return fmt.Errorf("%q cannot be used as a wrapper package name", name)
	}
	return nil
}

/// Agent:::validateMemberName validate a final FGO member name
func validateMemberName(name, source string, winner appliedRule) error {
	if name == "" {
		return fmt.Errorf("empty FGO name for %s", source)
	}
	if !token.IsIdentifier(name) || token.IsKeyword(name) {
		if winner.rule.File != "" {
			return &Error{File: winner.rule.File, Line: winner.rule.Line, Msg: fmt.Sprintf("%q is not a valid FGO member name for %s", name, source)}
		}
		return fmt.Errorf("%q is not a valid FGO member name for %s", name, source)
	}
	if !token.IsExported(name) {
		if winner.rule.File != "" {
			return &Error{File: winner.rule.File, Line: winner.rule.Line, Msg: fmt.Sprintf("FGO member %q for %s must be exported", name, source)}
		}
		return fmt.Errorf("FGO member %q for %s must be exported", name, source)
	}
	return nil
}
