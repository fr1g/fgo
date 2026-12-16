package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

/// Agent:::readProjectFiles load every generated project file for comparisons
func readProjectFiles(t *testing.T, directory string) map[string]string {
	t.Helper()
	names := []string{"go.mod", "main.fgo", "fgo.json", ".gitignore", "lib.fgo", "lib_test.fgo"}
	files := make(map[string]string)
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(directory, name))
		if err != nil {
			continue
		}
		files[name] = string(data)
	}
	return files
}

/// Agent:::TestInitDefaultTemplateMatchesMinimal compare default and explicit minimal
func TestInitDefaultTemplateMatchesMinimal(t *testing.T) {
	isolateHome(t)
	root := t.TempDir()
	defaultDir := filepath.Join(root, "default")
	minimalDir := filepath.Join(root, "minimal")
	code, _, stderr := runCli(t, "init", defaultDir, "--module", "example.com/demo")
	if code != 0 {
		t.Fatalf("default init exited %d\n%s", code, stderr)
	}
	code, _, stderr = runCli(t, "init", minimalDir, "--module", "example.com/demo", "--template", "minimal")
	if code != 0 {
		t.Fatalf("minimal init exited %d\n%s", code, stderr)
	}
	defaultFiles := readProjectFiles(t, defaultDir)
	minimalFiles := readProjectFiles(t, minimalDir)
	if len(defaultFiles) == 0 {
		t.Fatal("default template produced no files")
	}
	if len(defaultFiles) != len(minimalFiles) {
		t.Fatalf("template file sets differ: %v vs %v", defaultFiles, minimalFiles)
	}
	for name, content := range defaultFiles {
		if minimalFiles[name] != content {
			t.Errorf("%s differs between default and minimal:\n%s\n---\n%s", name, content, minimalFiles[name])
		}
	}
}

