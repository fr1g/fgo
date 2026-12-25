# Imports and Building

## Go-Native import (wild or learner)

```go
import "fmt"
import "net/http"
```

Real Go import paths remain usable. Packages without an itsmygo table keep native imports and do not generate wrappers.

This section's form is only available in `wild` and `learner`. `pure` accepts only FGO-style `import { ... }` and cannot use native paths in the import list; see "User Modes and Configuration" below for details, and the [Tutorial](/en/guide/tutorial/) for a complete project example.

## FGO Package Import

```fgo
import {
    Format as F,
    BufferIO as Buffer,
    @"strconv",
}
```

- Bare names resolve to real paths through the current effective itsmygo tables.
- `Package as Alias` specifies an FGO alias; the alias must be a valid identifier; native paths can also be written as `@"path" as Alias`. Both the alias and the original FGO package name can be used as qualifiers.
- `@"path"` is an explicit native path; writing `"path"` directly also works. These two native path forms are only available in `wild` and `learner`; `pure` allows only bare FGO package names and `Package as Alias`.
- Formal import items must be separated by commas; the last item may or may not have a trailing comma, and a single import needs no comma. Newlines, spaces, and explicit semicolons cannot be used as separators.
- In `wild` and `learner`, native imports and FGO imports can be mixed; duplicate paths are deduplicated, and importing the same path twice with different aliases is an error.
- FGO package names must be globally unique across all tables; when duplicated, even import aliases cannot fix it, and the mapping tables must be changed.
- Conflicting original Go package names (for example `math/rand` and `crypto/rand`) can be distinguished with aliases or FGO package names; files containing raw blocks must add an explicit alias to at least one import.
- Unknown FGO names are errors. Bare-name resolution checks all loaded tables, so a broken or duplicate-named table affects all FGO package imports.

## Imports in Generated Code

Names like `Format`, `"strconv"` in source are first resolved to `fmt`, `strconv`, and then the transpiler rewrites them into generated wrappers:

```go
import (
    fgo_fmt     "example.com/app/fgo_std/fmt"
    fgo_strconv "example.com/app/fgo_std/strconv"
)
```

Original paths appear only in source and resolution phases. Files containing `@` raw blocks also keep the original imports for Go code inside raw blocks. Do not manually import `<module>/fgo_std/...`.

## .gengo Shadow Module

`fgo build` / `run` / `test` / `transpile` all regenerate the project root `.gengo/`:

1. Copy the project tree; `.fgo` files are not copied directly.
2. Skip hardcoded directories: `.gengo` and other hidden directories, directories starting with an underscore, and nested modules.
3. Copy `go.mod` and `go.sum`, rewriting relative paths in local `replace` directives to absolute paths.
4. Generate a Go file for each `.fgo`: `foo.fgo` → `foo_fgo.go`, `foo_test.fgo` → `foo_fgo_test.go`.
5. Generate wrappers for packages with itsmygo tables: `.gengo/fgo_std/<import path>/wrap.go`.
6. Write the `.fgo_shadow` marker and atomically replace the old `.gengo` with a temporary directory.
7. `build` / `run` / `test` invoke the Go toolchain in the shadow module; `transpile` only generates and does not build.

Notes:

- The shadow module path matches the original project; builds use `GOWORK=off`.
- The source project root must not contain any entry named `fgo_std` (case-insensitive).
- Builds skip `.gengo/`; `fgo init` adds it to `.gitignore`, and ignores generated files under `.fgo` with `.fgo/*` (such as `.fgo/docs/`), while retaining custom mapping tables via `!.fgo/itsmygo/`; the root `fgo.json` is not affected, and manual projects must add these rules themselves.
- `fgo clean` deletes only `.gengo` with the `.fgo_shadow` marker and does not delete manually created directories.
- Package-level variables in wrappers are snapshots; generic type aliases are skipped with a warning.

## User Modes and Configuration

Project behavior is controlled by `fgo.json` (JSON) at the project root: `{"mode":"pure"}`, `{"mode":"learner"}`, or `{"mode":"wild"}` (the default; the `level` alias is also accepted). `userLanguage` controls the interface language: `chs` (default, Simplified Chinese) or `en` (English); it currently applies to generated apidoc UI and notices, while Go documentation content itself is not translated.

`fgo` also reads `~/.fgo/fgo.json` as optional global defaults. It only uses fields such as `mode` / `level` and `userLanguage` (any `scripts` there are ignored). Precedence is: project-root `fgo.json` > `~/.fgo/fgo.json` > built-in defaults (`wild` / `chs`); fields omitted from the project file inherit from the global file. `fgo init` resolves the global defaults first and writes the resulting values into the new project's `fgo.json`.


