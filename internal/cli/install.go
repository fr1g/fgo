package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// installOptions are command-line options for fgo install.
type installOptions struct {
	Dir    string
	NoPath bool
}

// installExecutable resolves the binary to copy; tests may replace it.
var installExecutable = os.Executable

// installBinaryVersion reads the version reported by an installed binary.
var installBinaryVersion = readBinaryVersion

/// Agent:::readBinaryVersion run fgo version on another fgo binary
func readBinaryVersion(path string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, path, "version").Output() // ask existing binary for its version
	if err != nil {
		return "", fmt.Errorf("run %s version: %w", path, err)
	}
	version := parseFgoVersionOutput(string(output))
	if version == "" {
		return "", fmt.Errorf("%s version output has no version", path)
	}
	return version, nil
}

/// Agent:::parseFgoVersionOutput extract the version token from fgo version output
func parseFgoVersionOutput(output string) string {
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) >= 2 && fields[0] == "fgo" {
			return fields[1]
		}
	}
	return ""
}

/// Agent:::parseFgoVersion parse a semantic version into core and prerelease parts
func parseFgoVersion(value string) ([]int, []string, bool) {
	text := strings.TrimSpace(value)
	text = strings.TrimPrefix(text, "v")
	text = strings.TrimPrefix(text, "V")
	if index := strings.Index(text, "+"); index >= 0 {
		text = text[:index]
	}
	var prerelease []string
	if index := strings.Index(text, "-"); index >= 0 {
		rawPrerelease := text[index+1:]
		text = text[:index]
		if rawPrerelease != "" {
			prerelease = strings.Split(rawPrerelease, ".")
		}
	}
	if text == "" {
		return nil, nil, false
	}
	core := make([]int, 0, 3)
	for _, part := range strings.Split(text, ".") {
		if part == "" {
			return nil, nil, false
		}
		number, err := strconv.Atoi(part)
		if err != nil || number < 0 {
			return nil, nil, false
		}
		core = append(core, number)
	}
	return core, prerelease, true
}

/// Agent:::compareFgoVersions compare two versions with semver-like ordering
func compareFgoVersions(existing, current string) int {
	existingCore, existingPre, existingOK := parseFgoVersion(existing)
	currentCore, currentPre, currentOK := parseFgoVersion(current)
	if !existingOK || !currentOK {
		return strings.Compare(existing, current)
	}
	coreLength := len(existingCore)
	if len(currentCore) > coreLength {
		coreLength = len(currentCore)
	}
	for index := 0; index < coreLength; index++ {
		existingNumber := 0
		if index < len(existingCore) {
			existingNumber = existingCore[index]
		}
		currentNumber := 0
		if index < len(currentCore) {
			currentNumber = currentCore[index]
		}
		if existingNumber < currentNumber {
			return -1
		}
		if existingNumber > currentNumber {
			return 1
		}
	}
	if len(existingPre) == 0 && len(currentPre) == 0 {
		return 0
	}
	if len(existingPre) == 0 {
		return 1
	}
	if len(currentPre) == 0 {
		return -1
	}
	preLength := len(existingPre)
	if len(currentPre) > preLength {
		preLength = len(currentPre)
	}
	for index := 0; index < preLength; index++ {
		if index >= len(existingPre) {
			return -1
		}
		if index >= len(currentPre) {
			return 1
		}
		existingPart := existingPre[index]
		currentPart := currentPre[index]
		existingNumber, existingErr := strconv.Atoi(existingPart)
		currentNumber, currentErr := strconv.Atoi(currentPart)
		switch {
		case existingErr == nil && currentErr == nil:
			if existingNumber < currentNumber {
				return -1
			}
			if existingNumber > currentNumber {
				return 1
			}
		case existingErr == nil && currentErr != nil:
			return -1
		case existingErr != nil && currentErr == nil:
			return 1
		default:
			if comparison := strings.Compare(existingPart, currentPart); comparison != 0 {
				return comparison
			}
		}
	}
	return 0
}

/// Agent:::versionChangeLabel describe the direction between two versions
func versionChangeLabel(existing, current string) string {
	switch compareFgoVersions(existing, current) {
	case -1:
		return "upgrade"
	case 1:
		return "downgrade"
	default:
		return "same version"
	}
}

/// Agent:::parseInstallArgs parse command-line options for fgo install
func parseInstallArgs(cwd string, args []string) (installOptions, error) {
	options := installOptions{}
	for index := 0; index < len(args); index++ {
		arg := args[index]
		switch {
		case arg == "--dir":
			if index+1 >= len(args) || strings.TrimSpace(args[index+1]) == "" {
				return options, fmt.Errorf("--dir requires a directory")
			}
			resolved, err := resolveUserPath(cwd, args[index+1])
			if err != nil {
				return options, err
			}
			options.Dir = resolved
			index++
		case strings.HasPrefix(arg, "--dir="):
			value := strings.TrimPrefix(arg, "--dir=")
			if strings.TrimSpace(value) == "" {
				return options, fmt.Errorf("--dir requires a directory")
			}
			resolved, err := resolveUserPath(cwd, value)
			if err != nil {
				return options, err
			}
			options.Dir = resolved
		case arg == "--no-path":
			options.NoPath = true
		default:
			return options, fmt.Errorf("unknown install argument %q", arg)
		}
	}
	return options, nil
}