/// Agent:::TestInitLibraryTemplate generate and test the library template
func TestInitLibraryTemplate(t *testing.T) {
	isolateHome(t)
	projectDir := filepath.Join(t.TempDir(), "demo-lib")
	code, stdout, stderr := runCli(t, "init", projectDir, "--module", "example.com/demo-lib", "--template", "library")
	if code != 0 {
		t.Fatalf("library init exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	goMod, err := os.ReadFile(filepath.Join(projectDir, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(goMod), "module example.com/demo-lib") {
		t.Fatalf("unexpected go.mod:\n%s", goMod)
	}
	libSource, err := os.ReadFile(filepath.Join(projectDir, "lib.fgo"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(libSource), "package demo_lib") {
		t.Fatalf("package name was not derived from module:\n%s", libSource)
	}
	gitignore, err := os.ReadFile(filepath.Join(projectDir, ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(gitignore), ".gengo/") {
		t.Fatalf(".gitignore does not ignore .gengo/:\n%s", gitignore)
	}
	for _, entry := range []string{".fgo/*", "!.fgo/itsmygo/"} {
		if !strings.Contains(string(gitignore), entry) {
			t.Fatalf(".gitignore does not contain %q:\n%s", entry, gitignore)
		}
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
	code, stdout, stderr = runCli(t, "run", "test")
	if code != 0 {
		t.Fatalf("library template test failed (%d)\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "ok") {
		t.Fatalf("unexpected library test output:\n%s", stdout)
	}
}

/// Agent:::TestInitListTemplates list templates without creating files
func TestInitListTemplates(t *testing.T) {
	isolateHome(t)
	root := t.TempDir()
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(old) })
	code, stdout, stderr := runCli(t, "init", "--list-templates")
	if code != 0 {
		t.Fatalf("list templates exited %d\nstderr:\n%s", code, stderr)
	}
	for _, name := range []string{"minimal", "library"} {
		if !strings.Contains(stdout, name) {
			t.Errorf("template list does not contain %q:\n%s", name, stdout)
		}
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("list templates created files: %v", entries)
	}

	code, _, stderr = runCli(t, "init", "--list-templates", "--module", "example.com/x")
	if code == 0 || !strings.Contains(stderr, "cannot be combined") {
		t.Fatalf("combined list flags were not rejected:\n%s", stderr)
	}
}

/// Agent:::TestInitTemplateErrors reject unknown and missing template options
func TestInitTemplateErrors(t *testing.T) {
	isolateHome(t)
	root := t.TempDir()
	code, _, stderr := runCli(t, "init", filepath.Join(root, "bad"), "--template", "missing")
	if code == 0 {
		t.Fatal("unknown template unexpectedly succeeded")
	}
	if !strings.Contains(stderr, "available: minimal, library") {
		t.Fatalf("unknown template error does not list templates:\n%s", stderr)
	}
	if _, err := os.Stat(filepath.Join(root, "bad")); !os.IsNotExist(err) {
		t.Fatalf("unknown template created target directory: %v", err)
	}
	code, _, stderr = runCli(t, "init", "--template")
	if code == 0 || !strings.Contains(stderr, "--template requires a value") {
		t.Fatalf("missing template value was not rejected:\n%s", stderr)
	}
	code, _, stderr = runCli(t, "init", "--template=")
	if code == 0 || !strings.Contains(stderr, "--template requires a value") {
		t.Fatalf("empty template value was not rejected:\n%s", stderr)
	}
}

/// Agent:::TestInitKeepsExistingFiles preserve files when rerunning init
func TestInitKeepsExistingFiles(t *testing.T) {
	isolateHome(t)
	projectDir := filepath.Join(t.TempDir(), "keep")
	code, _, stderr := runCli(t, "init", projectDir, "--template", "library", "--module", "example.com/keep")
	if code != 0 {
		t.Fatalf("first init exited %d\n%s", code, stderr)
	}
	custom := "package keep\n\nfunction Custom() returns int {\n    return 1\n}\n"
	if err := os.WriteFile(filepath.Join(projectDir, "lib.fgo"), []byte(custom), 0o644); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := runCli(t, "init", projectDir, "--template", "library", "--module", "example.com/keep")
	if code != 0 {
		t.Fatalf("second init exited %d\n%s", code, stderr)
	}
	if !strings.Contains(stdout, "kept existing") {
		t.Fatalf("rerun did not report kept file:\n%s", stdout)
	}
	data, err := os.ReadFile(filepath.Join(projectDir, "lib.fgo"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != custom {
		t.Fatalf("existing lib.fgo was overwritten:\n%s", data)
	}
	gitignore, err := os.ReadFile(filepath.Join(projectDir, ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(gitignore), ".gengo/") != 1 {
		t.Fatalf(".gitignore has duplicate entries:\n%s", gitignore)
	}
	for _, entry := range []string{".fgo/*", "!.fgo/itsmygo/"} {
		if strings.Count(string(gitignore), entry) != 1 {
			t.Fatalf(".gitignore should contain %q exactly once:\n%s", entry, gitignore)
		}
	}
}

/// Agent:::TestInitGitignoreKeepsFgoUserFiles verify generated ignores keep user files
func TestInitGitignoreKeepsFgoUserFiles(t *testing.T) {
	isolateHome(t)
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	projectDir := filepath.Join(t.TempDir(), "demo")
	code, _, stderr := runCli(t, "init", projectDir, "--module", "example.com/demo")
	if code != 0 {
		t.Fatalf("init exited %d\n%s", code, stderr)
	}
	for _, name := range []string{
		".fgo/itsmygo/custom.itsmygo",
		".fgo/docs/index.html",
		".gengo/artifact.go",
	} {
		target := filepath.Join(projectDir, name)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	initCommand := exec.Command("git", "init", "-q")
	initCommand.Dir = projectDir
	if output, err := initCommand.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, output)
	}
	cases := []struct {
		path        string
		wantIgnored bool
	}{
		{".fgo/itsmygo/custom.itsmygo", false},
		{".fgo/docs/index.html", true},
		{".gengo/artifact.go", true},
	}
	for _, testCase := range cases {
		command := exec.Command("git", "check-ignore", "-q", testCase.path)
		command.Dir = projectDir
		err := command.Run()
		ignored := err == nil
		if err != nil {
			exitError, ok := err.(*exec.ExitError)
			if !ok || exitError.ExitCode() != 1 {
				t.Fatalf("git check-ignore %s: %v", testCase.path, err)
			}
		}
		if ignored != testCase.wantIgnored {
			t.Errorf("git check-ignore %s ignored = %v, want %v", testCase.path, ignored, testCase.wantIgnored)
		}
	}
}

/// Agent:::TestTemplatePackageName sanitize module names into identifiers
func TestTemplatePackageName(t *testing.T) {
	cases := []struct {
		module    string
		directory string
		want      string
	}{
		{"example.com/demo", "/tmp/demo", "demo"},
		{"example.com/demo-lib", "/tmp/demo-lib", "demo_lib"},
		{"example.com/123lib", "/tmp/123lib", "pkg123lib"},
		{"example.com/type", "/tmp/type", "pkgtype"},
		{"", "/tmp/my app", "my_app"},
	}
	for _, item := range cases {
		if got := templatePackageName(item.module, item.directory); got != item.want {
			t.Errorf("templatePackageName(%q, %q) = %q, want %q", item.module, item.directory, got, item.want)
		}
	}
}

/// Agent:::TestInitUsesGlobalConfigDefaults copy global defaults into new project
func TestInitUsesGlobalConfigDefaults(t *testing.T) {
	home := isolateHome(t)
	globalPath := filepath.Join(home, ".fgo", "fgo.json")
	if err := os.MkdirAll(filepath.Dir(globalPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(globalPath, []byte(`{"mode":"pure","userLanguage":"en"}`+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	projectDir := filepath.Join(t.TempDir(), "from-global")
	code, stdout, stderr := runCli(t, "init", projectDir, "--module", "example.com/from-global")
	if code != 0 {
		t.Fatalf("init exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	data, err := os.ReadFile(filepath.Join(projectDir, "fgo.json"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, expected := range []string{`"mode": "pure"`, `"userLanguage": "en"`, `"scripts"`} {
		if !strings.Contains(text, expected) {
			t.Errorf("initialized fgo.json does not contain %q:\n%s", expected, text)
		}
	}
}
