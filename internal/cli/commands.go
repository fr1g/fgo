package cli

import (
	"context"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/fr1g/fgo/internal/goload"
	"github.com/fr1g/fgo/internal/itsmygo"
	"github.com/fr1g/fgo/internal/shadow"
)

/// Agent:::commandInit create a new FGO project skeleton
func (a *App) commandInit(args []string) int {
	module := ""
	directory := ""
	for index := 0; index < len(args); index++ {
		arg := args[index]
		switch {
		case arg == "--module":
			if index+1 >= len(args) {
				return a.fail(fmt.Errorf("--module requires a value"))
			}
			module = args[index+1]
			index++
		case strings.HasPrefix(arg, "--module="):
			module = strings.TrimPrefix(arg, "--module=")
		case strings.HasPrefix(arg, "-"):
			return a.fail(fmt.Errorf("unknown init flag %q", arg))
		case directory == "":
			directory = arg
		default:
			return a.fail(fmt.Errorf("init accepts at most one directory"))
		}
	}
	if directory == "" {
		directory = "."
	}
	absolute, err := filepath.Abs(directory)
	if err != nil {
		return a.fail(err)
	}
	if err := os.MkdirAll(absolute, 0o755); err != nil {
		return a.fail(err)
	}
	if module == "" {
		module = defaultModulePath(absolute)
	}

	goModPath := filepath.Join(absolute, "go.mod")
	if _, err := os.Stat(goModPath); os.IsNotExist(err) {
		content := fmt.Sprintf("module %s\n\ngo 1.24\n", module)
		if err := os.WriteFile(goModPath, []byte(content), 0o644); err != nil {
			return a.fail(err)
		}
		fmt.Fprintf(a.Stdout, "created %s\n", goModPath)
	} else {
		fmt.Fprintf(a.Stdout, "kept existing %s\n", goModPath)
	}

	mainPath := filepath.Join(absolute, "main.fgo")
	if _, err := os.Stat(mainPath); os.IsNotExist(err) {
		content := `package main

import "fmt"

function main() {
    let message = "Hello, FGO!"
    Format.PrintLine(message)
}
`
		if err := os.WriteFile(mainPath, []byte(content), 0o644); err != nil {
			return a.fail(err)
		}
		fmt.Fprintf(a.Stdout, "created %s\n", mainPath)
	} else {
		fmt.Fprintf(a.Stdout, "kept existing %s\n", mainPath)
	}

	taskPath := filepath.Join(absolute, "fgo.json")
	if _, err := os.Stat(taskPath); os.IsNotExist(err) {
		if err := os.WriteFile(taskPath, []byte(defaultTaskManifest), 0o644); err != nil {
			return a.fail(err)
		}
		fmt.Fprintf(a.Stdout, "created %s\n", taskPath)
	} else {
		fmt.Fprintf(a.Stdout, "kept existing %s\n", taskPath)
	}

	if err := ensureGitignore(absolute); err != nil {
		return a.fail(err)
	}
	fmt.Fprintln(a.Stdout, "next: cd into the project and run fgo task dev")
	return 0
}

/// Agent:::commandBuild generate .gengo and run go build
func (a *App) commandBuild(ctx context.Context, options GlobalOptions, args []string) int {
	project, build, err := a.prepare(options)
	if err != nil {
		return a.fail(err)
	}
	a.printBuild(build)
	runDir, err := a.shadowWorkingDir(project, build)
	if err != nil {
		return a.fail(err)
	}
	translated, err := translateOutputFlag(args, a.Cwd)
	if err != nil {
		return a.fail(err)
	}
	if err := a.Runner.Run(ctx, runDir, append([]string{"build"}, translated...), a.Stdout, a.Stderr); err != nil {
		return a.fail(err)
	}
	return 0
}

/// Agent:::commandTest generate .gengo and run go test
func (a *App) commandTest(ctx context.Context, options GlobalOptions, args []string) int {
	project, build, err := a.prepare(options)
	if err != nil {
		return a.fail(err)
	}
	a.printBuild(build)
	runDir, err := a.shadowWorkingDir(project, build)
	if err != nil {
		return a.fail(err)
	}
	if err := a.Runner.Run(ctx, runDir, append([]string{"test"}, args...), a.Stdout, a.Stderr); err != nil {
		return a.fail(err)
	}
	return 0
}

