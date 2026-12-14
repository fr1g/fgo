//go:build !windows

package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// fgoPathBlockStart and fgoPathBlockEnd delimit the managed shell PATH block.
const (
	fgoPathBlockStart = "# >>> fgo path >>>"
	fgoPathBlockEnd   = "# <<< fgo path <<<"
)

// unixProfileStyle describes how to write PATH into one shell profile.
type unixProfileStyle string

const (
	profileStylePosix unixProfileStyle = "posix"
	profileStyleFish  unixProfileStyle = "fish"
)

/// Agent:::ensureUserPath persist a directory in the user's shell PATH
func ensureUserPath(dir string, stdout io.Writer) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("find home directory: %w", err)
	}
	profile, style, ok := unixProfileForShell(home, os.Getenv("SHELL"))
	if !ok {
		fmt.Fprintf(stdout, "shell %q is unsupported for automatic PATH setup; add this directory manually:\n%s\n", os.Getenv("SHELL"), manualPathHint(dir))
		return nil
	}
	changed, err := updateUnixProfile(profile, style, dir)
	if err != nil {
		return err
	}
	if changed {
		fmt.Fprintf(stdout, "added %s to PATH in %s\n", dir, profile)
	} else {
		fmt.Fprintf(stdout, "%s is already configured in %s\n", dir, profile)
	}
	fmt.Fprintf(stdout, "open a new terminal or run: source %s\n", shellQuote(profile))
	return nil
}

/// Agent:::unixProfileForShell choose the shell profile file for PATH
func unixProfileForShell(home, shell string) (string, unixProfileStyle, bool) {
	base := filepath.Base(shell)
	if shell == "" {
		base = ""
	}
	switch base {
	case "zsh":
		return filepath.Join(home, ".zshrc"), profileStylePosix, true
	case "fish":
		return filepath.Join(home, ".config", "fish", "config.fish"), profileStyleFish, true
	case "bash":
		bashrc := filepath.Join(home, ".bashrc")
		if fileExists(bashrc) {
			return bashrc, profileStylePosix, true
		}
		bashProfile := filepath.Join(home, ".bash_profile")
		if fileExists(bashProfile) {
			return bashProfile, profileStylePosix, true
		}
		return filepath.Join(home, ".profile"), profileStylePosix, true
	case "", "sh", "dash", "ash", "ksh":
		return filepath.Join(home, ".profile"), profileStylePosix, true
	default:
		return "", "", false
	}
}

/// Agent:::fileExists report whether a regular file exists
func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

/// Agent:::unixPathLine render one shell line that prepends dir to PATH
func unixPathLine(style unixProfileStyle, dir string) string {
	if style == profileStyleFish {
		return "fish_add_path " + shellDoubleQuote(dir, false)
	}
	return `export PATH="` + shellEscapeDouble(dir, true) + `:$PATH"`
}

/// Agent:::shellDoubleQuote wrap a value in double quotes for shell config
func shellDoubleQuote(value string, escapeBacktick bool) string {
	return `"` + shellEscapeDouble(value, escapeBacktick) + `"`
}

/// Agent:::shellEscapeDouble escape characters special inside double quotes
func shellEscapeDouble(value string, escapeBacktick bool) string {
	var builder strings.Builder
	for _, char := range value {
		switch char {
		case '\\', '"', '$':
			builder.WriteRune('\\')
			builder.WriteRune(char)
		case '`':
			if escapeBacktick {
				builder.WriteRune('\\')
			}
			builder.WriteRune(char)
		default:
			builder.WriteRune(char)
		}
	}
	return builder.String()
}

