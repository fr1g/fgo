//go:build windows

package cli

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

/// Agent:::ensureUserPath persist a directory in the Windows user PATH
func ensureUserPath(dir string, stdout io.Writer) error {
	script := `$dir = $env:FGO_INSTALL_DIR
$current = [Environment]::GetEnvironmentVariable('Path', 'User')
if ($null -eq $current) { $current = '' }
$parts = @($current -split ';' | Where-Object { $_ -ne '' })
$normalizedDir = [IO.Path]::GetFullPath($dir).TrimEnd('\')
$exists = $false
foreach ($part in $parts) {
  try { $normalizedPart = [IO.Path]::GetFullPath($part).TrimEnd('\') } catch { $normalizedPart = $part.TrimEnd('\') }
  if ($normalizedPart -ieq $normalizedDir) { $exists = $true }
}
if (-not $exists) {
  $updated = if ($current.TrimEnd(';') -eq '') { $dir } else { $current.TrimEnd(';') + ';' + $dir }
  [Environment]::SetEnvironmentVariable('Path', $updated, 'User')
  Write-Output 'updated'
} else {
  Write-Output 'already'
}`
	command := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", script) // update user registry PATH
	command.Env = append(os.Environ(), "FGO_INSTALL_DIR="+dir)
	output, err := command.CombinedOutput()
	if err != nil {
		return fmt.Errorf("update user PATH: %w: %s", err, strings.TrimSpace(string(output)))
	}
	if strings.Contains(string(output), "already") {
		fmt.Fprintf(stdout, "%s is already configured in user PATH\n", dir)
	} else {
		fmt.Fprintf(stdout, "added %s to user PATH\n", dir)
	}
	fmt.Fprintln(stdout, "open a new terminal to use fgo")
	return nil
}

/// Agent:::removeUserPath remove a directory from the Windows user PATH
func removeUserPath(dir string, stdout io.Writer) error {
	script := `$dir = $env:FGO_INSTALL_DIR
$current = [Environment]::GetEnvironmentVariable('Path', 'User')
if ($null -eq $current) { Write-Output 'unchanged'; exit 0 }
$parts = @($current -split ';' | Where-Object { $_ -ne '' })
$normalizedDir = [IO.Path]::GetFullPath($dir).TrimEnd('\')
$kept = @()
$removed = $false
foreach ($part in $parts) {
  try { $normalizedPart = [IO.Path]::GetFullPath($part).TrimEnd('\') } catch { $normalizedPart = $part.TrimEnd('\') }
  if ($normalizedPart -ieq $normalizedDir) { $removed = $true } else { $kept += $part }
}
if ($removed) {
  $updated = $kept -join ';'
  [Environment]::SetEnvironmentVariable('Path', $updated, 'User')
  Write-Output 'removed'
} else {
  Write-Output 'unchanged'
}`
	command := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", script) // clean user registry PATH
	command.Env = append(os.Environ(), "FGO_INSTALL_DIR="+dir)
	output, err := command.CombinedOutput()
	if err != nil {
		return fmt.Errorf("update user PATH: %w: %s", err, strings.TrimSpace(string(output)))
	}
	if strings.Contains(string(output), "removed") {
		fmt.Fprintf(stdout, "removed %s from user PATH\n", dir)
	} else {
		fmt.Fprintf(stdout, "no managed PATH entry for %s found\n", dir)
	}
	return nil
}

/// Agent:::manualPathHint return copy-paste PATH setup instructions
func manualPathHint(dir string) string {
	return fmt.Sprintf("setx PATH \"%%PATH%%;%s\"", dir)
}
