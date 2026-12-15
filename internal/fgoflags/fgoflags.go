// Package fgoflags loads the project-level FGO user mode configuration.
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

/// Agent:::ConfigPath build the .fgo/fgoflags path for a project root
func ConfigPath(root string) string {
	return filepath.Join(root, ".fgo", "fgoflags")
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

// fileConfig is the JSON object stored in .fgo/fgoflags.
type fileConfig struct {
	Mode  string `json:"mode"`
	Level string `json:"level"`
}

/// Agent:::Load read the project mode, defaulting to wild when absent
func Load(root string) (Mode, error) {
	path := ConfigPath(root)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return ModeWild, nil
		}
		return "", fmt.Errorf("read %s: %w", path, err)
	}
	if strings.TrimSpace(string(data)) == "" {
		return ModeWild, nil
	}
	var config fileConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return "", fmt.Errorf("parse %s: %w", path, err)
	}
	modeValue := strings.TrimSpace(config.Mode)
	levelValue := strings.TrimSpace(config.Level)
	if modeValue != "" && levelValue != "" {
		left, leftErr := ParseMode(modeValue)
		right, rightErr := ParseMode(levelValue)
		if leftErr != nil {
			return "", fmt.Errorf("%s: %w", path, leftErr)
		}
		if rightErr != nil {
			return "", fmt.Errorf("%s: %w", path, rightErr)
		}
		if left != right {
			return "", fmt.Errorf("%s: conflicting mode %q and level %q", path, modeValue, levelValue)
		}
		return left, nil
	}
	if modeValue == "" {
		modeValue = levelValue
	}
	mode, err := ParseMode(modeValue)
	if err != nil {
		return "", fmt.Errorf("%s: %w", path, err)
	}
	return mode, nil
}
