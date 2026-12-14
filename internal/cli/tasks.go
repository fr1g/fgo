package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
)

// taskManifest is the fgo.json project task file.
type taskManifest struct {
	Scripts map[string]json.RawMessage `json:"scripts"`
}

// taskScript is either a shell command string or an FGO subcommand argv list.
type taskScript struct {
	Command string
	Args    []string
}

/// Agent:::findTaskManifest locate fgo.json from a root or the current directory
func findTaskManifest(root string) (string, error) {
	if root != "" {
		absolute, err := filepath.Abs(root)
		if err != nil {
			return "", err
		}
		path := filepath.Join(absolute, "fgo.json")
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path, nil
		}
		return "", fmt.Errorf("no fgo.json found in %s", absolute)
	}
	current, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		path := filepath.Join(current, "fgo.json")
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path, nil
		}
		parent := filepath.Dir(current)
		if parent == current {
			return "", fmt.Errorf("no fgo.json found; run fgo init or create one beside go.mod")
		}
		current = parent
	}
}

/// Agent:::loadTaskScripts parse the scripts map from fgo.json
func loadTaskScripts(manifestPath string) (map[string]taskScript, error) {
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return nil, err
	}
	var manifest taskManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, fmt.Errorf("parse %s: %w", manifestPath, err)
	}
	scripts := make(map[string]taskScript, len(manifest.Scripts))
	for name, raw := range manifest.Scripts {
		if strings.TrimSpace(name) == "" {
			return nil, fmt.Errorf("%s: empty task name", manifestPath)
		}
		var command string
		if err := json.Unmarshal(raw, &command); err == nil {
			if strings.TrimSpace(command) == "" {
				return nil, fmt.Errorf("%s: task %q has an empty command", manifestPath, name)
			}
			scripts[name] = taskScript{Command: command}
			continue
		}
		var args []string
		if err := json.Unmarshal(raw, &args); err == nil && len(args) > 0 {
			scripts[name] = taskScript{Args: args}
			continue
		}
		return nil, fmt.Errorf("%s: task %q must be a string or a non-empty string array", manifestPath, name)
	}
	return scripts, nil
}

/// Agent:::listProjectTasks list tasks from the nearest fgo.json
func (a *App) listProjectTasks(options GlobalOptions) int {
	manifestPath, err := findTaskManifest(options.Root)
	if err != nil {
		return a.fail(err)
	}
	scripts, err := loadTaskScripts(manifestPath)
	if err != nil {
		return a.fail(err)
	}
	a.listTasks(manifestPath, scripts)
	return 0
}

