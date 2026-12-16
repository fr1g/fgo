package gotool

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

// Runner invokes the go toolchain and generated programs.
type Runner struct {
	GoPath string
}

/// Agent:::New locate the go command
func New() (*Runner, error) {
	path, err := exec.LookPath("go")
	if err != nil {
		return nil, fmt.Errorf("find go command: %w", err)
	}
	return &Runner{GoPath: path}, nil
}

/// Agent:::Run execute a go command in a directory
func (r *Runner) Run(ctx context.Context, dir string, args []string, stdout, stderr io.Writer) error {
	command := exec.CommandContext(ctx, r.GoPath, args...)
	command.Dir = dir
	command.Stdout = stdout
	command.Stderr = stderr
	command.Stdin = os.Stdin
	command.Env = workOffEnvironment()
	if err := command.Run(); err != nil {
		return fmt.Errorf("go %s: %w", strings.Join(args, " "), err)
	}
	return nil
}

/// Agent:::Output run a go command and capture its stdout and stderr
func (r *Runner) Output(ctx context.Context, dir string, args ...string) ([]byte, error) {
	command := exec.CommandContext(ctx, r.GoPath, args...)
	command.Dir = dir
	command.Env = workOffEnvironment()
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	if err := command.Run(); err != nil {
		message := strings.TrimSpace(stderr.String())
		if message != "" {
			return nil, fmt.Errorf("go %s: %w\n%s", strings.Join(args, " "), err, message)
		}
		return nil, fmt.Errorf("go %s: %w", strings.Join(args, " "), err)
	}
	return stdout.Bytes(), nil
}

/// Agent:::BuildBinary build one package to a binary path
func (r *Runner) BuildBinary(ctx context.Context, dir, pkg, output string, stderr io.Writer) error {
	return r.Run(ctx, dir, []string{"build", "-o", output, pkg}, io.Discard, stderr)
}

/// Agent:::RunBinary execute a generated program with the user's working directory
func (r *Runner) RunBinary(ctx context.Context, binary, dir string, args []string, stdout, stderr io.Writer) (int, error) {
	command := exec.CommandContext(ctx, binary, args...)
	command.Dir = dir
	command.Stdin = os.Stdin
	command.Stdout = stdout
	command.Stderr = stderr
	command.Env = os.Environ()
	if err := command.Run(); err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			return exit.ExitCode(), nil
		}
		return 1, err
	}
	return 0, nil
}

/// Agent:::workOffEnvironment disable go.work for shadow-module builds
func workOffEnvironment() []string {
	environment := make([]string, 0, len(os.Environ())+1)
	for _, entry := range os.Environ() {
		if strings.HasPrefix(entry, "GOWORK=") {
			continue
		}
		environment = append(environment, entry)
	}
	return append(environment, "GOWORK=off")
}