/// Agent:::parseUninstallArgs parse command-line options for fgo uninstall
func parseUninstallArgs(cwd string, args []string) (installOptions, error) {
	options := installOptions{}
	for index := 0; index < len(args); index++ {
		arg := args[index]
		switch {
		case arg == "--dir":
			if index+1 >= len(args) || strings.TrimSpace(args[index+1]) == "" {
				return options, fmt.Errorf("--dir requires a directory")
			}
			resolved, err := resolveUserPath(cwd, args[index+1])
			if err != nil {
				return options, err
			}
			options.Dir = resolved
			index++
		case strings.HasPrefix(arg, "--dir="):
			value := strings.TrimPrefix(arg, "--dir=")
			if strings.TrimSpace(value) == "" {
				return options, fmt.Errorf("--dir requires a directory")
			}
			resolved, err := resolveUserPath(cwd, value)
			if err != nil {
				return options, err
			}
			options.Dir = resolved
		case arg == "--no-path":
			options.NoPath = true
		default:
			return options, fmt.Errorf("unknown uninstall argument %q", arg)
		}
	}
	return options, nil
}

/// Agent:::commandUninstall remove the installed fgo binary and its PATH entry
func (a *App) commandUninstall(args []string) int {
	options, err := parseUninstallArgs(a.Cwd, args)
	if err != nil {
		return a.fail(err)
	}
	dir, err := a.resolveInstallDir(options)
	if err != nil {
		return a.fail(err)
	}
	target := filepath.Join(dir, installBinaryName())
	if info, statErr := os.Stat(target); statErr == nil {
		if info.IsDir() {
			return a.fail(fmt.Errorf("uninstall target %s is a directory", target))
		}
		if err := os.Remove(target); err != nil { // delete installed binary
			return a.fail(fmt.Errorf("remove %s: %w", target, err))
		}
		fmt.Fprintf(a.Stdout, "removed %s\n", target)
	} else if os.IsNotExist(statErr) {
		fmt.Fprintf(a.Stdout, "fgo is not installed at %s\n", target)
	} else {
		return a.fail(fmt.Errorf("stat install target %s: %w", target, statErr))
	}
	if entries, readErr := os.ReadDir(dir); readErr == nil && len(entries) == 0 {
		if err := os.Remove(dir); err == nil { // remove directory only when empty
			fmt.Fprintf(a.Stdout, "removed empty directory %s\n", dir)
		}
	}
	if options.NoPath {
		fmt.Fprintf(a.Stdout, "PATH was not modified; remove %s from PATH manually if needed\n", dir)
		return 0
	}
	if err := removeUserPath(dir, a.Stdout); err != nil { // clean managed PATH entry
		return a.fail(fmt.Errorf("%w; fgo was removed from %s, but PATH could not be cleaned automatically", err, dir))
	}
	return 0
}

