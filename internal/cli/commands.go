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

	"github.com/fr1g/fgo/internal/fgoflags"
	"github.com/fr1g/fgo/internal/goload"
	"github.com/fr1g/fgo/internal/itsmygo"
	"github.com/fr1g/fgo/internal/shadow"
)

/// Agent:::commandInit create a new FGO project skeleton
func (a *App) commandInit(args []string) int {
	module := ""
	directory := ""
	templateName := ""
	moduleSet := false
	templateSet := false
	listTemplates := false
	for index := 0; index < len(args); index++ {
		arg := args[index]
		switch {
		case arg == "--module":
			if index+1 >= len(args) {
				return a.fail(fmt.Errorf("--module requires a value"))
			}
			module = args[index+1]
			moduleSet = true
			index++
		case strings.HasPrefix(arg, "--module="):
			module = strings.TrimPrefix(arg, "--module=")
			moduleSet = true
		case arg == "--template":
			if index+1 >= len(args) {
				return a.fail(fmt.Errorf("--template requires a value"))
			}
			templateName = args[index+1]
			templateSet = true
			index++
		case strings.HasPrefix(arg, "--template="):
			templateName = strings.TrimPrefix(arg, "--template=")
			templateSet = true
		case arg == "--list-templates":
			listTemplates = true
		case strings.HasPrefix(arg, "-"):
			return a.fail(fmt.Errorf("unknown init flag %q", arg))
		case directory == "":
			directory = arg
		default:
			return a.fail(fmt.Errorf("init accepts at most one directory"))
		}
	}
	if listTemplates {
		if directory != "" || moduleSet || templateSet {
			return a.fail(fmt.Errorf("--list-templates cannot be combined with a directory, --module or --template"))
		}
		fmt.Fprintln(a.Stdout, "Available templates:")
		for _, item := range projectTemplates {
			fmt.Fprintf(a.Stdout, "  %-10s %s\n", item.Name, item.Description)
		}
		return 0
	}
	if templateSet && strings.TrimSpace(templateName) == "" {
		return a.fail(fmt.Errorf("--template requires a value"))
	}
	if templateName == "" {
		templateName = "minimal"
	}
	projectTemplate, ok := findProjectTemplate(templateName)
	if !ok {
		return a.fail(fmt.Errorf("unknown template %q; available: %s", templateName, strings.Join(listProjectTemplateNames(), ", ")))
	}
	if directory == "" {
		directory = "."
	}
	absolute, err := filepath.Abs(directory)
	if err != nil {
		return a.fail(err)
	}
	if module == "" {
		module = defaultModulePath(absolute)
	}
	packageName := templatePackageName(module, absolute)
	defaultConfig, err := fgoflags.LoadDefaultConfig()
	if err != nil {
		return a.fail(err)
	}
	files, err := renderProjectTemplate(projectTemplate.Name, module, packageName, defaultConfig)
	if err != nil {
		return a.fail(err)
	}
	if err := os.MkdirAll(absolute, 0o755); err != nil {
		return a.fail(err)
	}
	for _, relative := range sortedTemplatePaths(files) {
		target := filepath.Join(absolute, relative)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return a.fail(err)
		}
		if _, err := os.Stat(target); os.IsNotExist(err) {
			if err := os.WriteFile(target, files[relative], 0o644); err != nil {
				return a.fail(err)
			}
			fmt.Fprintf(a.Stdout, "created %s\n", target)
		} else if err != nil {
			return a.fail(err)
		} else {
			fmt.Fprintf(a.Stdout, "kept existing %s\n", target)
		}
	}
	if err := ensureGitignore(absolute, projectTemplate.Gitignore); err != nil {
		return a.fail(err)
	}
	fmt.Fprintln(a.Stdout, projectTemplate.NextHint)
	return 0
}