/// Agent:::shellQuote quote a profile path for a user-facing shell command
func shellQuote(value string) string {
	if !strings.ContainsAny(value, " \t\"'\\$`!()[]{}&;|<>*?~#") {
		return value
	}
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

/// Agent:::fgoPathBlock render the managed PATH block for one profile style
func fgoPathBlock(style unixProfileStyle, dir string) string {
	return fgoPathBlockStart + "\n" + unixPathLine(style, dir) + "\n" + fgoPathBlockEnd
}

/// Agent:::updateUnixProfile idempotently write the PATH block into a profile
func updateUnixProfile(profile string, style unixProfileStyle, dir string) (bool, error) {
	data, err := os.ReadFile(profile)
	if err != nil && !os.IsNotExist(err) {
		return false, fmt.Errorf("read %s: %w", profile, err)
	}
	existing := string(data)
	line := unixPathLine(style, dir)
	block := fgoPathBlock(style, dir)
	start := strings.Index(existing, fgoPathBlockStart)
	if start >= 0 {
		rest := existing[start:]
		endOffset := strings.Index(rest, fgoPathBlockEnd)
		if endOffset < 0 {
			return false, fmt.Errorf("%s contains an incomplete fgo path block", profile)
		}
		blockEnd := start + endOffset + len(fgoPathBlockEnd)
		currentBlock := existing[start:blockEnd]
		if currentBlock == block {
			return false, nil
		}
		updated := existing[:start] + block + existing[blockEnd:]
		mode := os.FileMode(0o644)
		if info, statErr := os.Stat(profile); statErr == nil {
			mode = info.Mode().Perm()
		}
		if err := os.WriteFile(profile, []byte(updated), mode); err != nil {
			return false, fmt.Errorf("write %s: %w", profile, err)
		}
		return true, nil
	}
	for _, existingLine := range strings.Split(existing, "\n") {
		if strings.TrimSpace(existingLine) == strings.TrimSpace(line) {
			return false, nil
		}
	}
	updated := existing
	if updated != "" && !strings.HasSuffix(updated, "\n") {
		updated += "\n"
	}
	if updated != "" {
		updated += "\n"
	}
	updated += block + "\n"
	if err := os.MkdirAll(filepath.Dir(profile), 0o755); err != nil {
		return false, fmt.Errorf("create profile directory: %w", err)
	}
	mode := os.FileMode(0o644)
	if info, statErr := os.Stat(profile); statErr == nil {
		mode = info.Mode().Perm()
	}
	if err := os.WriteFile(profile, []byte(updated), mode); err != nil {
		return false, fmt.Errorf("write %s: %w", profile, err)
	}
	return true, nil
}

/// Agent:::removeUserPath remove managed PATH blocks for a directory
func removeUserPath(dir string, stdout io.Writer) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("find home directory: %w", err)
	}
	removed := false
	for _, profile := range unixProfileCandidates(home) {
		style := profileStyleForPath(profile)
		changed, err := removeUnixProfileBlock(profile, style, dir)
		if err != nil {
			return err
		}
		if changed {
			fmt.Fprintf(stdout, "removed PATH entry for %s from %s\n", dir, profile)
			removed = true
		}
	}
	if !removed {
		fmt.Fprintf(stdout, "no managed PATH entry for %s found\n", dir)
	}
	return nil
}

/// Agent:::unixProfileCandidates list profile files that may contain fgo PATH blocks
func unixProfileCandidates(home string) []string {
	candidates := []string{
		filepath.Join(home, ".zshrc"),
		filepath.Join(home, ".bashrc"),
		filepath.Join(home, ".bash_profile"),
		filepath.Join(home, ".profile"),
		filepath.Join(home, ".config", "fish", "config.fish"),
	}
	seen := make(map[string]bool, len(candidates))
	unique := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		cleaned := filepath.Clean(candidate)
		if seen[cleaned] {
			continue
		}
		seen[cleaned] = true
		unique = append(unique, cleaned)
	}
	return unique
}

/// Agent:::profileStyleForPath infer shell syntax from a profile path
func profileStyleForPath(profile string) unixProfileStyle {
	if filepath.Base(profile) == "config.fish" {
		return profileStyleFish
	}
	return profileStylePosix
}

/// Agent:::removeUnixProfileBlock delete a matching managed PATH block
func removeUnixProfileBlock(profile string, style unixProfileStyle, dir string) (bool, error) {
	data, err := os.ReadFile(profile)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, fmt.Errorf("read %s: %w", profile, err)
	}
	text := string(data)
	targetLine := strings.TrimSpace(unixPathLine(style, dir))
	changed := false
	searchFrom := 0
	for {
		relativeStart := strings.Index(text[searchFrom:], fgoPathBlockStart)
		if relativeStart < 0 {
			break
		}
		start := searchFrom + relativeStart
		relativeEnd := strings.Index(text[start:], fgoPathBlockEnd)
		if relativeEnd < 0 {
			return false, fmt.Errorf("%s contains an incomplete fgo path block", profile)
		}
		end := start + relativeEnd + len(fgoPathBlockEnd)
		block := text[start:end]
		if blockContainsLine(block, targetLine) {
			removeStart := start
			if removeStart > 0 && text[removeStart-1] == '\n' {
				removeStart--
			}
			removeEnd := end
			if removeEnd < len(text) && text[removeEnd] == '\n' {
				removeEnd++
			}
			text = text[:removeStart] + text[removeEnd:]
			changed = true
			searchFrom = removeStart
			continue
		}
		searchFrom = end
	}
	if !changed {
		return false, nil
	}
	mode := os.FileMode(0o644)
	if info, statErr := os.Stat(profile); statErr == nil {
		mode = info.Mode().Perm()
	}
	if err := os.WriteFile(profile, []byte(text), mode); err != nil {
		return false, fmt.Errorf("write %s: %w", profile, err)
	}
	return true, nil
}

/// Agent:::blockContainsLine report whether a managed block contains a line
func blockContainsLine(block, target string) bool {
	for _, line := range strings.Split(block, "\n") {
		if strings.TrimSpace(line) == target {
			return true
		}
	}
	return false
}

/// Agent:::manualPathHint return a copy-paste PATH setup command
func manualPathHint(dir string) string {
	return `export PATH="` + shellEscapeDouble(dir, true) + `:$PATH"`
}