/// Agent:::findRunTask look up a task name for fgo run
func (a *App) findRunTask(options GlobalOptions, name string) (string, map[string]taskScript, bool, error) {
	if name == "" || name == "." || name == ".." || strings.HasPrefix(name, ".") || strings.ContainsAny(name, `/\`) {
		return "", nil, false, nil
	}
	manifestPath, err := findTaskManifest(options.Root)
	if err != nil {
		return "", nil, false, nil
	}
	scripts, err := loadTaskScripts(manifestPath)
	if err != nil {
		return "", nil, false, err
	}
	if _, ok := scripts[name]; !ok {
		return "", nil, false, nil
	}
	return manifestPath, scripts, true, nil
}

/// Agent:::tryTaskFallback run a script when a non-built-in command matches it
func (a *App) tryTaskFallback(ctx context.Context, options GlobalOptions, name string) (bool, int) {
	manifestPath, err := findTaskManifest(options.Root)
	if err != nil {
		return false, 0
	}
	scripts, err := loadTaskScripts(manifestPath)
	if err != nil {
		return true, a.fail(err)
	}
	if _, ok := scripts[name]; !ok {
		return false, 0
	}
	return true, a.runTask(ctx, options, manifestPath, scripts, name)
}

/// Agent:::runTask execute a named task from an already loaded manifest
func (a *App) runTask(ctx context.Context, options GlobalOptions, manifestPath string, scripts map[string]taskScript, name string) int {
	script, ok := scripts[name]
	if !ok {
		available := make([]string, 0, len(scripts))
		for scriptName := range scripts {
			available = append(available, scriptName)
		}
		sort.Strings(available)
		return a.fail(fmt.Errorf("unknown task %q; available: %s", name, strings.Join(available, ", ")))
	}
	manifestDir := filepath.Dir(manifestPath)
	if script.Command != "" {
		return a.runShellTask(ctx, manifestDir, name, script.Command)
	}
	if len(script.Args) == 0 {
		return a.fail(fmt.Errorf("task %q has no command", name))
	}
	if script.Args[0] == "run" && len(script.Args) >= 2 {
		candidate := script.Args[1]
		if !strings.HasPrefix(candidate, ".") && !strings.ContainsAny(candidate, `/\`) {
			if _, exists := scripts[candidate]; exists {
				return a.fail(fmt.Errorf("task %q cannot invoke task %q via run recursively", name, candidate))
			}
		}
	}

	tableDir := ""
	if options.TableDir != "" {
		if absolute, err := filepath.Abs(options.TableDir); err == nil {
			tableDir = absolute
		}
	}
	gengoDir := ""
	if options.GengoDir != "" {
		if absolute, err := filepath.Abs(options.GengoDir); err == nil {
			gengoDir = absolute
		}
	}

	originalDir, err := os.Getwd()
	if err != nil {
		return a.fail(err)
	}
	if err := os.Chdir(manifestDir); err != nil {
		return a.fail(err)
	}
	defer os.Chdir(originalDir)

	inner := make([]string, 0, len(script.Args)+4)
	if options.Verbose {
		inner = append(inner, "-v")
	}
	if tableDir != "" {
		inner = append(inner, "--itsmygo", tableDir)
	}
	if gengoDir != "" {
		inner = append(inner, "--gengo", gengoDir)
	}
	inner = append(inner, script.Args...)
	return Run(inner, a.Stdout, a.Stderr)
}

/// Agent:::runShellTask execute a string task through the platform shell
func (a *App) runShellTask(ctx context.Context, dir, name, command string) int {
	shell := "sh"
	shellArgs := []string{"-c", command}
	if runtime.GOOS == "windows" {
		shell = os.Getenv("COMSPEC")
		if shell == "" {
			shell = "cmd.exe"
		}
		shellArgs = []string{"/C", command}
	}
	process := exec.CommandContext(ctx, shell, shellArgs...)
	process.Dir = dir
	process.Stdin = os.Stdin
	process.Stdout = a.Stdout
	process.Stderr = a.Stderr
	process.Env = taskEnvironment(dir, name)
	if err := process.Run(); err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			return exit.ExitCode()
		}
		return a.fail(err)
	}
	return 0
}

/// Agent:::taskEnvironment prepare environment variables for shell tasks
func taskEnvironment(root, name string) []string {
	executable, _ := os.Executable()
	executableDir := filepath.Dir(executable)
	environment := make([]string, 0, len(os.Environ())+3)
	pathValue := ""
	for _, entry := range os.Environ() {
		switch {
		case strings.HasPrefix(entry, "PATH="):
			pathValue = strings.TrimPrefix(entry, "PATH=")
		case strings.HasPrefix(entry, "FGO_TASK="), strings.HasPrefix(entry, "FGO_TASK_ROOT="):
			continue
		default:
			environment = append(environment, entry)
		}
	}
	if executableDir != "" {
		if pathValue == "" {
			pathValue = executableDir
		} else {
			pathValue = executableDir + string(os.PathListSeparator) + pathValue
		}
	}
	if pathValue != "" {
		environment = append(environment, "PATH="+pathValue)
	}
	environment = append(environment, "FGO_TASK="+name, "FGO_TASK_ROOT="+root)
	return environment
}

/// Agent:::listTasks print available tasks and their commands
func (a *App) listTasks(manifestPath string, scripts map[string]taskScript) {
	fmt.Fprintf(a.Stdout, "Available tasks in %s:\n", manifestPath)
	if len(scripts) == 0 {
		fmt.Fprintln(a.Stdout, "  (none)")
		return
	}
	names := make([]string, 0, len(scripts))
	for name := range scripts {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		script := scripts[name]
		if script.Command != "" {
			fmt.Fprintf(a.Stdout, "  %-12s %s\n", name, script.Command)
			continue
		}
		quoted := make([]string, 0, len(script.Args))
		for _, arg := range script.Args {
			if strings.ContainsAny(arg, " \t\"'") {
				quoted = append(quoted, strconv.Quote(arg))
			} else {
				quoted = append(quoted, arg)
			}
		}
		fmt.Fprintf(a.Stdout, "  %-12s fgo %s\n", name, strings.Join(quoted, " "))
	}
}