/// Agent:::commandRun generate .gengo, build one package and execute it
func (a *App) commandRun(ctx context.Context, options GlobalOptions, args []string) int {
	project, build, err := a.prepare(options)
	if err != nil {
		return a.fail(err)
	}
	a.printBuild(build)
	runDir, err := a.shadowWorkingDir(project, build)
	if err != nil {
		return a.fail(err)
	}

	programArgs := []string{}
	packageArg := "."
	commandArgs := args
	for index, arg := range args {
		if arg == "--" {
			commandArgs = args[:index]
			programArgs = args[index+1:]
			break
		}
	}
	if len(commandArgs) > 1 {
		return a.fail(fmt.Errorf("fgo run accepts one package before '--'"))
	}
	if len(commandArgs) == 1 {
		packageArg = commandArgs[0]
	}

	binaryDir, err := os.MkdirTemp("", "fgo-run-*")
	if err != nil {
		return a.fail(err)
	}
	defer os.RemoveAll(binaryDir)
	binaryPath := filepath.Join(binaryDir, "fgo-program")
	if err := a.Runner.BuildBinary(ctx, runDir, packageArg, binaryPath, a.Stderr); err != nil { // build in shadow module
		return a.fail(err)
	}
	code, err := a.Runner.RunBinary(ctx, binaryPath, a.Cwd, programArgs, a.Stdout, a.Stderr) // run with caller cwd
	if err != nil {
		return a.fail(err)
	}
	if code < 0 {
		code = 130
	}
	return code
}

/// Agent:::commandTranspile generate .gengo without building
func (a *App) commandTranspile(options GlobalOptions, args []string) int {
	if len(args) > 0 {
		return a.fail(fmt.Errorf("transpile accepts no arguments"))
	}
	_, build, err := a.prepare(options)
	if err != nil {
		return a.fail(err)
	}
	a.printBuild(build)
	fmt.Fprintf(a.Stdout, "shadow directory: %s\n", build.Dir)
	return 0
}

/// Agent:::commandClean remove the generated shadow directory
func (a *App) commandClean(options GlobalOptions, args []string) int {
	if len(args) > 0 {
		return a.fail(fmt.Errorf("clean accepts no arguments"))
	}
	project, err := shadow.Discover(shadow.Options{
		Root:     options.Root,
		TableDir: options.TableDir,
		GengoDir: options.GengoDir,
		Verbose:  options.Verbose,
	})
	if err != nil {
		return a.fail(err)
	}
	if err := shadow.Clean(project.GengoDir); err != nil {
		return a.fail(err)
	}
	fmt.Fprintf(a.Stdout, "removed %s\n", project.GengoDir)
	return 0
}

/// Agent:::commandExplain print the rule behind one FGO name
func (a *App) commandExplain(options GlobalOptions, args []string) int {
	if len(args) != 1 {
		return a.fail(fmt.Errorf("usage: fgo explain <Qualifier.Member>"))
	}
	qualified := args[0]
	separator := strings.LastIndex(qualified, ".")
	if separator <= 0 || separator == len(qualified)-1 {
		return a.fail(fmt.Errorf("explain expects a dotted name such as Text.ToInteger"))
	}
	qualifier := qualified[:separator]
	member := qualified[separator+1:]
	registry, err := itsmygo.Load(a.tableDirectory(options))
	if err != nil {
		return a.fail(err)
	}
	imports, err := goload.New(a.Runner.GoPath, a.Cwd)
	if err != nil {
		return a.fail(err)
	}
	match := false
	var qualifierError string
	paths := registry.TablePaths()
	sort.Strings(paths)
	for _, tablePath := range paths {
		table := registry.Tables[tablePath]
		if table == nil || !tableMatchesQualifier(table, qualifier) {
			continue
		}
		plan, err := itsmygo.PlanPackage(registry, tablePath, imports)
		if err != nil {
			return a.fail(fmt.Errorf("load itsmygo table %s: %w", tablePath, err))
		}
		if plan == nil {
			continue
		}
		if plan.DisplayName != qualifier && plan.GoName != qualifier && tablePath != qualifier {
			continue
		}
		match = true
		if original, ok := plan.FinalNames[member]; ok {
			fmt.Fprintf(a.Stdout, "%s.%s\n", plan.DisplayName, member)
			fmt.Fprintf(a.Stdout, "  Go: %s.%s\n", tablePath, original)
			if plan.PackageRule != nil {
				fmt.Fprintf(a.Stdout, "  Package: %s (%s)\n", plan.PackageRule.Text, plan.PackageRule.Source())
			} else {
				fmt.Fprintln(a.Stdout, "  Package: no rename")
			}
			if original == member {
				fmt.Fprintln(a.Stdout, "  Rule: none (formal name kept)")
			} else if rule, ok := plan.MemberRules[original]; ok {
				fmt.Fprintf(a.Stdout, "  Rule: %s (%s)\n", rule.Text, rule.Source())
			} else {
				fmt.Fprintln(a.Stdout, "  Rule: none")
			}
			return 0
		}
		if target, ok := plan.RenamedFrom[member]; ok {
			fmt.Fprintf(a.Stdout, "%s.%s was renamed to %s.%s\n", plan.DisplayName, member, plan.DisplayName, target)
			if rule, ok := plan.MemberRules[member]; ok {
				fmt.Fprintf(a.Stdout, "  Rule: %s (%s)\n", rule.Text, rule.Source())
			}
			return 0
		}
		qualifierError = fmt.Sprintf("package %s has no member %q", plan.DisplayName, member)
	}
	if qualifierError != "" {
		return a.fail(fmt.Errorf("%s", qualifierError))
	}
	if !match {
		return a.fail(fmt.Errorf("no itsmygo package qualifier %q", qualifier))
	}
	return a.fail(fmt.Errorf("no member %q", qualified))
}

