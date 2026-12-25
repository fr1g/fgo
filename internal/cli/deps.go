package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/fr1g/fgo/internal/itsmygo"
	"github.com/fr1g/fgo/internal/shadow"
)

/// Agent:::ensureDependencies prompt and install missing project imports
func (a *App) ensureDependencies(ctx context.Context, project *shadow.Project, registry *itsmygo.Registry) error {
	missing, err := project.MissingDependencies(registry)
	if err != nil {
		return fmt.Errorf("check dependencies: %w", err)
	}
	if len(missing) == 0 {
		return nil
	}
	fmt.Fprintln(a.Stdout, "missing dependencies:")
	for _, importPath := range missing {
		fmt.Fprintf(a.Stdout, "  %s\n", importPath)
	}
	getArgs := make([]string, 0, len(missing))
	for _, importPath := range missing {
		getArgs = append(getArgs, importPath+"@latest")
	}
	fmt.Fprint(a.Stdout, "Install missing dependencies with go get? [y/N] ")
	input := a.Stdin
	if input == nil {
		input = os.Stdin
	}
	line, readErr := bufio.NewReader(input).ReadString('\n')
	if readErr != nil && !errors.Is(readErr, io.EOF) {
		return fmt.Errorf("read dependency prompt: %w", readErr)
	}
	answer := strings.ToLower(strings.TrimSpace(line))
	if answer != "y" && answer != "yes" {
		return fmt.Errorf("missing dependencies were not installed; run: go get %s", strings.Join(getArgs, " "))
	}
	args := append([]string{"get"}, getArgs...)
	if err := a.Runner.Run(ctx, project.Root, args, a.Stdout, a.Stderr); err != nil {
		return fmt.Errorf("install missing dependencies: %w", err)
	}
	return nil
}
