package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

/// Agent:::TestPureModeRunsAndBuildsFormalOnlyWrapper run pure FGO project
func TestPureModeRunsAndBuildsFormalOnlyWrapper(t *testing.T) {
	root := withTempProject(t, map[string]string{
		"go.mod":   "module example.com/puremode\n\ngo 1.27\n",
		"fgo.json": "{\n  \"mode\": \"pure\"\n}\n",
		"main.fgo": "package main\n\nimport {\n    Format\n}\n\nfunction main() {\n    Format.PrintLine(\"pure-ok\")\n}\n",
	})
	code, stdout, stderr := runCli(t, "run", ".")
	if code != 0 {
		t.Fatalf("pure run exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "pure-ok") {
		t.Fatalf("unexpected pure output:\n%s", stdout)
	}
	if strings.Contains(stderr, "pure mode") || strings.Contains(stderr, "learner mode") {
		t.Fatalf("pure mode unexpectedly warned:\n%s", stderr)
	}
	wrapper, err := os.ReadFile(filepath.Join(root, ".gengo", "fgo_std", "fmt", "wrap.go"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(wrapper)
	if !strings.Contains(text, "var PrintLine = src.Println") {
		t.Fatalf("pure wrapper lost renamed FGO symbol:\n%s", text)
	}
	if !strings.Contains(text, "var Scan = src.Scan") {
		t.Fatalf("pure wrapper lost formal kept symbol Scan:\n%s", text)
	}
	for _, forbidden := range []string{"var Print = src.Print", "var Scanf = src.Scanf", "type Stringer = src.Stringer"} {
		if strings.Contains(text, forbidden) {
			t.Errorf("pure wrapper still exports original Go name %q:\n%s", forbidden, text)
		}
	}
}

/// Agent:::TestClassReceiverModesEndToEnd run this and self receiver forms by mode
func TestClassReceiverModesEndToEnd(t *testing.T) {
	mainSource := strings.Join([]string{
		"package main",
		"",
		"import {",
		"    Format",
		"}",
		"",
		"class Greeter {",
		"    Name: string",
		"",
		"    function FromThis() returns (string) {",
		`        return "this " + this.Name`,
		"    }",
		"",
		"    function FromSelf() returns (string) {",
		`        return "self " + self.Name`,
		"    }",
		"",
		"    function FromTemplate() returns (string) {",
		"        return $`${this.Name}/${self.Name}`",
		"    }",
		"}",
		"",
		"function main() {",
		`    let greeter = new Greeter("FGO")`,
		"    Format.PrintLine(greeter.FromThis())",
		"    Format.PrintLine(greeter.FromSelf())",
		"    Format.PrintLine(greeter.FromTemplate())",
		"}",
		"",
	}, "\n")
	for _, testCase := range []struct {
		mode      string
		warnSelf  bool
		wantError string
	}{
		{"wild", false, ""},
		{"learner", true, ""},
		{"pure", false, "self is disabled"},
	} {
		t.Run(testCase.mode, func(t *testing.T) {
			root := withTempProject(t, map[string]string{
				"go.mod":   "module example.com/receiver\n\ngo 1.27\n",
				"fgo.json": "{\"mode\":\"" + testCase.mode + "\"}\n",
				"main.fgo": mainSource,
			})
			code, stdout, stderr := runCli(t, "run", ".")
			if testCase.wantError != "" {
				if code == 0 {
					t.Fatalf("%s mode accepted self:\n%s", testCase.mode, stdout)
				}
				if !strings.Contains(stderr, testCase.wantError) || !strings.Contains(stderr, "pure mode") {
					t.Fatalf("unexpected %s error:\n%s", testCase.mode, stderr)
				}
				return
			}
			if code != 0 {
				t.Fatalf("%s run exited %d\nstdout:\n%s\nstderr:\n%s", testCase.mode, code, stdout, stderr)
			}
			for _, expected := range []string{"this FGO", "self FGO", "FGO/FGO"} {
				if !strings.Contains(stdout, expected) {
					t.Errorf("%s output missing %q:\n%s", testCase.mode, expected, stdout)
				}
			}
			if testCase.warnSelf {
				if !strings.Contains(stderr, "self still refers") || !strings.Contains(stderr, "inside a template") {
					t.Fatalf("learner mode did not warn about self:\n%s", stderr)
				}
			} else if strings.Contains(stderr, "learner mode") {
				t.Fatalf("%s mode unexpectedly warned:\n%s", testCase.mode, stderr)
			}
			generated, err := os.ReadFile(filepath.Join(root, ".gengo", "main_fgo.go"))
			if err != nil {
				t.Fatal(err)
			}
			if testCase.mode == "pure" {
				if !strings.Contains(string(generated), "func (this *Greeter)") {
					t.Fatalf("pure generated receiver is not this:\n%s", generated)
				}
			} else if !strings.Contains(string(generated), "func (self *Greeter)") {
				t.Fatalf("%s generated receiver is not self:\n%s", testCase.mode, generated)
			}
		})
	}
}

/// Agent:::TestPureModeTemplateUsesFormalFmt run template without native fmt access
func TestPureModeTemplateUsesFormalFmt(t *testing.T) {
	mainSource := strings.Join([]string{
		"package main",
		"",
		"import {",
		"    Format",
		"}",
		"",
		"class Greeter {",
		"    Name: string",
		"",
		"    function Greet() returns (string) {",
		"        return $`hello ${this.Name}`",
		"    }",
		"}",
		"",
		"function main() {",
		`    let greeter = new Greeter("FGO")`,
		"    Format.PrintLine(greeter.Greet())",
		"}",
		"",
	}, "\n")
	root := withTempProject(t, map[string]string{
		"go.mod":   "module example.com/puretemplate\n\ngo 1.27\n",
		"fgo.json": "{\"mode\":\"pure\"}\n",
		"main.fgo": mainSource,
	})
	code, stdout, stderr := runCli(t, "run", ".")
	if code != 0 {
		t.Fatalf("pure template run exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "hello FGO") {
		t.Fatalf("unexpected pure template output:\n%s", stdout)
	}
	if strings.Contains(stderr, "pure mode") || strings.Contains(stderr, "learner mode") {
		t.Fatalf("pure template unexpectedly warned:\n%s", stderr)
	}
	generated, err := os.ReadFile(filepath.Join(root, ".gengo", "main_fgo.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(generated), "FormatValue") || strings.Contains(string(generated), "fmt.Sprint") {
		t.Fatalf("pure template did not use the formal fmt helper:\n%s", generated)
	}
	if !strings.Contains(string(generated), "func (this *Greeter) Greet()") {
		t.Fatalf("pure generated receiver is not this:\n%s", generated)
	}
}

/// Agent:::TestPureModeTemplateAutoImportsFormalFmt inject wrapper for template without fmt import
func TestPureModeTemplateAutoImportsFormalFmt(t *testing.T) {
	mainSource := strings.Join([]string{
		"package main",
		"",
		"function label(name: string) returns (string) {",
		"    let text = $`hello ${name}`",
		"    return text",
		"}",
		"",
		"function main() {",
		"    let text = label(\"FGO\")",
		"    _ = text",
		"}",
		"",
	}, "\n")
	root := withTempProject(t, map[string]string{
		"go.mod":   "module example.com/puretemplateimport\n\ngo 1.27\n",
		"fgo.json": "{\"mode\":\"pure\"}\n",
		"main.fgo": mainSource,
	})
	code, _, stderr := runCli(t, "run", ".")
	if code != 0 {
		t.Fatalf("pure template run exited %d\nstderr:\n%s", code, stderr)
	}
	if strings.Contains(stderr, "pure mode") || strings.Contains(stderr, "learner mode") {
		t.Fatalf("pure template unexpectedly warned:\n%s", stderr)
	}
	generated, err := os.ReadFile(filepath.Join(root, ".gengo", "main_fgo.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(generated), "FormatValue") || strings.Contains(string(generated), `"fmt"`) {
		t.Fatalf("pure template did not route fmt through the wrapper:\n%s", generated)
	}
}

/// Agent:::TestPureModeRawBlockWarnsOnly warn but keep raw Go block
func TestPureModeRawBlockWarnsOnly(t *testing.T) {
	mainSource := strings.Join([]string{
		"package main",
		"",
		"import {",
		"    Format",
		"}",
		"",
		"@`",
		"func rawValue() int { return 7 }",
		"`@",
		"",
		"function main() {",
		"    Format.PrintLine(rawValue())",
		"}",
		"",
	}, "\n")
	withTempProject(t, map[string]string{
		"go.mod":   "module example.com/pureraw\n\ngo 1.27\n",
		"fgo.json": "{\"mode\":\"pure\"}\n",
		"main.fgo": mainSource,
	})
	code, stdout, stderr := runCli(t, "run", ".")
	if code != 0 {
		t.Fatalf("pure raw block run exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "7") {
		t.Fatalf("unexpected raw block output:\n%s", stdout)
	}
	if !strings.Contains(stderr, "fgo: warning:") || !strings.Contains(stderr, "pure mode") || !strings.Contains(stderr, "raw block") {
		t.Fatalf("pure raw block did not warn at translation time:\n%s", stderr)
	}
}

/// Agent:::TestPureModeRejectsGoFeatures reject native imports and Go names
func TestPureModeRejectsGoFeatures(t *testing.T) {
	cases := []struct {
		name   string
		source string
		want   string
	}{
		{"native-import", "package main\n\nimport \"fmt\"\n\nfunction main() {}\n", "native Go imports"},
		{"native-import-list", "package main\n\nimport {\n    Format,\n    @\"os\",\n}\n\nfunction main() {}\n", "native import paths"},
		{"go-func", "package main\n\nfunc helper() {}\n\nfunction main() {}\n", "function"},
		{"go-chan", "package main\n\nfunction main() {\n    var pipe: chan int\n    _ = pipe\n}\n", "channel"},
		{"go-member-name", "package main\n\nimport {\n    Format\n}\n\nfunction main() {\n    Format.Println(\"x\")\n}\n", "Go member name"},
		{"go-package-name", "package main\n\nimport {\n    Format\n}\n\nfunction main() {\n    fmt.Println(\"x\")\n}\n", "Go package name"},
		{"unrenamed-member", "package main\n\nimport {\n    Format\n}\n\nfunction main() {\n    Format.Print(\"x\")\n}\n", "no explicit FGO naming rule"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			withTempProject(t, map[string]string{
				"go.mod":   "module example.com/purebad\n\ngo 1.27\n",
				"fgo.json": "{\"mode\":\"pure\"}\n",
				"main.fgo": testCase.source,
			})
			code, _, stderr := runCli(t, "transpile")
			if code == 0 {
				t.Fatalf("pure mode accepted %s", testCase.name)
			}
			if !strings.Contains(stderr, "pure mode") || !strings.Contains(stderr, testCase.want) {
				t.Fatalf("unexpected pure error for %s:\n%s", testCase.name, stderr)
			}
		})
	}
}

/// Agent:::TestLearnerModeWarnsAboutGoPitfalls warn instead of hiding Go problems
func TestLearnerModeWarnsAboutGoPitfalls(t *testing.T) {
	mainSource := strings.Join([]string{
		"package main",
		"",
		"import {",
		"    Format,",
		"    Errors,",
		"    Text,",
		"}",
		"",
		"function read(ok: bool) returns (value: string) throws err {",
		"    if !ok {",
		"        return \"fallback\", Errors.New(\"read failed\")",
		"    }",
		"    return \"ok\"",
		"}",
		"",
		"function main() {",
		"    let parsed = Text.ToInteger(\"1\")",
		"    catch parsed as parseErr {",
		"        Format.PrintLine(parseErr)",
		"    }",
		"    let name = \"fgo\"",
		"    Format.PrintLine($`hello ${name}`)",
		"    var string scanned",
		"    scanned = read(true)",
		"    Format.PrintLine(scanned)",
		"    var string label",
		"    label = name == \"fgo\" ? \"yes\" : \"no\"",
		"    Format.PrintLine(label)",
		"    var values: int[] = null",
		"    values = values ?? int[]{1}",
		"    Format.PrintLine(len(values))",
		"}",
		"",
	}, "\n")
	withTempProject(t, map[string]string{
		"go.mod":   "module example.com/learnermode\n\ngo 1.27\n",
		"fgo.json": "{\"mode\":\"learner\"}\n",
		"main.fgo": mainSource,
	})
	code, _, stderr := runCli(t, "transpile")
	if code != 0 {
		t.Fatalf("learner transpile exited %d\nstderr:\n%s", code, stderr)
	}
	for _, expected := range []string{
		"fgo: warning:",
		"learner mode",
		"let is FGO sugar",
		"catch is FGO sugar",
		"returns/throws is FGO sugar",
		"Go requires every return value",
		"Go requires explicit error handling",
		"template strings are FGO sugar",
		"ternary/null-coalescing",
	} {
		if !strings.Contains(stderr, expected) {
			t.Errorf("learner warnings missing %q:\n%s", expected, stderr)
		}
	}
}

/// Agent:::TestWildModeKeepsCurrentBehavior default and explicit wild have no warnings
func TestWildModeKeepsCurrentBehavior(t *testing.T) {
	for _, modeConfig := range []string{"", "{\"mode\":\"wild\"}\n"} {
		name := "missing"
		if modeConfig != "" {
			name = "explicit"
		}
		t.Run(name, func(t *testing.T) {
			files := map[string]string{
				"go.mod":   "module example.com/wildmode\n\ngo 1.27\n",
				"main.fgo": "package main\n\nimport \"fmt\"\n\nfunction main() {\n    let x = 1\n    fmt.Println(x)\n}\n",
			}
			if modeConfig != "" {
				files["fgo.json"] = modeConfig
			}
			withTempProject(t, files)
			code, _, stderr := runCli(t, "transpile")
			if code != 0 {
				t.Fatalf("wild transpile exited %d\nstderr:\n%s", code, stderr)
			}
			if strings.Contains(stderr, "learner mode") || strings.Contains(stderr, "pure mode") {
				t.Fatalf("wild mode produced mode warnings:\n%s", stderr)
			}
		})
	}
}

/// Agent:::TestInvalidModeConfigFails reject malformed fgo.json
func TestInvalidModeConfigFails(t *testing.T) {
	for _, content := range []string{"{\"mode\":\"nope\"}\n", "{\"mode\":\"wild\",\"userLanguage\":\"fr\"}\n", "not-json\n"} {
		withTempProject(t, map[string]string{
			"go.mod":   "module example.com/badmode\n\ngo 1.27\n",
			"fgo.json": content,
			"main.fgo": "package main\nfunction main() {}\n",
		})
		code, _, stderr := runCli(t, "transpile")
		if code == 0 {
			t.Fatalf("invalid fgo.json %q was accepted", content)
		}
		if !strings.Contains(stderr, "fgo.json") {
			t.Fatalf("error does not mention fgo.json:\n%s", stderr)
		}
	}
}

/// Agent:::TestInitCreatesDefaultConfig create default project config on init
func TestInitCreatesDefaultConfig(t *testing.T) {
	isolateHome(t)
	root := t.TempDir()
	projectDir := filepath.Join(root, "cfgproject")
	code, _, stderr := runCli(t, "init", projectDir)
	if code != 0 {
		t.Fatalf("init exited %d\n%s", code, stderr)
	}
	data, err := os.ReadFile(filepath.Join(projectDir, "fgo.json"))
	if err != nil {
		t.Fatalf("default fgo.json was not created: %v", err)
	}
	if !strings.Contains(string(data), "\"mode\"") || !strings.Contains(string(data), "\"wild\"") {
		t.Fatalf("unexpected default fgo.json:\n%s", data)
	}
	if !strings.Contains(string(data), "\"userLanguage\"") || !strings.Contains(string(data), "\"chs\"") {
		t.Fatalf("default fgo.json does not include userLanguage chs:\n%s", data)
	}
}

/// Agent:::TestTranslationErrorShowsSourceLine CLI prints the offending line
func TestTranslationErrorShowsSourceLine(t *testing.T) {
	withTempProject(t, map[string]string{
		"go.mod":   "module example.com/lineerror\n\ngo 1.27\n",
		"main.fgo": "package main\n\nfunction main() {\n    x := 1\n}\n",
	})
	code, _, stderr := runCli(t, "transpile")
	if code == 0 {
		t.Fatal("transpile accepted := syntax")
	}
	if !strings.Contains(stderr, "x := 1") {
		t.Fatalf("CLI error does not show source line:\n%s", stderr)
	}
}

/// Agent:::TestOutKeywordAndCollectTextParsedEndToEnd compile and run out arguments
func TestOutKeywordAndCollectTextParsedEndToEnd(t *testing.T) {
	mainSource := strings.Join([]string{
		"package main",
		"",
		"import {",
		"    Format",
		"}",
		"",
		"function main() {",
		"    var int number",
		"    var string text",
		"    let count = Format.CollectTextParsed(\"42 hello\", out number, out text)",
		"    catch count as parseErr {",
		"        Format.PrintLine(\"error:\", parseErr)",
		"    }",
		"    Format.PrintLine(count, number, text)",
		"}",
		"",
	}, "\n")
	withTempProject(t, map[string]string{
		"go.mod":   "module example.com/outarg\n\ngo 1.27\n",
		"main.fgo": mainSource,
	})
	code, stdout, stderr := runCli(t, "run", ".")
	if code != 0 {
		t.Fatalf("fgo run exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "2 42 hello") {
		t.Fatalf("unexpected out program output:\n%s", stdout)
	}
	generated, err := os.ReadFile(filepath.Join(".gengo", "main_fgo.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(generated), "CollectTextParsed(\"42 hello\", &") {
		t.Fatalf("generated source did not contain address-of arguments:\n%s", generated)
	}
}

/// Agent:::TestUpdatedFmtAndBufioMappings compile and run renamed stdlib entries
func TestUpdatedFmtAndBufioMappings(t *testing.T) {
	mainSource := strings.Join([]string{
		"package main",
		"",
		"import {",
		"    Format,",
		"    BufferIO,",
		"    String,",
		"}",
		"",
		"function main() {",
		"    let scanFormatted = Format.ScanFormatted",
		"    let scanLine = Format.ScanLine",
		"    _ = scanFormatted",
		"    _ = scanLine",
		"    let reader = BufferIO.NewReader(String.NewReader(\"42 hello\"))",
		"    var int number",
		"    var string word",
		"    let count = Format.ReaderScan(reader, out number, out word)",
		"    catch count as scanErr {",
		"        Format.PrintLine(\"error:\", scanErr)",
		"    }",
		"    Format.PrintLine(count, number, word)",
		"    let formattedReader = BufferIO.NewReader(String.NewReader(\"7 seven\"))",
		"    var int formattedNumber",
		"    var string formattedText",
		"    let formattedCount = Format.ReaderScanFormatted(formattedReader, \"%d %s\", out formattedNumber, out formattedText)",
		"    catch formattedCount as formattedErr {",
		"        Format.PrintLine(\"error:\", formattedErr)",
		"    }",
		"    Format.PrintLine(formattedCount, formattedNumber, formattedText)",
		"    let lineReader = BufferIO.NewReader(String.NewReader(\"9 nine\\n\"))",
		"    var int lineNumber",
		"    var string lineText",
		"    let lineCount = Format.ReaderScanLine(lineReader, out lineNumber, out lineText)",
		"    catch lineCount as lineErr {",
		"        Format.PrintLine(\"error:\", lineErr)",
		"    }",
		"    Format.PrintLine(lineCount, lineNumber, lineText)",
		"}",
		"",
	}, "\n")
	withTempProject(t, map[string]string{
		"go.mod":   "module example.com/newmappings\n\ngo 1.27\n",
		"main.fgo": mainSource,
	})
	code, stdout, stderr := runCli(t, "run", ".")
	if code != 0 {
		t.Fatalf("fgo run exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	for _, expected := range []string{"2 42 hello", "2 7 seven", "2 9 nine"} {
		if !strings.Contains(stdout, expected) {
			t.Fatalf("unexpected mapping program output missing %q:\n%s", expected, stdout)
		}
	}
	generated, err := os.ReadFile(filepath.Join(".gengo", "main_fgo.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, fragment := range []string{"fgo_fmt.ScanFormatted", "fgo_fmt.ScanLine", "fgo_fmt.ReaderScan", "fgo_fmt.ReaderScanFormatted", "fgo_fmt.ReaderScanLine"} {
		if !strings.Contains(string(generated), fragment) {
			t.Errorf("generated source missing %q:\n%s", fragment, generated)
		}
	}
}

/// Agent:::TestFormalImportAliasEndToEnd compile and run FGO import aliases
func TestFormalImportAliasEndToEnd(t *testing.T) {
	wildSource := strings.Join([]string{
		"package main",
		"",
		"import {",
		"    Format as F,",
		"    BufferIO as Buffer,",
		"    String,",
		"}",
		"",
		"function main() {",
		"    let reader = Buffer.NewReader(String.NewReader(\"42 hello\"))",
		"    var int number",
		"    var string text",
		"    let count = F.ReaderScan(reader, out number, out text)",
		"    catch count as scanErr {",
		"        F.PrintLine(\"error:\", scanErr)",
		"    }",
		"    F.PrintLine(count, number, text)",
		"}",
		"",
	}, "\n")
	withTempProject(t, map[string]string{
		"go.mod":   "module example.com/aliasimport\n\ngo 1.27\n",
		"main.fgo": wildSource,
	})
	code, stdout, stderr := runCli(t, "run", ".")
	if code != 0 {
		t.Fatalf("alias wild run exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "2 42 hello") {
		t.Fatalf("unexpected alias output:\n%s", stdout)
	}
	generated, err := os.ReadFile(filepath.Join(".gengo", "main_fgo.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(generated), "fgo_bufio.NewReader") || !strings.Contains(string(generated), "fgo_fmt.ReaderScan") {
		t.Fatalf("generated source did not rewrite alias qualifiers:\n%s", generated)
	}

	pureSource := "package main\n\nimport {\n    Format as F,\n}\n\nfunction main() {\n    F.PrintLine(\"alias-pure\")\n}\n"
	withTempProject(t, map[string]string{
		"go.mod":   "module example.com/aliaspure\n\ngo 1.27\n",
		"fgo.json": "{\"mode\":\"pure\"}\n",
		"main.fgo": pureSource,
	})
	code, stdout, stderr = runCli(t, "run", ".")
	if code != 0 {
		t.Fatalf("alias pure run exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "alias-pure") {
		t.Fatalf("unexpected pure alias output:\n%s", stdout)
	}
}

/// Agent:::TestOSStreamMappingsEndToEnd use renamed OS standard streams in pure mode
func TestOSStreamMappingsEndToEnd(t *testing.T) {
	mainSource := strings.Join([]string{
		"package main",
		"",
		"import {",
		"    Format,",
		"    OS,",
		"}",
		"",
		"function main() {",
		"    if OS.Input == null {",
		"        Format.PrintLine(\"input-missing\")",
		"    } else {",
		"        Format.PrintLine(\"input-ready\")",
		"    }",
		"    Format.Write(OS.Output, \"output-stream\")",
		"    Format.Write(OS.ErrorOutput, \"error-stream\")",
		"}",
		"",
	}, "\n")
	withTempProject(t, map[string]string{
		"go.mod":   "module example.com/osstreams\n\ngo 1.27\n",
		"fgo.json": "{\"mode\":\"pure\"}\n",
		"main.fgo": mainSource,
	})
	code, stdout, stderr := runCli(t, "run", ".")
	if code != 0 {
		t.Fatalf("fgo run exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "input-ready") || !strings.Contains(stdout, "output-stream") {
		t.Fatalf("unexpected stdout:\n%s", stdout)
	}
	if !strings.Contains(stderr, "error-stream") {
		t.Fatalf("unexpected stderr:\n%s", stderr)
	}
	generated, err := os.ReadFile(filepath.Join(".gengo", "main_fgo.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, fragment := range []string{"fgo_os.Input", "fgo_os.Output", "fgo_os.ErrorOutput"} {
		if !strings.Contains(string(generated), fragment) {
			t.Errorf("generated source missing %q:\n%s", fragment, generated)
		}
	}
}

/// Agent:::TestAliasRuleEndToEnd use += wrapper aliases in all modes
func TestAliasRuleEndToEnd(t *testing.T) {
	mainSource := strings.Join([]string{
		"package main",
		"",
		"import {",
		"    Format,",
		"    String,",
		"    Text,",
		"}",
		"",
		"function main() {",
		"    Format.PrintLine(\"upper:\", String.ToUpper(\"fgo\"))",
		"    Format.PrintLine(\"alias:\", String.Uppercase(\"fgo\"))",
		"    let renamed = Text.ToInteger(\"42\")",
		"    catch renamed as renamedErr {",
		"        Format.PrintLine(renamedErr)",
		"    }",
		"    Format.PrintLine(\"renamed:\", renamed)",
		"    let originalValue = Text.Atoi(\"42\")",
		"    catch originalValue as originalErr {",
		"        Format.PrintLine(originalErr)",
		"    }",
		"    Format.PrintLine(\"original:\", originalValue)",
		"    let extraValue = Text.ParseNumber(\"42\")",
		"    catch extraValue as extraErr {",
		"        Format.PrintLine(extraErr)",
		"    }",
		"    Format.PrintLine(\"extra:\", extraValue)",
		"}",
		"",
	}, "\n")
	for _, testCase := range []struct {
		name string
		mode string
	}{
		{"wild", ""},
		{"pure", "{\"mode\":\"pure\"}\n"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			files := map[string]string{
				"go.mod":                       "module example.com/aliasrules\n\ngo 1.27\n",
				".fgo/itsmygo/strings.itsmygo": "ToUpper += Uppercase\n",
				".fgo/itsmygo/strconv.itsmygo": "Atoi += ParseNumber\n",
				"main.fgo":                     mainSource,
			}
			if testCase.mode != "" {
				files["fgo.json"] = testCase.mode
			}
			root := withTempProject(t, files)
			code, stdout, stderr := runCli(t, "run", ".")
			if code != 0 {
				t.Fatalf("fgo run exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
			}
			for _, expected := range []string{"upper: FGO", "alias: FGO", "renamed: 42", "original: 42", "extra: 42"} {
				if !strings.Contains(stdout, expected) {
					t.Fatalf("unexpected output missing %q:\n%s", expected, stdout)
				}
			}
			stringsWrapper, err := os.ReadFile(filepath.Join(root, ".gengo", "fgo_std", "strings", "wrap.go"))
			if err != nil {
				t.Fatal(err)
			}
			for _, fragment := range []string{"var ToUpper = src.ToUpper", "var Uppercase = src.ToUpper"} {
				if !strings.Contains(string(stringsWrapper), fragment) {
					t.Errorf("strings wrapper missing %q:\n%s", fragment, stringsWrapper)
				}
			}
			strconvWrapper, err := os.ReadFile(filepath.Join(root, ".gengo", "fgo_std", "strconv", "wrap.go"))
			if err != nil {
				t.Fatal(err)
			}
			for _, fragment := range []string{"var ToInteger = src.Atoi", "var Atoi = src.Atoi", "var ParseNumber = src.Atoi"} {
				if !strings.Contains(string(strconvWrapper), fragment) {
					t.Errorf("strconv wrapper missing %q:\n%s", fragment, strconvWrapper)
				}
			}
			code, explainOut, explainErr := runCli(t, "explain", "String.Uppercase")
			if code != 0 {
				t.Fatalf("explain alias exited %d\nstderr:\n%s", code, explainErr)
			}
			if !strings.Contains(explainOut, "ToUpper += Uppercase") {
				t.Fatalf("explain did not show alias rule:\n%s", explainOut)
			}
		})
	}
}

/// Agent:::TestReassignmentCatchEndToEnd compile and run catch after reassignment
func TestReassignmentCatchEndToEnd(t *testing.T) {
	mainSource := strings.Join([]string{
		"package main",
		"",
		"import {",
		"    Format,",
		"}",
		"",
		"function read(ok: bool) returns (value: string) throws err {",
		"    if !ok {",
		"        return \"fallback\", Format.ErrorFormatted(\"read failed\")",
		"    }",
		"    return \"ok\"",
		"}",
		"",
		"function main() {",
		"    var string value",
		"    value = read(true)",
		"    catch value as firstErr {",
		"        Format.PrintLine(\"unexpected:\", firstErr)",
		"    }",
		"    Format.PrintLine(\"first:\", value)",
		"    value = read(false)",
		"    catch value as secondErr {",
		"        Format.PrintLine(\"caught:\", secondErr)",
		"    }",
		"    Format.PrintLine(\"second:\", value)",
		"    if true {",
		"        value = read(false)",
		"        catch value as blockErr {",
		"            Format.PrintLine(\"block:\", blockErr)",
		"        }",
		"    }",
		"    Format.PrintLine(\"third:\", value)",
		"    var string repeatedA",
		"    var string repeatedB",
		"    repeatedA = read(false)",
		"    catch repeatedA as sharedErr {",
		"        Format.PrintLine(\"shared1:\", sharedErr)",
		"    }",
		"    repeatedB = read(false)",
		"    catch repeatedB as sharedErr {",
		"        Format.PrintLine(\"shared2:\", sharedErr)",
		"    }",
		"    Format.PrintLine(\"repeatA:\", repeatedA)",
		"    Format.PrintLine(\"repeatB:\", repeatedB)",
		"    var string err = \"mine\"",
		"    var string caughtValue",
		"    caughtValue = read(false)",
		"    catch caughtValue as err {",
		"        Format.PrintLine(\"caught-err:\", err)",
		"    }",
		"    Format.PrintLine(\"caught-value:\", caughtValue)",
		"    Format.PrintLine(\"own-err:\", err)",
		"}",
		"",
	}, "\n")
	withTempProject(t, map[string]string{
		"go.mod":   "module example.com/reassigcatch\n\ngo 1.27\n",
		"main.fgo": mainSource,
	})
	code, stdout, stderr := runCli(t, "run", ".")
	if code != 0 {
		t.Fatalf("fgo run exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	for _, expected := range []string{"first: ok", "caught: read failed", "second: fallback", "block: read failed", "third: fallback", "shared1: read failed", "shared2: read failed", "repeatA: fallback", "repeatB: fallback", "caught-err: read failed", "caught-value: fallback", "own-err: mine"} {
		if !strings.Contains(stdout, expected) {
			t.Fatalf("unexpected output missing %q:\n%s", expected, stdout)
		}
	}
	generated, err := os.ReadFile(filepath.Join(".gengo", "main_fgo.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{"var sharedErr error", "var err error", "var firstErr error", "var secondErr error"} {
		if strings.Contains(string(generated), forbidden) {
			t.Fatalf("generated source still declares user-facing catch error %q:\n%s", forbidden, generated)
		}
	}
	if !strings.Contains(string(generated), "if sharedErr := ___temp_err") {
		t.Fatalf("sharedErr was not scoped through hidden temp:\n%s", generated)
	}
}

/// Agent:::TestReadLinePromptEndToEnd read stdin lines with optional prompt in pure mode
func TestReadLinePromptEndToEnd(t *testing.T) {
	withStdin(t, "first line\nsecond line\n")
	mainSource := strings.Join([]string{
		"package main",
		"",
		"import {",
		"    Format,",
		"}",
		"",
		"function main() {",
		"    let first = Format.ReadLine(\"prompt: \")",
		"    catch first as firstErr {",
		"        Format.PrintLine(\"read-error:\", firstErr)",
		"    }",
		"    Format.PrintLine(\"first:\", first)",
		"    let second = Format.ReadLine()",
		"    catch second as secondErr {",
		"        Format.PrintLine(\"read-error:\", secondErr)",
		"    }",
		"    Format.PrintLine(\"second:\", second)",
		"}",
		"",
	}, "\n")
	withTempProject(t, map[string]string{
		"go.mod":   "module example.com/readline\n\ngo 1.27\n",
		"fgo.json": "{\"mode\":\"pure\"}\n",
		"main.fgo": mainSource,
	})
	code, stdout, stderr := runCli(t, "run", ".")
	if code != 0 {
		t.Fatalf("fgo run exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "prompt: first: first line") || !strings.Contains(stdout, "second: second line") {
		t.Fatalf("unexpected ReadLine output:\n%s", stdout)
	}
	wrapper, err := os.ReadFile(filepath.Join(".gengo", "fgo_std", "fmt", "wrap.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(wrapper), "func ReadLine(prompt ...string) (string, error)") {
		t.Fatalf("fmt wrapper missing ReadLine helper:\n%s", wrapper)
	}
	code, explainOut, explainErr := runCli(t, "explain", "Format.ReadLine")
	if code != 0 {
		t.Fatalf("explain ReadLine exited %d\nstderr:\n%s", code, explainErr)
	}
	if !strings.Contains(explainOut, "ReadLine") || !strings.Contains(explainOut, "built-in") {
		t.Fatalf("unexpected explain output:\n%s", explainOut)
	}
}

/// Agent:::TestPureModeScanFormalName use retained formal Scan with out
func TestPureModeScanFormalName(t *testing.T) {
	withStdin(t, "Ada\n")
	mainSource := strings.Join([]string{
		"package main",
		"",
		"import {",
		"    Format,",
		"}",
		"",
		"function main() {",
		"    var name: string",
		"    let count, scanErr = Format.Scan(out name)",
		"    if scanErr != null {",
		`        Format.PrintLine("读取输入失败：", scanErr)`,
		"        return",
		"    }",
		`    Format.PrintLine("读取了", count, "项：", name)`,
		"}",
		"",
	}, "\n")
	withTempProject(t, map[string]string{
		"go.mod":   "module example.com/scanf\n\ngo 1.27\n",
		"fgo.json": "{\"mode\":\"pure\"}\n",
		"main.fgo": mainSource,
	})
	code, stdout, stderr := runCli(t, "run", ".")
	if code != 0 {
		t.Fatalf("pure scan run exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "读取了 1 项： Ada") {
		t.Fatalf("unexpected pure scan output:\n%s", stdout)
	}
	if strings.Contains(stderr, "pure mode") || strings.Contains(stderr, "learner mode") {
		t.Fatalf("pure scan unexpectedly warned:\n%s", stderr)
	}
	wrapper, err := os.ReadFile(filepath.Join(".gengo", "fgo_std", "fmt", "wrap.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(wrapper), "var Scan = src.Scan") {
		t.Fatalf("fmt wrapper missing formal Scan:\n%s", wrapper)
	}
}

/// Agent:::TestReadLineEOFReturnsError report EOF through catch
func TestReadLineEOFReturnsError(t *testing.T) {
	withStdin(t, "")
	mainSource := strings.Join([]string{
		"package main",
		"",
		"import {",
		"    Format,",
		"}",
		"",
		"function main() {",
		"    let line = Format.ReadLine(\"prompt: \")",
		"    catch line as readErr {",
		"        Format.PrintLine(\"read-error:\", readErr)",
		"    }",
		"    Format.PrintLine(\"value:\", line)",
		"}",
		"",
	}, "\n")
	withTempProject(t, map[string]string{
		"go.mod":   "module example.com/readlineeof\n\ngo 1.27\n",
		"main.fgo": mainSource,
	})
	code, stdout, stderr := runCli(t, "run", ".")
	if code != 0 {
		t.Fatalf("fgo run exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "prompt: read-error: EOF") && !strings.Contains(stdout, "read-error: EOF") {
		t.Fatalf("EOF was not returned through catch:\n%s", stdout)
	}
}

/// Agent:::withStdin replace process stdin with a pipe for CLI run tests
func withStdin(t *testing.T, input string) {
	t.Helper()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := writer.WriteString(input); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	old := os.Stdin
	os.Stdin = reader
	t.Cleanup(func() {
		os.Stdin = old
		_ = reader.Close()
	})
}

/// Agent:::TestGlobalConfigDefaultsAndProjectPriority use global fgo.json as fallback
func TestGlobalConfigDefaultsAndProjectPriority(t *testing.T) {
	withTempProject(t, map[string]string{
		"go.mod":   "module example.com/globalconfig\n\ngo 1.27\n",
		"main.fgo": "package main\n\nimport \"fmt\"\n\nfunction main() {\n    let value = 1\n    fmt.Println(value)\n}\n",
	})
	home := os.Getenv("HOME")
	globalPath := filepath.Join(home, ".fgo", "fgo.json")
	if err := os.MkdirAll(filepath.Dir(globalPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(globalPath, []byte(`{"mode":"pure"}`+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, stderr := runCli(t, "transpile")
	if code == 0 || !strings.Contains(stderr, "pure mode") {
		t.Fatalf("global pure default was not applied: code=%d stderr=%s", code, stderr)
	}
	if err := os.WriteFile("fgo.json", []byte(`{"mode":"wild"}`+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, stderr = runCli(t, "transpile")
	if code != 0 {
		t.Fatalf("project fgo.json did not override global default: %d\n%s", code, stderr)
	}
}
