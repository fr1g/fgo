package cli

import (
	"fmt"
	"path/filepath"
	"strings"
)

/// Agent:::translateOutputFlag resolve -o paths against the caller's directory
func translateOutputFlag(args []string, userCwd string) ([]string, error) {
	result := make([]string, 0, len(args))
	for index := 0; index < len(args); index++ {
		arg := args[index]
		switch {
		case arg == "-o":
			if index+1 >= len(args) {
				return nil, fmt.Errorf("-o requires a path")
			}
			resolved, err := resolveUserPath(userCwd, args[index+1])
			if err != nil {
				return nil, err
			}
			result = append(result, "-o", resolved)
			index++
		case strings.HasPrefix(arg, "-o="):
			resolved, err := resolveUserPath(userCwd, strings.TrimPrefix(arg, "-o="))
			if err != nil {
				return nil, err
			}
			result = append(result, "-o="+resolved)
		default:
			result = append(result, arg)
		}
	}
	return result, nil
}

/// Agent:::resolveUserPath resolve a path relative to the caller's directory
func resolveUserPath(userCwd, value string) (string, error) {
	if value == "" || value == "-" || filepath.IsAbs(value) {
		return value, nil
	}
	return filepath.Abs(filepath.Join(userCwd, value))
}