/// Agent:::commandInstall copy this fgo binary into ~/.fgo and configure PATH
func (a *App) commandInstall(args []string) int {
	options, err := parseInstallArgs(a.Cwd, args)
	if err != nil {
		return a.fail(err)
	}
	dir, err := a.resolveInstallDir(options)
	if err != nil {
		return a.fail(err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return a.fail(fmt.Errorf("create install directory %s: %w", dir, err))
	}
	source, err := installExecutable()
	if err != nil {
		return a.fail(fmt.Errorf("locate current executable: %w", err))
	}
	if resolved, evalErr := filepath.EvalSymlinks(source); evalErr == nil {
		source = resolved
	}
	sourceInfo, err := os.Stat(source)
	if err != nil {
		return a.fail(fmt.Errorf("stat current executable: %w", err))
	}
	target := filepath.Join(dir, installBinaryName())
	targetExists := false
	sameFile := false
	if targetInfo, statErr := os.Stat(target); statErr == nil {
		if targetInfo.IsDir() {
			return a.fail(fmt.Errorf("install target %s is a directory", target))
		}
		targetExists = true
		sameFile = os.SameFile(sourceInfo, targetInfo)
	} else if !os.IsNotExist(statErr) {
		return a.fail(fmt.Errorf("stat install target %s: %w", target, statErr))
	}
	newVersion := Version
	if targetExists {
		existingVersion := ""
		if sameFile {
			existingVersion = newVersion
		} else {
			value, versionErr := installBinaryVersion(target) // compare versions before overwriting
			if versionErr != nil {
				fmt.Fprintf(a.Stderr, "fgo: warning: cannot read existing version from %s: %v\n", target, versionErr)
			} else {
				existingVersion = value
			}
		}
		if existingVersion != "" {
			fmt.Fprintf(a.Stdout, "existing fgo at %s: %s\n", target, existingVersion)
			fmt.Fprintf(a.Stdout, "new fgo: %s\n", newVersion)
			fmt.Fprintf(a.Stdout, "version comparison: %s -> %s (%s)\n", existingVersion, newVersion, versionChangeLabel(existingVersion, newVersion))
		} else {
			fmt.Fprintf(a.Stdout, "existing fgo at %s: version unknown\n", target)
			fmt.Fprintf(a.Stdout, "new fgo: %s\n", newVersion)
		}
	}
	if sameFile {
		fmt.Fprintf(a.Stdout, "fgo is already installed at %s\n", target)
	} else {
		if err := copyExecutable(source, target); err != nil { // replace target binary atomically
			return a.fail(err)
		}
		fmt.Fprintf(a.Stdout, "installed fgo %s to %s\n", newVersion, target)
	}
	if dirInPath(dir, os.Getenv("PATH"), runtime.GOOS) {
		fmt.Fprintf(a.Stdout, "%s is already in PATH\n", dir)
		return 0
	}
	if options.NoPath {
		fmt.Fprintf(a.Stdout, "%s is not in PATH; add it with:\n%s\n", dir, manualPathHint(dir))
		return 0
	}
	if err := ensureUserPath(dir, a.Stdout); err != nil { // persist PATH for future shells
		return a.fail(fmt.Errorf("%w; fgo was installed at %s, but PATH could not be updated automatically", err, target))
	}
	return 0
}

/// Agent:::resolveInstallDir choose the install directory under the user home
func (a *App) resolveInstallDir(options installOptions) (string, error) {
	if options.Dir != "" {
		return options.Dir, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find home directory: %w", err)
	}
	return filepath.Join(home, ".fgo"), nil
}

/// Agent:::installBinaryName return the installed executable file name
func installBinaryName() string {
	if runtime.GOOS == "windows" {
		return "fgo.exe"
	}
	return "fgo"
}

/// Agent:::copyExecutable copy a binary into place through a temp file
func copyExecutable(source, target string) error {
	input, err := os.Open(source)
	if err != nil {
		return fmt.Errorf("open current executable: %w", err)
	}
	defer input.Close()
	sourceInfo, statErr := input.Stat()
	directory := filepath.Dir(target)
	temp, err := os.CreateTemp(directory, ".fgo-install-*")
	if err != nil {
		return fmt.Errorf("create temporary install file: %w", err)
	}
	tempPath := temp.Name()
	cleanup := func() {
		_ = os.Remove(tempPath)
	}
	if _, err := io.Copy(temp, input); err != nil { // copy executable bytes
		_ = temp.Close()
		cleanup()
		return fmt.Errorf("copy executable: %w", err)
	}
	if err := temp.Chmod(0o755); err != nil {
		_ = temp.Close()
		cleanup()
		return fmt.Errorf("set executable permissions: %w", err)
	}
	if err := temp.Close(); err != nil {
		cleanup()
		return fmt.Errorf("close temporary install file: %w", err)
	}
	if statErr == nil { // keep build time available as fallback version timestamp
		_ = os.Chtimes(tempPath, sourceInfo.ModTime(), sourceInfo.ModTime())
	}
	if runtime.GOOS == "windows" {
		if _, err := os.Stat(target); err == nil {
			if err := os.Remove(target); err != nil {
				cleanup()
				return fmt.Errorf("replace %s: %w", target, err)
			}
		}
	}
	if err := os.Rename(tempPath, target); err != nil { // move into final location
		cleanup()
		return fmt.Errorf("install fgo to %s: %w", target, err)
	}
	return nil
}

/// Agent:::dirInPath report whether a directory is listed in PATH
func dirInPath(dir, pathValue, goos string) bool {
	target := filepath.Clean(dir)
	if goos != "windows" {
		if absolute, err := filepath.Abs(target); err == nil {
			target = absolute
		}
	}
	separator := ":"
	if goos == "windows" {
		separator = ";"
	}
	for _, entry := range strings.Split(pathValue, separator) {
		if entry == "" {
			continue
		}
		candidate := filepath.Clean(entry)
		if goos != "windows" {
			if absolute, err := filepath.Abs(candidate); err == nil {
				candidate = absolute
			}
		}
		if goos == "windows" {
			if strings.EqualFold(candidate, target) {
				return true
			}
			continue
		}
		if candidate == target {
			return true
		}
	}
	return false
}
