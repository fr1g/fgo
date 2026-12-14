package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

/// Agent:::withTempProject create a temporary module and enter it
func withTempProject(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, content := range files {
		target := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(old) })
	t.Setenv("GOCACHE", filepath.Join(t.TempDir(), "gocache"))
	return root
}

/// Agent:::runCli call the CLI with captured output
func runCli(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := Run(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

/// Agent:::TestEndToEnd run, test, explain and clean a demo project
func TestEndToEnd(t *testing.T) {
	mainSource := strings.Join([]string{
		"package main",
		"",
		"import (",
		`    "fmt"`,
		`    "strconv"`,
		`    "strings"`,
		")",
		"",
		"@`",
		"func raw() int {",
		"    value := 2",
		"    return value",
		"}",
		"`@",
		"",
		"function main() {",
		`    let name = String.ToUpper("fgo")`,
		`    let number, err = Text.ToInteger("40")`,
		"    if err != null {",
		"        panic(err)",
		"    }",
		"    Format.PrintLine(name, number+raw())",
		"}",
		"",
	}, "\n")
	testSource := strings.Join([]string{
		"package main",
		"",
		`import "testing"`,
		"",
		"function TestRaw(t: *testing.T) {",
		"    if raw() != 2 {",
		`        t.Fatal("raw() changed")`,
		"    }",
		"}",
		"",
	}, "\n")

	root := withTempProject(t, map[string]string{
		"go.mod":        "module example.com/demo\n\ngo 1.27\n",
		"main.fgo":      mainSource,
		"main_test.fgo": testSource,
	})

	code, stdout, stderr := runCli(t, "run", ".")
	if code != 0 {
		t.Fatalf("fgo run exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "FGO 42") {
		t.Fatalf("unexpected program output:\n%s", stdout)
	}
	if _, err := os.Stat(filepath.Join(root, ".gengo", "main_fgo.go")); err != nil {
		t.Fatalf("generated main file missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, ".gengo", "fgo_std", "fmt", "wrap.go")); err != nil {
		t.Fatalf("generated fmt wrapper missing: %v", err)
	}

	code, stdout, stderr = runCli(t, "test", ".")
	if code != 0 {
		t.Fatalf("fgo test exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "ok") {
		t.Fatalf("unexpected test output:\n%s", stdout)
	}

	code, stdout, stderr = runCli(t, "explain", "Text.ToInteger")
	if code != 0 {
		t.Fatalf("fgo explain exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	for _, fragment := range []string{"Text.ToInteger", "strconv.Atoi", "Atoi = ToInteger"} {
		if !strings.Contains(stdout, fragment) {
			t.Errorf("explain output does not contain %q:\n%s", fragment, stdout)
		}
	}

	code, stdout, stderr = runCli(t, "explain", "Text.ParseInt")
	if code != 0 {
		t.Fatalf("fgo explain ParseInt exited %d\nstderr:\n%s", code, stderr)
	}
	if !strings.Contains(stdout, "formal name kept") {
		t.Fatalf("formal name was not reported:\n%s", stdout)
	}

	code, _, stderr = runCli(t, "clean")
	if code != 0 {
		t.Fatalf("fgo clean exited %d\nstderr:\n%s", code, stderr)
	}
	if _, err := os.Stat(filepath.Join(root, ".gengo")); !os.IsNotExist(err) {
		t.Fatalf("shadow directory still exists: %v", err)
	}
}

/// Agent:::TestBuildOutputPath resolve -o against the caller
func TestBuildOutputPath(t *testing.T) {
	root := withTempProject(t, map[string]string{
		"go.mod": "module example.com/build\n\ngo 1.27\n",
		"main.fgo": `package main

import "fmt"

function main() {
    Format.PrintLine("built")
}
`,
	})
	code, stdout, stderr := runCli(t, "build", "-o", "program", ".")
	if code != 0 {
		t.Fatalf("fgo build exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if _, err := os.Stat(filepath.Join(root, "program")); err != nil {
		t.Fatalf("binary was not written to caller directory: %v", err)
	}
}

/// Agent:::TestDefineRejectedThroughCli report := errors from the CLI
func TestDefineRejectedThroughCli(t *testing.T) {
	withTempProject(t, map[string]string{
		"go.mod": "module example.com/bad\n\ngo 1.27\n",
		"main.fgo": `package main

func main() {
    value := 1
    _ = value
}
`,
	})
	code, _, stderr := runCli(t, "transpile")
	if code == 0 {
		t.Fatal("transpile accepted :=")
	}
	if !strings.Contains(stderr, "use let") {
		t.Fatalf("unexpected error:\n%s", stderr)
	}
}

/// Agent:::TestInit create the default project skeleton
func TestInit(t *testing.T) {
	root := t.TempDir()
	projectDir := filepath.Join(root, "demo")
	code, stdout, stderr := runCli(t, "init", projectDir, "--module", "example.com/demo")
	if code != 0 {
		t.Fatalf("fgo init exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	for _, name := range []string{"go.mod", "main.fgo", ".gitignore", "fgo.json"} {
		if _, err := os.Stat(filepath.Join(projectDir, name)); err != nil {
			t.Errorf("%s was not created: %v", name, err)
		}
	}
	mainSource, err := os.ReadFile(filepath.Join(projectDir, "main.fgo"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(mainSource), "let ") {
		t.Error("main.fgo does not use let")
	}
	gitignore, err := os.ReadFile(filepath.Join(projectDir, ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(gitignore), ".gengo/") {
		t.Error(".gitignore does not ignore .gengo/")
	}
	if !strings.Contains(string(gitignore), "/app") {
		t.Error(".gitignore does not ignore /app")
	}

	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(projectDir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(old) })
	t.Setenv("GOCACHE", filepath.Join(t.TempDir(), "gocache"))
	code, stdout, stderr = runCli(t, "run", ".")
	if code != 0 {
		t.Fatalf("generated project failed to run (%d)\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "Hello, FGO!") {
		t.Fatalf("unexpected generated project output:\n%s", stdout)
	}

	code, stdout, stderr = runCli(t, "run", "dev")
	if code != 0 {
		t.Fatalf("fgo run dev failed (%d)\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "Hello, FGO!") {
		t.Fatalf("unexpected task dev output:\n%s", stdout)
	}
}

/// Agent:::TestRunProgramArgsAndCwd preserve program cwd and arguments
func TestRunProgramArgsAndCwd(t *testing.T) {
	root := withTempProject(t, map[string]string{
		"go.mod": "module example.com/runargs\n\ngo 1.27\n",
		"main.fgo": `package main

import (
    "fmt"
    "os"
)

function main() {
    let cwd, err = OS.GetWorkingDirectory()
    if err != null {
        panic(err)
    }
    let args = OS.Args
    Format.PrintLine(cwd)
    Format.PrintLine(args[1:])
}
`,
	})
	code, stdout, stderr := runCli(t, "run", ".", "--", "one", "two")
	if code != 0 {
		t.Fatalf("fgo run exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	lines := strings.Split(strings.TrimSpace(stdout), "\n")
	if len(lines) != 2 {
		t.Fatalf("unexpected program output:\n%s", stdout)
	}
	expectedCwd, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	actualCwd, err := filepath.EvalSymlinks(strings.TrimSpace(lines[0]))
	if err != nil {
		t.Fatalf("program cwd is not a real path: %v\n%s", err, stdout)
	}
	if actualCwd != expectedCwd {
		t.Errorf("program cwd = %q, want %q", actualCwd, expectedCwd)
	}
	if strings.TrimSpace(lines[1]) != "[one two]" {
		t.Errorf("program arguments were not passed:\n%s", stdout)
	}
}

/// Agent:::TestCompileErrorsMapToFgoLine use //line for source diagnostics
func TestCompileErrorsMapToFgoLine(t *testing.T) {
	withTempProject(t, map[string]string{
		"go.mod": "module example.com/line\n\ngo 1.27\n",
		"main.fgo": `package main

import "fmt"

function main() {
    var value: int = "not an int"
    Format.PrintLine(value)
}
`,
	})
	code, _, stderr := runCli(t, "build", ".")
	if code == 0 {
		t.Fatal("build unexpectedly succeeded")
	}
	if !strings.Contains(stderr, "main.fgo:6") {
		t.Fatalf("compiler error does not point at main.fgo:6:\n%s", stderr)
	}
}

/// Agent:::TestCatchEndToEnd compile and run catch sugar
func TestCatchEndToEnd(t *testing.T) {
	root := withTempProject(t, map[string]string{
		"go.mod": "module example.com/catch\n\ngo 1.27\n",
		"main.fgo": `package main

import (
    "fmt"
    "strconv"
)

function main() {
    let value = Text.ToInteger("bad")
    catch value as err {
        Format.PrintLine("caught:", err)
    }
    let ok = Text.ToInteger("40")
    catch ok as err {
        panic(err)
    }
    catch failOnly() as onlyErr {
        Format.PrintLine("caught-only:", onlyErr)
    }
    Format.PrintLine(value, ok)
}

function failOnly() throws {
    return Format.ErrorFormat("only-error")
}
`,
	})
	code, stdout, stderr := runCli(t, "run", ".")
	if code != 0 {
		t.Fatalf("fgo run exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "caught:") || !strings.Contains(stdout, "caught-only: only-error") || !strings.Contains(stdout, "0 40") {
		t.Fatalf("unexpected catch output:\n%s", stdout)
	}
	generated, err := os.ReadFile(filepath.Join(root, ".gengo", "main_fgo.go"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(generated)
	for _, fragment := range []string{"value, err := fgo_strconv.ToInteger(\"bad\")", "if err != nil {", "ok, err := fgo_strconv.ToInteger(\"40\")", "if onlyErr := failOnly(); onlyErr != nil {"} {
		if !strings.Contains(text, fragment) {
			t.Errorf("generated source does not contain %q\n%s", fragment, text)
		}
	}
}

/// Agent:::TestConditionalSyntaxEndToEnd compile and run ?? and ternary sugar
func TestConditionalSyntaxEndToEnd(t *testing.T) {
	withTempProject(t, map[string]string{
		"go.mod": "module example.com/conditional\n\ngo 1.27\n",
		"main.fgo": `package main

import "fmt"

function fallback() returns int[] {
    return int[]{9}
}

function main() {
    var values: int[] = null
    let chosen = values ?? fallback()
    Format.PrintLine(chosen[0])

    values = int[]{3}
    let chosen2 = values ?? fallback()
    Format.PrintLine(chosen2[0])

    var string label = true ? "yes" : "no"
    Format.PrintLine(label)

    var number: int = false ? 1 : 2
    Format.PrintLine(number)

    var string pick = number == 2 ? "two" : "other"
    Format.PrintLine(pick)
}
`,
	})
	code, stdout, stderr := runCli(t, "run", ".")
	if code != 0 {
		t.Fatalf("fgo run exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	for _, line := range []string{"9", "3", "yes", "2", "two"} {
		if !strings.Contains(stdout, line) {
			t.Fatalf("unexpected conditional output missing %q:\n%s", line, stdout)
		}
	}
}

/// Agent:::TestReturnsAndCatch combine return sugar with catch
func TestReturnsAndCatch(t *testing.T) {
	root := withTempProject(t, map[string]string{
		"go.mod": "module example.com/returns\n\ngo 1.27\n",
		"main.fgo": `package main

import (
    "fmt"
    "strconv"
)

function parse(text: string) returns int throwable {
    return from Text.ToInteger(text)
}

function pair() returns (int, string) {
    return 2, "two"
}

function ping() throwable {
    return null
}

function notify() void throwable {
    return null
}

function noResult() void {
}

function noResultReturns() returns {
}

function main() {
    let value = parse("bad")
    catch value as err {
        Format.PrintLine("caught", value)
    }
    let ok = parse("41")
    catch ok as err {
        panic(err)
    }
    let n, text = pair()
    ping()
    notify()
    noResult()
    noResultReturns()
    Format.PrintLine(ok+1, n, text)
}
`,
	})
	code, stdout, stderr := runCli(t, "run", ".")
	if code != 0 {
		t.Fatalf("fgo run exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "caught 0") || !strings.Contains(stdout, "42 2 two") {
		t.Fatalf("unexpected output:\n%s", stdout)
	}
	generated, err := os.ReadFile(filepath.Join(root, ".gengo", "main_fgo.go"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(generated)
	for _, fragment := range []string{"func parse(text string)", "(int, error)", "func pair()", "(int, string)", "func ping()", "func notify()", "func noResult()", "func noResultReturns()"} {
		if !strings.Contains(text, fragment) {
			t.Errorf("generated source does not contain %q\n%s", fragment, text)
		}
	}
}

/// Agent:::TestRawOriginalImport end-to-end raw fmt.Println support
func TestRawOriginalImport(t *testing.T) {
	withTempProject(t, map[string]string{
		"go.mod": "module example.com/rawimport\n\ngo 1.27\n",
		"main.fgo": strings.Join([]string{
			"package main",
			"",
			`import "fmt"`,
			"",
			"function main() {",
			"\tFormat.PrintLine(\"fgo line\")",
			"\t@`",
			"\tfmt.Println(\"raw line\")",
			"\t`@",
			"}",
			"",
		}, "\n"),
	})
	code, stdout, stderr := runCli(t, "run", ".")
	if code != 0 {
		t.Fatalf("fgo run exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "fgo line") || !strings.Contains(stdout, "raw line") {
		t.Fatalf("unexpected output:\n%s", stdout)
	}
}

/// Agent:::TestRawOnlyOriginalImport allow a table package used only by raw code
func TestRawOnlyOriginalImport(t *testing.T) {
	withTempProject(t, map[string]string{
		"go.mod": "module example.com/rawonly\n\ngo 1.27\n",
		"main.fgo": strings.Join([]string{
			"package main",
			"",
			`import "fmt"`,
			"",
			"function main() {",
			"\t@`",
			"\tfmt.Println(\"raw only\")",
			"\t`@",
			"}",
			"",
		}, "\n"),
	})
	code, stdout, stderr := runCli(t, "run", ".")
	if code != 0 {
		t.Fatalf("fgo run exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "raw only") {
		t.Fatalf("unexpected output:\n%s", stdout)
	}
}

/// Agent:::TestThrowsReturnAutoNilEndToEnd compile auto nil and explicit error returns
func TestThrowsReturnAutoNilEndToEnd(t *testing.T) {
	withTempProject(t, map[string]string{
		"go.mod": "module example.com/returnnil\n\ngo 1.27\n",
		"main.fgo": `package main

import "fmt"

function get() returns (value: string) throws err {
    return "value-ok"
}

function fail() returns (value: string) throws err {
    return "fallback", Format.ErrorFormat("boom")
}

function main() {
    let value = get()
    catch value as err {
        panic(err)
    }
    Format.PrintLine(value)
    let bad = fail()
    catch bad as badErr {
        Format.PrintLine("caught:", badErr, bad)
    }
}
`,
	})
	code, stdout, stderr := runCli(t, "run", ".")
	if code != 0 {
		t.Fatalf("fgo run exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "value-ok") || !strings.Contains(stdout, "caught: boom fallback") {
		t.Fatalf("unexpected output:\n%s", stdout)
	}
}

/// Agent:::TestNamedThrowableEndToEnd use named error results in FGO code
func TestNamedThrowableEndToEnd(t *testing.T) {
	root := withTempProject(t, map[string]string{
		"go.mod": "module example.com/namedthrow\n\ngo 1.27\n",
		"main.fgo": `package main

import (
    "errors"
    "fmt"
    "strconv"
)

function parse(text: string) returns (int) throwable parseErr {
    let value, err = Text.ToInteger(text)
    parseErr = err
    return value, parseErr
}

function makeValue() returns (value: string) throwable err {
    value = "made"
    err = null
    return
}

function check(ok: bool) throwable failure {
    if !ok {
        failure = errors.New("bad state")
    }
    return
}

function main() {
    let bad = parse("bad")
    catch bad as err {
        Format.PrintLine("caught", bad)
    }
    let good = parse("42")
    catch good as err {
        panic(err)
    }
    let made, makeErr = makeValue()
    if makeErr != null {
        panic(makeErr)
    }
    let state = check(false)
    Format.PrintLine(good, made)
    Format.PrintLine(state)
}
`,
	})
	code, stdout, stderr := runCli(t, "run", ".")
	if code != 0 {
		t.Fatalf("fgo run exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "caught") || !strings.Contains(stdout, "42 made") || !strings.Contains(stdout, "bad state") {
		t.Fatalf("unexpected output:\n%s", stdout)
	}
	generated, err := os.ReadFile(filepath.Join(root, ".gengo", "main_fgo.go"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(generated)
	for _, fragment := range []string{"(___anonymous_return_value_1 int, parseErr error)", "(value string, err error)", "(failure error)"} {
		if !strings.Contains(text, fragment) {
			t.Errorf("generated source does not contain %q\n%s", fragment, text)
		}
	}
}

/// Agent:::TestExpressionSugarEndToEnd run is assertions and if using
func TestExpressionSugarEndToEnd(t *testing.T) {
	withTempProject(t, map[string]string{
		"go.mod": "module example.com/exprsugar\n\ngo 1.27\n",
		"main.fgo": `package main

import "fmt"

function main() {
    let boxed = any("hello")
    if boxed is string {
        Format.PrintLine("string")
    }

    var values: any = []int{1, 2}
    if values is int[] {
        Format.PrintLine("slice")
    }

    let ch = make(chan int, 1)
    ch <- 42
    if using (value, ok = <- ch) {
        Format.PrintLine("channel", value, ok)
    }
}
`,
	})
	code, stdout, stderr := runCli(t, "run", ".")
	if code != 0 {
		t.Fatalf("fgo run exited %d\\nstdout:\\n%s\\nstderr:\\n%s", code, stdout, stderr)
	}
	for _, fragment := range []string{"string", "slice", "channel 42 true"} {
		if !strings.Contains(stdout, fragment) {
			t.Errorf("unexpected output %q:\\n%s", fragment, stdout)
		}
	}
}

/// Agent:::TestUsingAndPredictEndToEnd run generalized using and predict
func TestUsingAndPredictEndToEnd(t *testing.T) {
	withTempProject(t, map[string]string{
		"go.mod": "module example.com/usingpredict\n\ngo 1.27\n",
		"main.fgo": `package main

import "fmt"

function main() {
    let values = map[string]int{"a": 1}
    if using (value, ok = values["a"]) {
        Format.PrintLine("map", value, ok)
    }

    predict {
        if using (recovered = recover()) {
            Format.PrintLine("recovered", recovered)
        }
    }

    panic("boom")
}
`,
	})
	code, stdout, stderr := runCli(t, "run", ".")
	if code != 0 {
		t.Fatalf("fgo run exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	for _, fragment := range []string{"map 1 true", "recovered boom"} {
		if !strings.Contains(stdout, fragment) {
			t.Errorf("unexpected output %q:\n%s", fragment, stdout)
		}
	}
}

/// Agent:::TestDestructuringEndToEnd run const/var/let destructuring
func TestDestructuringEndToEnd(t *testing.T) {
	withTempProject(t, map[string]string{
		"go.mod": "module example.com/destructure\n\ngo 1.27\n",
		"main.fgo": `package main

import "fmt"

const [left, right]: string = ["a", "b"]

function pair() returns (int, string) {
	return 1, "one"
}

function main() {
	let [first, second] = [10, "ten"]
	let [count, label: string] = [20, "twenty"]
	var [x, y]: int = [1, 2]
	let [p, q] = pair()
	Format.PrintLine(left, right, first, second, count, label, x, y, p, q)
}
`,
	})
	code, stdout, stderr := runCli(t, "run", ".")
	if code != 0 {
		t.Fatalf("fgo run exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "a b 10 ten 20 twenty 1 2 1 one") {
		t.Fatalf("unexpected output:\n%s", stdout)
	}
}

/// Agent:::TestFormalImportListEndToEnd resolve import { Format, String }
func TestFormalImportListEndToEnd(t *testing.T) {
	withTempProject(t, map[string]string{
		"go.mod": "module example.com/formalimport\n\ngo 1.27\n",
		"main.fgo": `package main

import {
	Format,
	String,
}

function main() {
	let name = String.ToUpper("fgo")
	Format.PrintLine(name)
}
`,
	})
	code, stdout, stderr := runCli(t, "run", ".")
	if code != 0 {
		t.Fatalf("fgo run exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "FGO") {
		t.Fatalf("unexpected output:\n%s", stdout)
	}
}

/// Agent:::TestMixedImportListEndToEnd mix FGO and native imports
func TestMixedImportListEndToEnd(t *testing.T) {
	withTempProject(t, map[string]string{
		"go.mod": "module example.com/mixedimport\n\ngo 1.27\n",
		"main.fgo": `package main

import {
	Format,
	@"strconv",
}

function main() {
	let value = Text.ToInteger("42")
	catch value as numberErr {
		panic(numberErr)
	}
	Format.PrintLine(value)
}
`,
	})
	code, stdout, stderr := runCli(t, "run", ".")
	if code != 0 {
		t.Fatalf("fgo run exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "42") {
		t.Fatalf("unexpected output:\n%s", stdout)
	}
}

/// Agent:::TestClassAndRestEndToEnd run fake class and rest/default destructuring
func TestClassAndRestEndToEnd(t *testing.T) {
	withTempProject(t, map[string]string{
		"go.mod": "module example.com/classrest\n\ngo 1.27\n",
		"main.fgo": `package main

import "fmt"

type Greeter interface {
	Greet() string
}

class Go {
	Name: string
	function Greet() returns (string) {
		return "hello " + self.Name
	}
}

class Saber servantof Go realize Greeter {
	Rank: int
	function Greet() returns (string) {
		return commandspell.Greet() + "!"
	}
}

function main() {
	let saber = NewSaber("Artoria", 1)
	let [first, second = 2] = [1]
	let [head, ...tail] = [3, 4, 5]
	Format.PrintLine(saber.Greet(), first, second, head, tail)
}
`,
	})
	code, stdout, stderr := runCli(t, "run", ".")
	if code != 0 {
		t.Fatalf("fgo run exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "hello Artoria! 1 2 3 [4 5]") {
		t.Fatalf("unexpected output:\n%s", stdout)
	}
}