/// Agent:::commandBuild generate .gengo and run go build
func (a *App) commandBuild(ctx context.Context, options GlobalOptions, args []string) int {
	project, build, err := a.prepareForBuild(ctx, options)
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
	project, build, err := a.prepareForBuild(ctx, options)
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

/// Agent:::resolveNestedProjectRoot detect a standalone module target passed to fgo run
func resolveNestedProjectRoot(cwd, packageArg string, options GlobalOptions) (string, bool) {
	if options.Root != "" || packageArg == "" || packageArg == "." || strings.Contains(packageArg, "...") {
		return "", false
	}
	target := packageArg
	if !filepath.IsAbs(target) {
		target = filepath.Join(cwd, target)
	}
	absolute, err := filepath.Abs(target)
	if err != nil {
		return "", false
	}
	current, err := filepath.Abs(cwd)
	if err != nil || absolute == current {
		return "", false
	}
	info, err := os.Stat(absolute)
	if err != nil || !info.IsDir() {
		return "", false
	}
	if modInfo, err := os.Stat(filepath.Join(absolute, "go.mod")); err != nil || modInfo.IsDir() {
		return "", false
	}
	return absolute, true
}

/// Agent:::commandRun run a fgo.json task or generate, build and execute a package
func (a *App) commandRun(ctx context.Context, options GlobalOptions, args []string) int {
	programArgs := []string{}
	commandArgs := args
	for index, arg := range args {
		if arg == "--" {
			commandArgs = args[:index]
			programArgs = args[index+1:]
			break
		}
	}
	if len(commandArgs) == 1 && commandArgs[0] == "--list" {
		if len(programArgs) > 0 {
			return a.fail(fmt.Errorf("fgo run --list accepts no arguments"))
		}
		return a.listProjectTasks(options)
	}
	if len(commandArgs) > 1 {
		return a.fail(fmt.Errorf("fgo run accepts one package or task before '--'"))
	}
	packageArg := "."
	if len(commandArgs) == 1 {
		taskName := commandArgs[0]
		manifestPath, scripts, found, err := a.findRunTask(options, taskName)
		if err != nil {
			return a.fail(err)
		}
		if found {
			if len(programArgs) > 0 {
				return a.fail(fmt.Errorf("task %q does not accept arguments", taskName))
			}
			return a.runTask(ctx, options, manifestPath, scripts, taskName) // execute fgo.json task
		}
		packageArg = taskName
	}

	nestedRoot := ""
	if root, ok := resolveNestedProjectRoot(a.Cwd, packageArg, options); ok {
		nestedRoot = root
		options.Root = root
		packageArg = "."
	}
	project, build, err := a.prepareForBuild(ctx, options)
	if err != nil {
		return a.fail(err)
	}
	a.printBuild(build)
	runDir := build.Dir
	programCwd := a.Cwd
	if nestedRoot == "" {
		runDir, err = a.shadowWorkingDir(project, build)
		if err != nil {
			return a.fail(err)
		}
	} else {
		programCwd = nestedRoot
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
	code, err := a.Runner.RunBinary(ctx, binaryPath, programCwd, programArgs, a.Stdout, a.Stderr) // run in target project root for nested modules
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
			if rule, ok := plan.AliasRules[member]; ok {
				fmt.Fprintf(a.Stdout, "  Rule: %s (%s)\n", rule.Text, rule.Source())
			} else if original != member {
				if rule, ok := plan.MemberRules[original]; ok {
					fmt.Fprintf(a.Stdout, "  Rule: %s (%s)\n", rule.Text, rule.Source())
				} else {
					fmt.Fprintln(a.Stdout, "  Rule: none")
				}
			} else if rule, ok := plan.MemberRules[original]; ok {
				fmt.Fprintf(a.Stdout, "  Rule: %s (%s)\n", rule.Text, rule.Source())
			} else {
				fmt.Fprintln(a.Stdout, "  Rule: none (formal name kept)")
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
	fmt.Fprintf(a.Stdout, "fgo %s (build %s, %s %s/%s), itsmygo tables: %d\n", Version, effectiveBuildTimestamp(), runtime.Version(), runtime.GOOS, runtime.GOARCH, tableCount)
	return 0
}

/// Agent:::effectiveBuildTimestamp return linker timestamp or executable modification time
func effectiveBuildTimestamp() string {
	if timestamp := strings.TrimSpace(BuildTimestamp); timestamp != "" {
		return timestamp
	}
	executable, err := os.Executable()
	if err != nil {
		return "unknown"
	}
	info, err := os.Stat(executable)
	if err != nil {
		return "unknown"
	}
	return info.ModTime().UTC().Format(time.RFC3339)
}

/// Agent:::prepare discover the project, load tables and build the shadow tree
func (a *App) prepare(options GlobalOptions) (*shadow.Project, *shadow.Build, error) {
	project, registry, err := a.discoverProject(options)
	if err != nil {
		return nil, nil, err
	}
	return a.prepareDiscovered(project, registry, options)
}

/// Agent:::prepareForBuild check dependencies and build the shadow tree
func (a *App) prepareForBuild(ctx context.Context, options GlobalOptions) (*shadow.Project, *shadow.Build, error) {
	project, registry, err := a.discoverProject(options)
	if err != nil {
		return nil, nil, err
	}
	if err := a.ensureDependencies(ctx, project, registry); err != nil {
		return nil, nil, err
	}
	return a.prepareDiscovered(project, registry, options)
}

/// Agent:::prepareDiscovered load config and build the shadow tree
func (a *App) prepareDiscovered(project *shadow.Project, registry *itsmygo.Registry, options GlobalOptions) (*shadow.Project, *shadow.Build, error) {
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
func ensureGitignore(directory string, needed []string) error {
	path := filepath.Join(directory, ".gitignore")
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	text := string(data)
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
