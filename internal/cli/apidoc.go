package cli

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/fr1g/fgo/internal/apidoc"
	"github.com/fr1g/fgo/internal/fgoflags"
)

const defaultAPIDocHost = "127.0.0.1:3080"

type apiDocArgs struct {
	host     bool
	hostAddr string
}

// / Agent:::parseAPIDocArgs parse the optional project marker and host flag
func parseAPIDocArgs(args []string) (apiDocArgs, error) {
	parsed := apiDocArgs{hostAddr: defaultAPIDocHost}
	projectSet := false
	for index := 0; index < len(args); index++ {
		arg := args[index]
		switch {
		case arg == ".":
			if projectSet {
				return parsed, fmt.Errorf("usage: fgo apidoc [.] [--host [addr]]")
			}
			projectSet = true
		case arg == "--host":
			parsed.host = true
			if index+1 < len(args) && args[index+1] != "." && !strings.HasPrefix(args[index+1], "-") {
				parsed.hostAddr = args[index+1]
				index++
			}
		case strings.HasPrefix(arg, "--host="):
			parsed.host = true
			parsed.hostAddr = strings.TrimPrefix(arg, "--host=")
		default:
			return parsed, fmt.Errorf("usage: fgo apidoc [.] [--host [addr]]")
		}
	}
	if parsed.host && strings.TrimSpace(parsed.hostAddr) == "" {
		return parsed, fmt.Errorf("--host requires a non-empty address")
	}
	return parsed, nil
}

// / Agent:::commandAPIDoc generate HTML API docs for the current FGO project
func (a *App) commandAPIDoc(ctx context.Context, options GlobalOptions, args []string) int {
	parsed, err := parseAPIDocArgs(args)
	if err != nil {
		return a.fail(err)
	}
	project, registry, err := a.discoverProject(options)
	if err != nil {
		return a.fail(err)
	}
	config, err := fgoflags.LoadConfig(project.Root)
	if err != nil {
		return a.fail(err)
	}
	result, err := apidoc.Generate(ctx, apidoc.Options{
		Root:             project.Root,
		OutputDir:        filepath.Join(project.Root, ".fgo", "docs"),
		Registry:         registry,
		Runner:           a.Runner,
		GeneratorVersion: Version,
		Language:         config.Language,
	})
	if err != nil {
		return a.fail(err)
	}
	fmt.Fprintf(a.Stdout, "generated API docs for %d packages in %s\n", result.Packages, result.OutputDir)
	if config.Language == fgoflags.LanguageEnglish {
		fmt.Fprintln(a.Stdout, "Note: the generated API docs include copyrightable Go standard library source and examples from the active Go toolchain. Do not redistribute the .fgo/docs output directly; if you share it, retain the copyright notices and credit The Go Authors under the BSD-3-Clause license.")
	} else {
		fmt.Fprintln(a.Stdout, "注意：生成的 API 文档包含当前 Go 工具链中 Go 标准库源码与示例的版权内容，请勿直接分发 .fgo/docs 成品；如需分享，请保留相关版权声明并注明 The Go Authors 与 BSD-3-Clause 许可。")
	}
	if parsed.host {
		if err := apidoc.Serve(ctx, parsed.hostAddr, result.OutputDir, a.Stdout); err != nil {
			return a.fail(err)
		}
	}
	return 0
}
