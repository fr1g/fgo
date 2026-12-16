// Package fgoflags loads project-level FGO settings from root fgo.json.
package fgoflags

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Mode is one FGO user behavior level.
type Mode string

const (
	// ModePure allows only strict FGO syntax and formal FGO wrappers.
	ModePure Mode = "pure"
	// ModeLearner keeps FGO fallbacks but warns about raw Go pitfalls.
	ModeLearner Mode = "learner"
	// ModeWild allows mixing FGO and Go features as before.
	ModeWild Mode = "wild"
)

// Language is one supported FGO user interface language.
type Language string

const (
	// LanguageChinese selects Simplified Chinese.
	LanguageChinese Language = "chs"
	// LanguageEnglish selects English.
	LanguageEnglish Language = "en"
)

// Config is the loaded project configuration from fgo.json.
type Config struct {
	Mode     Mode
	Language Language
}

/// Agent:::ConfigPath build the project fgo.json path
func ConfigPath(root string) string {
	return filepath.Join(root, "fgo.json")
}

/// Agent:::ParseMode validate and normalize a mode string
func ParseMode(value string) (Mode, error) {
	normalized := Mode(strings.ToLower(strings.TrimSpace(value)))
	switch normalized {
	case ModePure, ModeLearner, ModeWild:
		return normalized, nil
	case "":
		return ModeWild, nil
	default:
		return "", fmt.Errorf("invalid FGO mode %q; expected pure, learner or wild", value)
	}
}

/// Agent:::ParseLanguage validate and normalize a language string
func ParseLanguage(value string) (Language, error) {
	normalized := Language(strings.ToLower(strings.TrimSpace(value)))
	switch normalized {
	case LanguageChinese, LanguageEnglish:
		return normalized, nil
	case "":
		return LanguageChinese, nil
	default:
		return "", fmt.Errorf("invalid FGO language %q; expected chs or en", value)
	}
}

// fileConfig is the project configuration stored in root fgo.json.
type fileConfig struct {
	Mode         string `json:"mode"`
	Level        string `json:"level"`
	UserLanguage string `json:"userLanguage"`
}

/// Agent:::GlobalConfigPath build the optional ~/.fgo/fgo.json defaults path
func GlobalConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".fgo", "fgo.json"), nil
}

// configValues are the explicitly set fields from one fgo.json file.
type configValues struct {
	mode        Mode
	modeSet     bool
	language    Language
	languageSet bool
}

/// Agent:::readConfigFile parse explicitly set fields from one fgo.json file
func readConfigFile(path string) (configValues, error) {
	values := configValues{}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return values, nil
		}
		return values, fmt.Errorf("read %s: %w", path, err)
	}
	if strings.TrimSpace(string(data)) == "" {
		return values, nil
	}
	var config fileConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return values, fmt.Errorf("parse %s: %w", path, err)
	}
	modeValue := strings.TrimSpace(config.Mode)
	levelValue := strings.TrimSpace(config.Level)
	if modeValue != "" && levelValue != "" {
		left, leftErr := ParseMode(modeValue)
		right, rightErr := ParseMode(levelValue)
		if leftErr != nil {
			return values, fmt.Errorf("%s: %w", path, leftErr)
		}
		if rightErr != nil {
			return values, fmt.Errorf("%s: %w", path, rightErr)
		}
		if left != right {
			return values, fmt.Errorf("%s: conflicting mode %q and level %q", path, modeValue, levelValue)
		}
		values.mode = left
		values.modeSet = true
	} else if modeValue != "" || levelValue != "" {
		if modeValue == "" {
			modeValue = levelValue
		}
		mode, err := ParseMode(modeValue)
		if err != nil {
			return values, fmt.Errorf("%s: %w", path, err)
		}
		values.mode = mode
		values.modeSet = true
	}
	languageValue := strings.TrimSpace(config.UserLanguage)
	if languageValue != "" {
		language, err := ParseLanguage(languageValue)
		if err != nil {
			return values, fmt.Errorf("%s: %w", path, err)
		}
		values.language = language
		values.languageSet = true
	}
	return values, nil
}

/// Agent:::LoadDefaultConfig read global defaults with built-in fallbacks
func LoadDefaultConfig() (Config, error) {
	result := Config{Mode: ModeWild, Language: LanguageChinese}
	path, err := GlobalConfigPath()
	if err != nil {
		return result, nil
	}
	values, err := readConfigFile(path)
	if err != nil {
		return Config{}, err
	}
	if values.modeSet {
		result.Mode = values.mode
	}
	if values.languageSet {
		result.Language = values.language
	}
	return result, nil
}

/// Agent:::LoadConfig merge global defaults followed by project fgo.json
func LoadConfig(root string) (Config, error) {
	result, err := LoadDefaultConfig()
	if err != nil {
		return Config{}, err
	}
	values, err := readConfigFile(ConfigPath(root))
	if err != nil {
		return Config{}, err
	}
	if values.modeSet {
		result.Mode = values.mode
	}
	if values.languageSet {
		result.Language = values.language
	}
	return result, nil
}

/// Agent:::Load read the resolved project mode, defaulting to wild
func Load(root string) (Mode, error) {
	config, err := LoadConfig(root)
	if err != nil {
		return "", err
	}
	return config.Mode, nil
}