/// Agent:::tableMatchesQualifier cheaply filter tables by qualifier
func tableMatchesQualifier(table *itsmygo.Table, qualifier string) bool {
	hasPackageRule := false
	for _, rule := range table.Rules {
		if len(rule.LHS.Segments()) == 1 && len(rule.RHS.Segments()) == 1 {
			hasPackageRule = true
			if rule.LHS.Member() == qualifier || rule.RHS.Member() == qualifier {
				return true
			}
		}
	}
	if !hasPackageRule {
		return path.Base(table.ImportPath) == qualifier
	}
	return table.ImportPath == qualifier
}

/// Agent:::commandVersion print version and table information
func (a *App) commandVersion(options GlobalOptions) int {
	registry, err := itsmygo.Load(a.tableDirectory(options))
	tableCount := 0
	if err == nil {
		tableCount = len(registry.Tables)
	} else {
		fmt.Fprintf(a.Stderr, "fgo: warning: load itsmygo tables: %v\n", err)
	}
	fmt.Fprintf(a.Stdout, "fgo %s (%s %s/%s), itsmygo tables: %d\n", Version, runtime.Version(), runtime.GOOS, runtime.GOARCH, tableCount)
	return 0
}

/// Agent:::prepare discover the project, load tables and build the shadow tree
func (a *App) prepare(options GlobalOptions) (*shadow.Project, *shadow.Build, error) {
	project, registry, err := a.discoverProject(options)
	if err != nil {
		return nil, nil, err
	}
	start := time.Now()
	build, err := project.Prepare(registry)
	if err != nil {
		return nil, nil, err
	}
	if options.Verbose {
		fmt.Fprintf(a.Stdout, "prepared %s in %s\n", build.Dir, time.Since(start).Round(time.Millisecond))
	}
	return project, build, nil
}

/// Agent:::printBuild report generated files and warnings
func (a *App) printBuild(build *shadow.Build) {
	if build == nil {
		return
	}
	fmt.Fprintf(a.Stderr, "generated %d file(s), %d wrapper package(s) in %s\n", build.Files, build.Wrappers, build.Dir)
	for _, warning := range build.Warnings {
		fmt.Fprintf(a.Stderr, "fgo: warning: %s\n", warning)
	}
}

/// Agent:::shadowWorkingDir mirror the caller's directory inside the shadow tree
func (a *App) shadowWorkingDir(project *shadow.Project, build *shadow.Build) (string, error) {
	relative, err := filepath.Rel(project.Root, a.Cwd)
	if err != nil {
		return "", err
	}
	if relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("current directory %s is outside project root %s", a.Cwd, project.Root)
	}
	dir := filepath.Join(build.Dir, relative)
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return build.Dir, nil
	}
	return dir, nil
}

/// Agent:::fail print an error and return a failure exit code
func (a *App) fail(err error) int {
	fmt.Fprintf(a.Stderr, "fgo: %v\n", err)
	return 1
}

/// Agent:::defaultModulePath derive a module path from a directory name
func defaultModulePath(directory string) string {
	base := filepath.Base(directory)
	base = strings.TrimSpace(base)
	base = strings.ReplaceAll(base, " ", "-")
	if base == "" || base == "." || base == string(filepath.Separator) {
		return "fgoapp"
	}
	return base
}

/// Agent:::ensureGitignore append generated paths to the project .gitignore
func ensureGitignore(directory string) error {
	path := filepath.Join(directory, ".gitignore")
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	text := string(data)
	needed := []string{".gengo/", "/app"}
	for _, wanted := range needed {
		found := false
		for _, line := range strings.Split(text, "\n") {
			if strings.TrimSpace(line) == wanted {
				found = true
				break
			}
		}
		if found {
			continue
		}
		if text != "" && !strings.HasSuffix(text, "\n") {
			text += "\n"
		}
		text += wanted + "\n"
	}
	return os.WriteFile(path, []byte(text), 0o644)
}

// defaultTaskManifest is created by fgo init.
const defaultTaskManifest = `{
  "scripts": {
    "dev": ["run", "."],
    "build": ["build", "-o", "./app", "."],
    "test": ["test", "./..."]
  }
}
`