- `wild`: keep the status quo; FGO and Go features can be mixed.
- `pure`: only FGO-style imports and formal FGO names are allowed; native Go imports, `func`/`chan`, and original Go package/member names are rejected; class methods accept only `this`; wrappers generate only symbols with explicit FGO naming rules; Go `@`...`` raw blocks only produce warnings during translation.
- `learner`: behavior is unchanged, but translation emits Go caveat warnings for FGO fallbacks/syntax sugar (including `self` in classes); warnings do not block builds.

Mode warnings are printed by the fgo CLI to stderr as `fgo: warning:`; a corrupted configuration or unknown mode makes transpilation fail. On translation errors, the full source line of the offending position is appended after the error location.

## Commands

Global flags must come before the subcommand:

```bash
fgo [--root dir] [--itsmygo dir] [--gengo dir] [-v] <command> [args]
```

| Command | Behavior |
|---|---|
| `fgo init [dir] [--module path] [--template name]` | Create a project from a built-in template; default is `minimal` |
| `fgo init --list-templates` | List built-in project templates |
| `fgo build [go build args]` | Generate `.gengo` and run `go build` |
| `fgo run [pkg\|task] [-- program args]` | Generate, build, and run a package; when the argument matches an `fgo.json` task name, run the task |
| `fgo run --list` | List `fgo.json` tasks |
| `fgo test [go test args]` | Generate `.gengo` and run `go test` |
| `fgo transpile` | Only generate `.gengo`; accepts no arguments |
| `<task>` | Shorthand for a non-built-in task name when no extra arguments are given |
| `fgo explain <Qualifier.Member>` | Query itsmygo rules |
| `fgo apidoc [.] [--host [addr]]` | Generate `.fgo/docs/` HTML API docs for the current project's effective itsmygo packages, and optionally start a preview server |
| `fgo clean` | Delete `.gengo` with the marker |
| `fgo install [--dir dir] [--no-path]` | Install the current fgo to `~/.fgo`, print a version comparison before overwriting, and configure the user PATH |
| `fgo uninstall [--dir dir] [--no-path]` | Remove the fgo binary, clean the empty install directory, and remove PATH configuration with markers |
| `fgo version` | Print version, build timestamp, and table count |

Build and run details:

- `fgo build -o path` resolves `-o` relative to the invocation directory; by default the output is in the mirrored directory of the invocation directory inside `.gengo`, so for everyday binaries use `fgo run build` or an explicit `-o`.
- `fgo run` executes the program in the invocation directory; program arguments go after `--`; the program's exit code is passed through (signal exits map to 130).
- `fgo test` passes its arguments directly to `go test`.
- `--root` requires the directory to directly contain `go.mod` and does not search upward; `build` / `run` / `test` still require the current directory to be inside the project root.
- All commands require `go` on `PATH`, including `init`, `version`, and task listing.
- Before `build` / `run` / `test`, FGO scans `.fgo` and `.go` sources for external imports whose module path's first segment contains a dot. If `go.mod` has neither a matching `require` nor a local `replace`, it lists all missing dependencies and asks `[y/N]` whether to run `go get <path>@latest`. Answering `y` installs them and continues; answering `n` or empty non-interactive stdin aborts. The install updates `go.mod` / `go.sum`, so later runs do not prompt again. Standard library imports, packages inside the current module, and dependencies replaced to local paths are not prompted. `transpile` does not check or install dependencies.

## Generating API Docs

Run at the root of a standalone FGO project:

```bash
fgo apidoc .
```

The command uses the project's effective itsmygo tables (built-in tables plus project `.fgo/itsmygo/` override tables) to generate `index.html`, `style.css`, and one page per package under `.fgo/docs/` at `packages/<Go import path>.html`. Paths follow the Go import path, so changing FGO package names does not change page locations.

Generated pages use Tailwind CSS utility classes; `style.css` is a precompiled Tailwind build embedded in fgo and copied directly during generation, with no CDN dependency. The top navigation bar is fixed at the top of the page and provides links back to the index, the owning project, and the FGO syntax documentation at `fgo.vot.moe`.

Go declarations, signatures, examples, and code blocks in Go doc comments are syntax-highlighted with `go/scanner` during generation; styles are included in the embedded Tailwind CSS, with no dependency on frontend scripts, CDNs, or third-party Go dependencies.

Each package page contains:

