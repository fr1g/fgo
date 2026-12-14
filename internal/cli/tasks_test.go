package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

/// Agent:::TestTaskListAndRun list and execute native tasks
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

	code, stdout, stderr := runCli(t, "task")
	if code != 0 {
		t.Fatalf("task list exited %d\nstderr:\n%s", code, stderr)
	}
	for _, name := range []string{"dev", "version", "echo", "fail"} {
		if !strings.Contains(stdout, name) {
			t.Errorf("task list does not contain %q:\n%s", name, stdout)
		}
	}

	code, stdout, stderr = runCli(t, "task", "version")
	if code != 0 {
		t.Fatalf("task version exited %d\nstderr:\n%s", code, stderr)
	}
	if !strings.Contains(stdout, "fgo 0.1.0-dev") {
		t.Fatalf("unexpected version output:\n%s", stdout)
	}

	code, stdout, stderr = runCli(t, "task", "echo")
	if code != 0 {
		t.Fatalf("task echo exited %d\nstderr:\n%s", code, stderr)
	}
	if !strings.Contains(stdout, "task-ok") {
		t.Fatalf("shell task output missing:\n%s", stdout)
	}

	code, stdout, stderr = runCli(t, "task", "dev")
	if code != 0 {
		t.Fatalf("task dev exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "task-program") {
		t.Fatalf("task dev output missing:\n%s", stdout)
	}

	code, _, _ = runCli(t, "task", "fail")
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

	code, _, stderr = runCli(t, "task", "missing")
	if code == 0 {
		t.Fatal("unknown task succeeded")
	}
	if !strings.Contains(stderr, "unknown task") {
		t.Fatalf("unexpected error:\n%s", stderr)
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
	code, stdout, stderr := runCli(t, "task", "build")
	if code != 0 {
		t.Fatalf("task build exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if _, err := os.Stat(filepath.Join(root, "app")); err != nil {
		t.Fatalf("task build did not produce app: %v", err)
	}
}

/// Agent:::TestTaskWithoutManifest report a missing fgo.json
func TestTaskWithoutManifest(t *testing.T) {
	withTempProject(t, map[string]string{
		"go.mod": "module example.com/nomanifest\n\ngo 1.27\n",
		"main.fgo": `package main

function main() {}
`,
	})
	code, _, stderr := runCli(t, "task", "dev")
	if code == 0 {
		t.Fatal("task without fgo.json succeeded")
	}
	if !strings.Contains(stderr, "fgo.json") {
		t.Fatalf("unexpected error:\n%s", stderr)
	}
}
