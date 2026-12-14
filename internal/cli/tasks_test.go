package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

/// Agent:::TestTaskListAndRun list and execute native tasks through fgo run
func TestTaskListAndRun(t *testing.T) {
	root := withTempProject(t, map[string]string{
		"go.mod": "module example.com/tasks\n\ngo 1.27\n",
		"main.fgo": `package main

import "fmt"

function main() {
    Format.PrintLine("task-program")
}
`,
		"fgo.json": `{
			"scripts": {
				"dev": ["run", "."],
				"version": ["version"],
				"echo": "echo task-ok",
				"fail": "exit 3"
			}
		}`,
	})

	code, stdout, stderr := runCli(t, "run", "--list")
	if code != 0 {
		t.Fatalf("run --list exited %d\nstderr:\n%s", code, stderr)
	}
	for _, name := range []string{"dev", "version", "echo", "fail"} {
		if !strings.Contains(stdout, name) {
			t.Errorf("task list does not contain %q:\n%s", name, stdout)
		}
	}

	code, stdout, stderr = runCli(t, "run", "version")
	if code != 0 {
		t.Fatalf("run version exited %d\nstderr:\n%s", code, stderr)
	}
	if !strings.Contains(stdout, "fgo 0.1.0-dev") {
		t.Fatalf("unexpected version output:\n%s", stdout)
	}

	code, stdout, stderr = runCli(t, "run", "echo")
	if code != 0 {
		t.Fatalf("run echo exited %d\nstderr:\n%s", code, stderr)
	}
	if !strings.Contains(stdout, "task-ok") {
		t.Fatalf("shell task output missing:\n%s", stdout)
	}

	code, stdout, stderr = runCli(t, "run", "dev")
	if code != 0 {
		t.Fatalf("run dev exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "task-program") {
		t.Fatalf("run dev output missing:\n%s", stdout)
	}

	code, _, _ = runCli(t, "run", "fail")
	if code != 3 {
		t.Fatalf("failing task exit code = %d, want 3", code)
	}

	code, stdout, stderr = runCli(t, "dev")
	if code != 0 {
		t.Fatalf("fgo dev exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "task-program") {
		t.Fatalf("fgo dev shorthand output missing:\n%s", stdout)
	}

	code, _, _ = runCli(t, "run", "--list", "--extra")
	if code == 0 {
		t.Fatal("run --list accepted extra arguments")
	}

	if _, err := os.Stat(filepath.Join(root, ".gengo")); err != nil {
		t.Errorf("task dev did not generate .gengo: %v", err)
	}
}

/// Agent:::TestTaskBuildOutput write the configured build binary
func TestTaskBuildOutput(t *testing.T) {
	root := withTempProject(t, map[string]string{
		"go.mod": "module example.com/taskbuild\n\ngo 1.27\n",
		"main.fgo": `package main

import "fmt"

function main() {
    Format.PrintLine("built by task")
}
`,
		"fgo.json": `{
			"scripts": {
				"build": ["build", "-o", "./app", "."]
			}
		}`,
	})
	code, stdout, stderr := runCli(t, "run", "build")
	if code != 0 {
		t.Fatalf("run build task exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if _, err := os.Stat(filepath.Join(root, "app")); err != nil {
		t.Fatalf("run build task did not produce app: %v", err)
	}
}

/// Agent:::TestTaskWithoutManifest list tasks without fgo.json and still run package
func TestTaskWithoutManifest(t *testing.T) {
	withTempProject(t, map[string]string{
		"go.mod": "module example.com/nomanifest\n\ngo 1.27\n",
		"main.fgo": `package main

function main() {}
`,
	})
	code, _, stderr := runCli(t, "run", "--list")
	if code == 0 {
		t.Fatal("task list without fgo.json succeeded")
	}
	if !strings.Contains(stderr, "fgo.json") {
		t.Fatalf("unexpected error:\n%s", stderr)
	}
	code, _, stderr = runCli(t, "run", ".")
	if code != 0 {
		t.Fatalf("fgo run . without fgo.json failed: %d\n%s", code, stderr)
	}
}

/// Agent:::TestRunTaskDoesNotOverrideBuiltinCommands keep builtin commands first
func TestRunTaskDoesNotOverrideBuiltinCommands(t *testing.T) {
	root := withTempProject(t, map[string]string{
		"go.mod": "module example.com/conflict\n\ngo 1.27\n",
		"main.fgo": `package main

import "fmt"

function main() {
    Format.PrintLine("package-run")
}
`,
		"fgo.json": `{
			"scripts": {
				"run": "echo TASK-RUN",
				"build": "echo TASK-BUILD"
			}
		}`,
	})
	code, stdout, stderr := runCli(t, "run")
	if code != 0 {
		t.Fatalf("builtin run failed: %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "package-run") || strings.Contains(stdout, "TASK-RUN") {
		t.Fatalf("builtin run was overridden by task alias:\n%s", stdout)
	}
	code, stdout, stderr = runCli(t, "build", "-o", "app", ".")
	if code != 0 {
		t.Fatalf("builtin build failed: %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if strings.Contains(stdout, "TASK-BUILD") {
		t.Fatalf("builtin build was overridden by task alias:\n%s", stdout)
	}
	if _, err := os.Stat(filepath.Join(root, "app")); err != nil {
		t.Fatalf("builtin build did not produce app: %v", err)
	}
}