- FGO package name, Go package name, and import path, along with package name mapping rules;
- For each exported function, method, type, constant, and variable: original Go name, primary FGO name, aliases, owning package, mapping rule, and source;
- Go declaration code and expanded parameter/return lists (including named results, variadic parameters, and generic type parameters);
- A same-name declaration (overload) section. Go does not support function overloading, so this section groups same-named declarations by display name and distinguishes them by receiver;
- Doc comments and examples from the current Go toolchain's `go/doc`, labeled as "Go official documentation" (standard library) or "Go source documentation (non-standard-library official docs)"; FGO-generated mappings and parameter/return normalization are labeled separately from these.

Rules in the project's `.fgo/itsmygo/` override built-in tables and are reflected in the docs; the standard itsmygo loading mechanism and built-in presets themselves are unaffected. Documentation is generated from the source of the currently invoked `go` toolchain and shows the actual Go version; type method names are not mapped by itsmygo, so pages keep the original Go names and label them explicitly. A failed generation does not replace existing `.fgo/docs/`.

During generation, the terminal warns that `.fgo/docs/` contains copyrighted content from standard library source and examples in the current Go toolchain, and that the generated docs should not be distributed directly; if sharing, retain the relevant copyright notices and credit The Go Authors and the BSD-3-Clause license.

Adding `--host` first generates and overwrites `.fgo/docs/`, then starts a preview using the Go standard library `net/http` static file server, with no Node.js or Express required:

```bash
fgo apidoc . --host
fgo apidoc . --host=127.0.0.1:9000
```

The default address is `127.0.0.1:3080`; after starting it prints a clickable link, and `Ctrl+C` stops it; if the port is in use, it automatically tries subsequent ports in order. The generated interface language is controlled by `userLanguage` in the project `fgo.json` (`chs` by default or `en`). `--host=:0` lets the system assign a free port. You can also put the address after `--host` (`--host 127.0.0.1:9000`). The page `<title>` and top navigation bar show the project root directory name (the folder containing `.fgo/`), making it easy to distinguish tabs when previewing multiple projects. Each run regenerates the docs before starting the server.

The generated `.fgo/docs/LICENSE` is emitted alongside the documentation and bundles the license texts for the Go standard library documentation, TDesign Icons (the open-in-new-tab icon), and Tailwind CSS. The "FGO Syntax Docs" link in the top navigation bar is underlined and includes the external-open icon; Chinese projects open `https://fgo.vot.moe/`, while English projects (`language: en`) open `https://fgo.vot.moe/en/`.

## Built-in Project Templates

`fgo init --template <name>` generates a project from an embedded template, and `fgo init --list-templates` lists templates:

| Template | Contents |
|---|---|
| `minimal` | Default template: `go.mod`, `main.fgo`, `fgo.json`, `.gitignore` |
| `library` | `go.mod`, `lib.fgo`, `lib_test.fgo`, `fgo.json`, `.gitignore` |

Existing template files are kept, not overwritten; `--module` replaces the module path, and the `library` package name is derived by sanitizing the last segment of the module path.

Both templates generate or complete `.gitignore`: by default ignoring `.gengo/` and `.fgo/*` (`minimal` also ignores `/app`), while retaining `.fgo/itsmygo/`; the root `fgo.json` is not affected. Thus generated artifacts such as `.fgo/docs/` do not enter version control. The `fgo.json` written by `fgo init` uses global defaults from `~/.fgo/fgo.json` when present, otherwise `wild` / `chs`.

## go tool and Global Installation

See [Getting Started](/en/guide/getting-started) for installation methods. `fgo install` automatically adds the install directory to the user PATH, and `fgo uninstall` removes the binary and cleans up the PATH snippet it wrote; `go install` itself does not modify PATH, so configure it manually or run `fgo install` again. With `go tool`, always write commands as `go tool fgo ...`; with a global installation, write `fgo ...`.

## Task Scripts

Tasks are defined in `fgo.json`, searched upward from the current directory. Array tasks run as FGO subcommands; string tasks run through the platform shell, with the working directory set to the directory containing `fgo.json`.

```bash
fgo run --list   # list tasks
fgo run dev      # run the dev task
fgo dev          # available only with no extra arguments and no built-in name conflict
fgo run build    # explicitly run the build task with the same name; plain fgo build is still the built-in command
```

Tasks do not accept extra command-line argument pass-through; put arguments in the array or string task definition. Top-level shorthands in JSON that conflict with built-in commands are ignored, and only built-in commands are recognized; see the [Task Script Specification](/en/spec/tasks) for the full format, environment variables, and exit codes.
