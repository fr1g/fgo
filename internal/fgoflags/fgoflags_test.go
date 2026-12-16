package fgoflags

import (
	"os"
	"path/filepath"
	"testing"
)

/// Agent:::TestConfigPath build project config path
func TestConfigPath(t *testing.T) {
	if got := ConfigPath("/tmp/project"); got != filepath.Join("/tmp/project", ".fgo", "fgoflags") {
		t.Fatalf("ConfigPath = %q", got)
	}
}

/// Agent:::TestLoadDefaultsToWild when config is missing or empty
func TestLoadDefaultsToWild(t *testing.T) {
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
	cases := []struct {
		content string
		want    Language
	}{
		{``, LanguageChinese},
		{`{}`, LanguageChinese},
		{`{"language":"chs"}`, LanguageChinese},
		{`{"language":"en"}`, LanguageEnglish},
		{`{"language":" EN "}`, LanguageEnglish},
		{`{"mode":"pure","language":"en"}`, LanguageEnglish},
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
	writeFlags(t, root, `{"language":"jp"}`)
	if _, err := LoadConfig(root); err == nil {
		t.Fatal("invalid language was accepted")
	}
}

/// Agent:::writeFlags write a test fgoflags file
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
