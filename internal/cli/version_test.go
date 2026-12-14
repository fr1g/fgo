package cli

import (
	"strings"
	"testing"
)

/// Agent:::TestVersionIncludesBuildTimestamp show timestamp in version output
func TestVersionIncludesBuildTimestamp(t *testing.T) {
	old := BuildTimestamp
	BuildTimestamp = "2026-12-14T20:35:00Z"
	t.Cleanup(func() { BuildTimestamp = old })
	code, stdout, stderr := runCli(t, "version")
	if code != 0 {
		t.Fatalf("version exited %d\n%s", code, stderr)
	}
	if !strings.Contains(stdout, "fgo "+Version+" (build 2026-12-14T20:35:00Z, ") {
		t.Fatalf("version output missing build timestamp:\n%s", stdout)
	}
	if got := parseFgoVersionOutput(stdout); got != Version {
		t.Fatalf("parseFgoVersionOutput = %q, want %q", got, Version)
	}
}

/// Agent:::TestEffectiveBuildTimestampFallback fall back to executable mtime
func TestEffectiveBuildTimestampFallback(t *testing.T) {
	old := BuildTimestamp
	BuildTimestamp = ""
	t.Cleanup(func() { BuildTimestamp = old })
	timestamp := effectiveBuildTimestamp()
	if timestamp == "" || timestamp == "unknown" {
		t.Fatalf("effectiveBuildTimestamp = %q, want a real timestamp", timestamp)
	}
}
