package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/fr1g/fgo/internal/gotool"
	"github.com/fr1g/fgo/internal/itsmygo"
	"github.com/fr1g/fgo/internal/shadow"
)

// Version is the FGO tool version.
const Version = "0.1.0-dev"

// BuildTimestamp is injected through -ldflags -X and shown as auxiliary version information.
var BuildTimestamp = ""

// App carries process-wide dependencies.
type App struct {
	Stdout io.Writer
	Stderr io.Writer
	Stdin  io.Reader
	Cwd    string
	Runner *gotool.Runner
}

// GlobalOptions are flags accepted before the subcommand.
type GlobalOptions struct {
	Root     string
	TableDir string
	GengoDir string
	Verbose  bool
}

const usageText = `fgo is a formal Go dialect toolchain.

Usage:
  fgo [global flags] <command> [arguments]

Commands:
  init [dir] [--module path] [--template name]
                               create a project from a built-in template
  init --list-templates        list built-in project templates
  build [go build args]        generate .gengo and build
  run [package|task] [-- args] generate .gengo, build and run a package, or run a fgo.json task
  run --list                   list fgo.json tasks
  test [go test args]          generate .gengo and run tests
  transpile                    generate .gengo without building
  <task>                       shorthand for a non-built-in fgo.json task
  explain <Qualifier.Member>   look up an itsmygo rule
  apidoc [.] [--host [addr]]   generate API docs under .fgo/docs and optionally serve them
  clean                        remove the .gengo shadow directory
  install [--dir dir] [--no-path] install fgo into ~/.fgo and add it to PATH
  uninstall [--dir dir] [--no-path] remove fgo and clean its PATH entry
  version                      print version information

Global flags:
  --root <dir>       project root (defaults to nearest go.mod)
  --itsmygo <dir>    override the project itsmygo table directory (default .fgo/itsmygo)
  --gengo <dir>      override the .gengo shadow directory
  -v, --verbose      print extra information
`

/// Agent:::Run execute the command line and return an exit code
func Run(args []string, stdout, stderr io.Writer) int {
	app := &App{Stdout: stdout, Stderr: stderr, Stdin: os.Stdin}
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(stderr, "fgo: %v\n", err)
		return 1
	}
	app.Cwd = cwd
	runner, err := gotool.New()
	if err != nil {
		fmt.Fprintf(stderr, "fgo: %v\n", err)
		return 1
	}
	app.Runner = runner

	options, command, commandArgs, err := parseGlobal(args)
	if err != nil {
		fmt.Fprintf(stderr, "fgo: %v\n", err)
		return 2
	}
	if command == "" {
		fmt.Fprint(stdout, usageText)
		return 0
	}
	if command == "help" || command == "-h" || command == "--help" {
		fmt.Fprint(stdout, usageText)
		return 0
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	switch command {
	case "init":
		return app.commandInit(commandArgs)
	case "build":
		return app.commandBuild(ctx, options, commandArgs)
	case "run":
		return app.commandRun(ctx, options, commandArgs)
	case "test":
		return app.commandTest(ctx, options, commandArgs)
	case "transpile":
		return app.commandTranspile(options, commandArgs)
	case "explain":
		return app.commandExplain(options, commandArgs)
	case "apidoc":
		return app.commandAPIDoc(ctx, options, commandArgs)
	case "clean":
		return app.commandClean(options, commandArgs)
	case "install":
		return app.commandInstall(commandArgs)
	case "uninstall":
		return app.commandUninstall(commandArgs)
	case "version":
		return app.commandVersion(options)
	default:
		if len(commandArgs) == 0 {
			if handled, code := app.tryTaskFallback(ctx, options, command); handled {
				return code
			}
		}
		fmt.Fprintf(stderr, "fgo: unknown command %q\n\n%s", command, usageText)
		return 2
	}
}

/// Agent:::parseGlobal parse global flags before the subcommand
func parseGlobal(args []string) (GlobalOptions, string, []string, error) {
	options := GlobalOptions{}
	for index := 0; index < len(args); index++ {
		arg := args[index]
		switch {
		case arg == "--root" || arg == "--itsmygo" || arg == "--gengo":
			if index+1 >= len(args) {
				return options, "", nil, fmt.Errorf("%s requires a value", arg)
			}
			value := args[index+1]
			index++
			switch arg {
			case "--root":
				options.Root = value
			case "--itsmygo":
				options.TableDir = value
			case "--gengo":
				options.GengoDir = value
			}
		case strings.HasPrefix(arg, "--root="):
			options.Root = strings.TrimPrefix(arg, "--root=")
		case strings.HasPrefix(arg, "--itsmygo="):
			options.TableDir = strings.TrimPrefix(arg, "--itsmygo=")
		case strings.HasPrefix(arg, "--gengo="):
			options.GengoDir = strings.TrimPrefix(arg, "--gengo=")
		case arg == "-v" || arg == "--verbose":
			options.Verbose = true
		case arg == "-h" || arg == "--help":
			return options, "help", nil, nil
		case strings.HasPrefix(arg, "-"):
			return options, "", nil, fmt.Errorf("unknown global flag %q", arg)
		default:
			return options, arg, args[index+1:], nil
		}
	}
	return options, "", nil, nil
}

/// Agent:::discoverProject discover the project and load its tables
func (a *App) discoverProject(options GlobalOptions) (*shadow.Project, *itsmygo.Registry, error) {
	project, err := shadow.Discover(shadow.Options{
		Root:     options.Root,
		TableDir: options.TableDir,
		GengoDir: options.GengoDir,
		Verbose:  options.Verbose,
	})
	if err != nil {
		return nil, nil, err
	}
	registry, err := itsmygo.Load(project.TableDir)
	if err != nil {
		return nil, nil, err
	}
	return project, registry, nil
}

/// Agent:::tableDirectory determine the itsmygo directory for standalone commands
func (a *App) tableDirectory(options GlobalOptions) string {
	if options.TableDir != "" {
		absolute, err := filepath.Abs(options.TableDir)
		if err == nil {
			return absolute
		}
		return options.TableDir
	}
	if project, err := shadow.Discover(shadow.Options{Root: options.Root}); err == nil {
		return project.TableDir
	}
	return ""
}
