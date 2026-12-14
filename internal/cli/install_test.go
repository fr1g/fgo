package cli

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

/// Agent:::withFakeInstallExecutable replace the installed executable source
func withFakeInstallExecutable(t *testing.T, content string) string {
	t.Helper()
	source := filepath.Join(t.TempDir(), "fake-fgo")
	if err := os.WriteFile(source, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
	old := installExecutable
	installExecutable = func() (string, error) { return source, nil }
	t.Cleanup(func() { installExecutable = old })
	return source
}

/// Agent:::TestParseInstallArgs parse install flags and paths
func TestParseInstallArgs(t *testing.T) {
	cwd := t.TempDir()
	options, err := parseInstallArgs(cwd, []string{"--dir", "tools/bin", "--no-path"})
	if err != nil {
		t.Fatal(err)
	}
	if options.Dir != filepath.Join(cwd, "tools", "bin") || !options.NoPath {
		t.Fatalf("unexpected options: %+v", options)
	}
	options, err = parseInstallArgs(cwd, []string{"--dir=/tmp/fgo-bin"})
	if err != nil {
		t.Fatal(err)
	}
	if options.Dir != "/tmp/fgo-bin" || options.NoPath {
		t.Fatalf("unexpected options: %+v", options)
	}
	for _, args := range [][]string{{"--dir"}, {"--dir="}, {"--unknown"}, {"extra"}} {
		if _, err := parseInstallArgs(cwd, args); err == nil {
			t.Errorf("parseInstallArgs(%v) unexpectedly succeeded", args)
		}
	}
}

/// Agent:::TestDirInPath match PATH entries per platform
func TestDirInPath(t *testing.T) {
	if !dirInPath("/opt/fgo/bin", "/usr/bin:/opt/fgo/bin", "linux") {
		t.Fatal("existing unix PATH entry was not detected")
	}
	if dirInPath("/opt/fgo/bin", "/usr/bin:/opt/other/bin", "linux") {
		t.Fatal("missing unix PATH entry was reported present")
	}
	if dirInPath("/opt/fgo", "/opt/fgo/bin", "linux") {
		t.Fatal("PATH prefix matched incorrectly")
	}
	if !dirInPath(`C:\Tools\fgo`, `C:\Windows;C:\Tools\fgo`, "windows") {
		t.Fatal("windows PATH entry was not matched")
	}
	if !dirInPath(`C:\Tools\fgo`, `C:\Windows;c:\tools\FGO`, "windows") {
		t.Fatal("windows PATH comparison should ignore case")
	}
}

/// Agent:::TestCopyExecutable copy bytes and executable permissions
func TestCopyExecutable(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source")
	if err := os.WriteFile(source, []byte("first-version"), 0o644); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(root, "bin", "fgo")
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := copyExecutable(source, target); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(target)
	if err != nil || string(data) != "first-version" {
		t.Fatalf("copied content = %q, err %v", data, err)
	}
	info, err := os.Stat(target)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0o111 == 0 {
		t.Fatalf("copied file is not executable: %v", info.Mode())
	}
	if err := os.WriteFile(source, []byte("second-version"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := copyExecutable(source, target); err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile(target)
	if err != nil || string(data) != "second-version" {
		t.Fatalf("overwritten content = %q, err %v", data, err)
	}
}

/// Agent:::TestInstallCommandCopyNoPath install with --no-path and idempotency
func TestInstallCommandCopyNoPath(t *testing.T) {
	source := withFakeInstallExecutable(t, "fake-fgo-binary")
	installDir := filepath.Join(t.TempDir(), "bin")
	code, stdout, stderr := runCli(t, "install", "--dir", installDir, "--no-path")
	if code != 0 {
		t.Fatalf("install exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	target := filepath.Join(installDir, installBinaryName())
	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "fake-fgo-binary" {
		t.Fatalf("installed content = %q", data)
	}
	if !strings.Contains(stdout, "installed fgo "+Version) || !strings.Contains(stdout, "not in PATH") {
		t.Fatalf("unexpected install output:\n%s", stdout)
	}
	_ = source
	installExecutable = func() (string, error) { return target, nil }
	code, stdout, stderr = runCli(t, "install", "--dir", installDir, "--no-path")
	if code != 0 {
		t.Fatalf("second install exited %d\n%s", code, stderr)
	}
	if !strings.Contains(stdout, "already installed") {
		t.Fatalf("second install did not detect existing binary:\n%s", stdout)
	}
}

/// Agent:::TestInstallCommandUsesHomeFgoDirectory ignore GOBIN and use ~/.fgo
func TestInstallCommandUsesHomeFgoDirectory(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("HOME override behavior")
	}
	withFakeInstallExecutable(t, "fake-fgo-binary")
	home := t.TempDir()
	ignoredGobin := filepath.Join(t.TempDir(), "gobin")
	t.Setenv("HOME", home)
	t.Setenv("GOBIN", ignoredGobin)
	code, stdout, stderr := runCli(t, "install", "--no-path")
	if code != 0 {
		t.Fatalf("install exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	target := filepath.Join(home, ".fgo", installBinaryName())
	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("expected binary under ~/.fgo: %v", err)
	}
	if string(data) != "fake-fgo-binary" {
		t.Fatalf("installed content = %q", data)
	}
	if _, err := os.Stat(filepath.Join(ignoredGobin, installBinaryName())); !os.IsNotExist(err) {
		t.Fatalf("GOBIN should not be used for default install: %v", err)
	}
	if !strings.Contains(stdout, "installed fgo "+Version) {
		t.Fatalf("install output does not include version:\n%s", stdout)
	}
}

/// Agent:::TestParseFgoVersionOutput extract versions from CLI output
func TestParseFgoVersionOutput(t *testing.T) {
	output := "fgo 1.2.3 (go1.24 darwin/arm64), itsmygo tables: 25\n"
	if got := parseFgoVersionOutput(output); got != "1.2.3" {
		t.Fatalf("parseFgoVersionOutput = %q", got)
	}
	if got := parseFgoVersionOutput("unexpected"); got != "" {
		t.Fatalf("parseFgoVersionOutput garbage = %q", got)
	}
}

/// Agent:::TestCompareFgoVersions order release and prerelease versions
func TestCompareFgoVersions(t *testing.T) {
	cases := []struct {
		existing string
		current  string
		want     int
	}{
		{"0.1.0", "0.1.1", -1},
		{"v1.2.0", "1.2.0", 0},
		{"2.0.0", "1.9.9", 1},
		{"1.0.0-dev", "1.0.0", -1},
		{"1.0.0-rc.1", "1.0.0-rc.2", -1},
		{"1.0.0-alpha", "1.0.0-beta", -1},
		{"unknown", "unknown", 0},
	}
	for _, item := range cases {
		if got := compareFgoVersions(item.existing, item.current); got != item.want {
			t.Errorf("compareFgoVersions(%q, %q) = %d, want %d", item.existing, item.current, got, item.want)
		}
	}
}

/// Agent:::TestInstallCommandPrintsVersionComparison report old and new versions
func TestInstallCommandPrintsVersionComparison(t *testing.T) {
	cases := []struct {
		existing string
		label    string
	}{
		{"0.0.9", "(upgrade)"},
		{"9.0.0", "(downgrade)"},
		{Version, "(same version)"},
	}
	for _, item := range cases {
		t.Run(item.label, func(t *testing.T) {
			withFakeInstallExecutable(t, "new-fgo-binary")
			installDir := filepath.Join(t.TempDir(), "bin")
			if err := os.MkdirAll(installDir, 0o755); err != nil {
				t.Fatal(err)
			}
			target := filepath.Join(installDir, installBinaryName())
			if err := os.WriteFile(target, []byte("old-fgo-binary"), 0o755); err != nil {
				t.Fatal(err)
			}
			oldVersion := installBinaryVersion
			installBinaryVersion = func(path string) (string, error) { return item.existing, nil }
			t.Cleanup(func() { installBinaryVersion = oldVersion })
			code, stdout, stderr := runCli(t, "install", "--dir", installDir, "--no-path")
			if code != 0 {
				t.Fatalf("install exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
			}
			for _, fragment := range []string{"existing fgo at", item.existing, "new fgo: " + Version, "version comparison:", item.label} {
				if !strings.Contains(stdout, fragment) {
					t.Errorf("install output missing %q:\n%s", fragment, stdout)
				}
			}
			data, err := os.ReadFile(target)
			if err != nil {
				t.Fatal(err)
			}
			if string(data) != "new-fgo-binary" {
				t.Fatalf("target was not overwritten: %q", data)
			}
		})
	}
}

/// Agent:::TestInstallCommandWritesZshProfile append PATH block once
func TestInstallCommandWritesZshProfile(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix shell profile behavior")
	}
	withFakeInstallExecutable(t, "fake-fgo-binary")
	home := t.TempDir()
	if err := os.WriteFile(filepath.Join(home, ".zshrc"), []byte("existing line\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("SHELL", "/bin/zsh")
	installDir := filepath.Join(t.TempDir(), "bin")
	code, stdout, stderr := runCli(t, "install", "--dir", installDir)
	if code != 0 {
		t.Fatalf("install exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	profilePath := filepath.Join(home, ".zshrc")
	data, err := os.ReadFile(profilePath)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if !strings.Contains(text, "existing line") {
		t.Fatalf("existing profile content was lost:\n%s", text)
	}
	if !strings.Contains(text, fgoPathBlockStart) || !strings.Contains(text, fgoPathBlockEnd) {
		t.Fatalf("PATH markers were not written:\n%s", text)
	}
	if !strings.Contains(text, `export PATH="`+installDir+`:$PATH"`) {
		t.Fatalf("PATH line was not written:\n%s", text)
	}
	info, err := os.Stat(profilePath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("profile permissions changed to %v", info.Mode().Perm())
	}
	if !strings.Contains(stdout, "added") {
		t.Fatalf("unexpected install output:\n%s", stdout)
	}

	code, stdout, stderr = runCli(t, "install", "--dir", installDir)
	if code != 0 {
		t.Fatalf("second install exited %d\n%s", code, stderr)
	}
	data, err = os.ReadFile(profilePath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(data), fgoPathBlockStart) != 1 {
		t.Fatalf("PATH block was duplicated:\n%s", data)
	}
	if !strings.Contains(stdout, "already configured") {
		t.Fatalf("second install did not report configured PATH:\n%s", stdout)
	}
}

/// Agent:::TestInstallCommandSkipsProfileWhenAlreadyInPath do not edit profile
func TestInstallCommandSkipsProfileWhenAlreadyInPath(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix shell profile behavior")
	}
	withFakeInstallExecutable(t, "fake-fgo-binary")
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("SHELL", "/bin/zsh")
	installDir := filepath.Join(t.TempDir(), "bin")
	t.Setenv("PATH", installDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	code, stdout, stderr := runCli(t, "install", "--dir", installDir)
	if code != 0 {
		t.Fatalf("install exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "already in PATH") {
		t.Fatalf("unexpected install output:\n%s", stdout)
	}
	if _, err := os.Stat(filepath.Join(home, ".zshrc")); !os.IsNotExist(err) {
		t.Fatalf("profile was modified even though directory was in PATH: %v", err)
	}
}

/// Agent:::TestInstallCommandUnknownShell prints manual instructions
func TestInstallCommandUnknownShell(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix shell profile behavior")
	}
	withFakeInstallExecutable(t, "fake-fgo-binary")
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("SHELL", "/bin/tcsh")
	installDir := filepath.Join(t.TempDir(), "bin")
	code, stdout, stderr := runCli(t, "install", "--dir", installDir)
	if code != 0 {
		t.Fatalf("install exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "unsupported") || !strings.Contains(stdout, "export PATH=") {
		t.Fatalf("missing manual PATH instructions:\n%s", stdout)
	}
	entries, err := os.ReadDir(home)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("unknown shell modified home directory: %v", entries)
	}
}

/// Agent:::TestUnixProfileForShell choose profiles for supported shells
func TestUnixProfileForShell(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix shell profile behavior")
	}
	home := t.TempDir()
	profile, style, ok := unixProfileForShell(home, "/bin/zsh")
	if !ok || profile != filepath.Join(home, ".zshrc") || style != profileStylePosix {
		t.Fatalf("zsh profile = %q %q %v", profile, style, ok)
	}
	profile, style, ok = unixProfileForShell(home, "/usr/local/bin/fish")
	if !ok || profile != filepath.Join(home, ".config", "fish", "config.fish") || style != profileStyleFish {
		t.Fatalf("fish profile = %q %q %v", profile, style, ok)
	}
	profile, _, ok = unixProfileForShell(home, "/bin/bash")
	if !ok || profile != filepath.Join(home, ".profile") {
		t.Fatalf("bash profile = %q %v", profile, ok)
	}
	if err := os.WriteFile(filepath.Join(home, ".bashrc"), []byte(""), 0o644); err != nil {
		t.Fatal(err)
	}
	profile, _, ok = unixProfileForShell(home, "/bin/bash")
	if !ok || profile != filepath.Join(home, ".bashrc") {
		t.Fatalf("bash profile with .bashrc = %q %v", profile, ok)
	}
	profile, _, ok = unixProfileForShell(home, "")
	if !ok || profile != filepath.Join(home, ".profile") {
		t.Fatalf("empty shell profile = %q %v", profile, ok)
	}
	if _, _, ok := unixProfileForShell(home, "/bin/tcsh"); ok {
		t.Fatal("tcsh should be unsupported")
	}
}

/// Agent:::TestUpdateUnixProfileHandlesSpaces escape paths in profile lines
func TestUpdateUnixProfileHandlesSpaces(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix shell profile behavior")
	}
	profile := filepath.Join(t.TempDir(), "profile")
	dir := `/tmp/fgo $bin"quote`
	changed, err := updateUnixProfile(profile, profileStylePosix, dir)
	if err != nil || !changed {
		t.Fatalf("updateUnixProfile changed=%v err=%v", changed, err)
	}
	data, err := os.ReadFile(profile)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `export PATH="/tmp/fgo \$bin\"quote:$PATH"`) {
		t.Fatalf("path was not escaped:\n%s", data)
	}
	changed, err = updateUnixProfile(profile, profileStylePosix, dir)
	if err != nil || changed {
		t.Fatalf("idempotent updateUnixProfile changed=%v err=%v", changed, err)
	}
}

/// Agent:::TestParseUninstallArgs parse uninstall flags and paths
func TestParseUninstallArgs(t *testing.T) {
	cwd := t.TempDir()
	options, err := parseUninstallArgs(cwd, []string{"--dir", "bin", "--no-path"})
	if err != nil {
		t.Fatal(err)
	}
	if options.Dir != filepath.Join(cwd, "bin") || !options.NoPath {
		t.Fatalf("unexpected options: %+v", options)
	}
	options, err = parseUninstallArgs(cwd, []string{"--dir=/tmp/fgo-bin"})
	if err != nil {
		t.Fatal(err)
	}
	if options.Dir != "/tmp/fgo-bin" || options.NoPath {
		t.Fatalf("unexpected options: %+v", options)
	}
	for _, args := range [][]string{{"--dir"}, {"--dir="}, {"--unknown"}, {"extra"}} {
		if _, err := parseUninstallArgs(cwd, args); err == nil {
			t.Errorf("parseUninstallArgs(%v) unexpectedly succeeded", args)
		}
	}
}

/// Agent:::TestUninstallCommandRemovesBinaryAndDirectory remove binary and empty dir
func TestUninstallCommandRemovesBinaryAndDirectory(t *testing.T) {
	withFakeInstallExecutable(t, "fake-fgo-binary")
	installDir := filepath.Join(t.TempDir(), "bin")
	code, _, stderr := runCli(t, "install", "--dir", installDir, "--no-path")
	if code != 0 {
		t.Fatalf("install exited %d\n%s", code, stderr)
	}
	code, stdout, stderr := runCli(t, "uninstall", "--dir", installDir, "--no-path")
	if code != 0 {
		t.Fatalf("uninstall exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "removed "+filepath.Join(installDir, installBinaryName())) {
		t.Fatalf("uninstall output missing removed path:\n%s", stdout)
	}
	if !strings.Contains(stdout, "removed empty directory") {
		t.Fatalf("uninstall output missing empty directory:\n%s", stdout)
	}
	if _, err := os.Stat(filepath.Join(installDir, installBinaryName())); !os.IsNotExist(err) {
		t.Fatalf("binary still exists: %v", err)
	}
	if _, err := os.Stat(installDir); !os.IsNotExist(err) {
		t.Fatalf("empty install directory still exists: %v", err)
	}
	code, stdout, stderr = runCli(t, "uninstall", "--dir", installDir, "--no-path")
	if code != 0 {
		t.Fatalf("second uninstall exited %d\n%s", code, stderr)
	}
	if !strings.Contains(stdout, "not installed") {
		t.Fatalf("second uninstall did not report missing binary:\n%s", stdout)
	}
}

/// Agent:::TestUninstallKeepsNonEmptyDirectory preserve unrelated files
func TestUninstallKeepsNonEmptyDirectory(t *testing.T) {
	installDir := filepath.Join(t.TempDir(), "bin")
	if err := os.MkdirAll(installDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(installDir, installBinaryName()), []byte("old-fgo"), 0o755); err != nil {
		t.Fatal(err)
	}
	keep := filepath.Join(installDir, "keep.txt")
	if err := os.WriteFile(keep, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, stderr := runCli(t, "uninstall", "--dir", installDir, "--no-path")
	if code != 0 {
		t.Fatalf("uninstall exited %d\n%s", code, stderr)
	}
	if _, err := os.Stat(filepath.Join(installDir, installBinaryName())); !os.IsNotExist(err) {
		t.Fatalf("binary still exists: %v", err)
	}
	data, err := os.ReadFile(keep)
	if err != nil || string(data) != "keep" {
		t.Fatalf("unrelated file was damaged: %q, %v", data, err)
	}
	if _, err := os.Stat(installDir); err != nil {
		t.Fatalf("non-empty directory was removed: %v", err)
	}
}

/// Agent:::TestUninstallCommandDefaultHome uninstall ~/.fgo binary
func TestUninstallCommandDefaultHome(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("HOME override behavior")
	}
	withFakeInstallExecutable(t, "fake-fgo-binary")
	home := t.TempDir()
	t.Setenv("HOME", home)
	code, _, stderr := runCli(t, "install", "--no-path")
	if code != 0 {
		t.Fatalf("install exited %d\n%s", code, stderr)
	}
	target := filepath.Join(home, ".fgo", installBinaryName())
	if _, err := os.Stat(target); err != nil {
		t.Fatalf("fixture binary missing: %v", err)
	}
	code, stdout, stderr := runCli(t, "uninstall", "--no-path")
	if code != 0 {
		t.Fatalf("uninstall exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatalf("binary still exists: %v", err)
	}
	if _, err := os.Stat(filepath.Join(home, ".fgo")); !os.IsNotExist(err) {
		t.Fatalf(".fgo directory still exists: %v", err)
	}
}

/// Agent:::TestUninstallRemovesZshProfileBlock clean managed PATH block
func TestUninstallRemovesZshProfileBlock(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix shell profile behavior")
	}
	withFakeInstallExecutable(t, "fake-fgo-binary")
	home := t.TempDir()
	profilePath := filepath.Join(home, ".zshrc")
	if err := os.WriteFile(profilePath, []byte("existing line\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("SHELL", "/bin/zsh")
	installDir := filepath.Join(t.TempDir(), "bin")
	code, _, stderr := runCli(t, "install", "--dir", installDir)
	if code != 0 {
		t.Fatalf("install exited %d\n%s", code, stderr)
	}
	code, stdout, stderr := runCli(t, "uninstall", "--dir", installDir)
	if code != 0 {
		t.Fatalf("uninstall exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "removed PATH entry") {
		t.Fatalf("uninstall did not report PATH cleanup:\n%s", stdout)
	}
	data, err := os.ReadFile(profilePath)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if strings.Contains(text, fgoPathBlockStart) || strings.Contains(text, fgoPathBlockEnd) {
		t.Fatalf("PATH block still remains:\n%s", text)
	}
	if !strings.Contains(text, "existing line") {
		t.Fatalf("existing profile content was lost:\n%s", text)
	}
	info, err := os.Stat(profilePath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("profile permissions changed to %v", info.Mode().Perm())
	}
	code, stdout, stderr = runCli(t, "uninstall", "--dir", installDir)
	if code != 0 {
		t.Fatalf("second uninstall exited %d\n%s", code, stderr)
	}
	if !strings.Contains(stdout, "no managed PATH entry") {
		t.Fatalf("second uninstall did not report clean PATH:\n%s", stdout)
	}
	data, err = os.ReadFile(profilePath)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != text {
		t.Fatalf("profile changed on repeated uninstall:\n%s", data)
	}
}
