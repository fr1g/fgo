package fgoflags

import (
	"os"
	"path/filepath"
	"testing"
)

/// Agent:::TestConfigPath build project config path
func TestConfigPath(t *testing.T) {
	if got := ConfigPath("/tmp/project"); got != filepath.Join("/tmp/project", "fgo.json") {
		t.Fatalf("ConfigPath = %q", got)
	}
}

/// Agent:::TestLoadDefaultsToWild when config is missing or empty
func TestLoadDefaultsToWild(t *testing.T) {
	isolateHome(t)
	root := t.TempDir()
	mode, err := Load(root)
	if err != nil || mode != ModeWild {
		t.Fatalf("missing config mode=%q err=%v", mode, err)
	}
	writeFlags(t, root, "  \n")
	mode, err = Load(root)
	if err != nil || mode != ModeWild {
		t.Fatalf("empty config mode=%q err=%v", mode, err)
	}
}

/// Agent:::TestLoadParsesModes parse mode and level aliases
func TestLoadParsesModes(t *testing.T) {
	isolateHome(t)
	cases := []struct {
		content string
		want    Mode
	}{
		{`{"mode":"pure"}`, ModePure},
		{`{"mode":"learner"}`, ModeLearner},
		{`{"mode":"wild"}`, ModeWild},
		{`{"level":"pure"}`, ModePure},
		{`{"mode":" learner "}`, ModeLearner},
		{`{"mode":"wild","level":"wild"}`, ModeWild},
		{`{}`, ModeWild},
	}
	for _, testCase := range cases {
		root := t.TempDir()
		writeFlags(t, root, testCase.content)
		mode, err := Load(root)
		if err != nil {
			t.Fatalf("Load(%s): %v", testCase.content, err)
		}
		if mode != testCase.want {
			t.Errorf("Load(%s) = %q, want %q", testCase.content, mode, testCase.want)
		}
	}
}

/// Agent:::TestLoadRejectsInvalidConfig reject bad JSON or modes
func TestLoadRejectsInvalidConfig(t *testing.T) {
	isolateHome(t)
	for _, content := range []string{
		`{"mode":"nope"}`,
		`{"mode":"pure","level":"wild"}`,
		`not json`,
	} {
		root := t.TempDir()
		writeFlags(t, root, content)
		if _, err := Load(root); err == nil {
			t.Errorf("Load(%q) unexpectedly succeeded", content)
		}
	}
}

/// Agent:::TestLoadLanguage default language and strict language parsing
func TestLoadLanguage(t *testing.T) {
	isolateHome(t)
	cases := []struct {
		content string
		want    Language
	}{
		{``, LanguageChinese},
		{`{}`, LanguageChinese},
		{`{"userLanguage":"chs"}`, LanguageChinese},
		{`{"userLanguage":"en"}`, LanguageEnglish},
		{`{"userLanguage":" EN "}`, LanguageEnglish},
		{`{"mode":"pure","userLanguage":"en"}`, LanguageEnglish},
	}
	for _, testCase := range cases {
		root := t.TempDir()
		if testCase.content != "" {
			writeFlags(t, root, testCase.content)
		}
		config, err := LoadConfig(root)
		if err != nil {
			t.Fatalf("LoadConfig(%q): %v", testCase.content, err)
		}
		if config.Language != testCase.want {
			t.Errorf("LoadConfig(%q).Language = %q, want %q", testCase.content, config.Language, testCase.want)
		}
	}
	root := t.TempDir()
	writeFlags(t, root, `{"userLanguage":"jp"}`)
	if _, err := LoadConfig(root); err == nil {
		t.Fatal("invalid language was accepted")
	}
}

/// Agent:::writeFlags write a test project fgo.json file
func writeFlags(t *testing.T, root, content string) {
	t.Helper()
	path := ConfigPath(root)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

/// Agent:::isolateHome point HOME and USERPROFILE at a temporary directory
func isolateHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	return home
}

/// Agent:::writeGlobalConfig write ~/.fgo/fgo.json for one test home
func writeGlobalConfig(t *testing.T, home, content string) {
	t.Helper()
	path := filepath.Join(home, ".fgo", "fgo.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

/// Agent:::TestGlobalConfigDefaultsAndProjectOverride layer global then project config
func TestGlobalConfigDefaultsAndProjectOverride(t *testing.T) {
	home := isolateHome(t)
	writeGlobalConfig(t, home, `{"mode":"learner","userLanguage":"en","scripts":{"dev":["run","."]}}`)
	root := t.TempDir()
	config, err := LoadConfig(root)
	if err != nil {
		t.Fatalf("LoadConfig missing project: %v", err)
	}
	if config.Mode != ModeLearner || config.Language != LanguageEnglish {
		t.Fatalf("global defaults = %+v", config)
	}
	if err := os.WriteFile(ConfigPath(root), []byte(`{"mode":"wild"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	config, err = LoadConfig(root)
	if err != nil {
		t.Fatalf("LoadConfig partial project: %v", err)
	}
	if config.Mode != ModeWild || config.Language != LanguageEnglish {
		t.Fatalf("partial override = %+v, want wild/en", config)
	}
	if err := os.WriteFile(ConfigPath(root), []byte(`{"mode":"pure","userLanguage":"chs"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	config, err = LoadConfig(root)
	if err != nil {
		t.Fatalf("LoadConfig full project: %v", err)
	}
	if config.Mode != ModePure || config.Language != LanguageChinese {
		t.Fatalf("full override = %+v, want pure/chs", config)
	}
	// Scripts-only project config keeps inheriting global defaults.
	if err := os.WriteFile(ConfigPath(root), []byte(`{"scripts":{"build":["build"]}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	config, err = LoadConfig(root)
	if err != nil {
		t.Fatalf("LoadConfig scripts-only project: %v", err)
	}
	if config.Mode != ModeLearner || config.Language != LanguageEnglish {
		t.Fatalf("scripts-only project = %+v, want inherited learner/en", config)
	}
}

/// Agent:::TestInvalidGlobalConfigFails reject malformed global defaults
func TestInvalidGlobalConfigFails(t *testing.T) {
	home := isolateHome(t)
	writeGlobalConfig(t, home, `{"mode":"nope"}`)
	if _, err := LoadConfig(t.TempDir()); err == nil {
		t.Fatal("invalid global fgo.json was accepted")
	}
}
