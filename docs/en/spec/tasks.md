# FGO Native Task Scripts

The commands below use a globally installed `fgo`; when using `go tool`, replace it with `go tool fgo`. FGO provides a project task entry point that does not depend on npm:

```bash
fgo run --list    # list scripts
fgo run dev       # run the task named dev
fgo dev           # shorthand when there are no extra arguments and it is not a builtin command
```

Project configuration and task definitions both live in `fgo.json`. The project-root `fgo.json` stores `mode` / `userLanguage` and other settings; `fgo run <task-name>` still searches upward from the current directory for `fgo.json`, and scripts run with its directory as the working directory. Array tasks switch to that directory before invoking fgo, so that directory or an ancestor must contain `go.mod`; if `fgo.json` is located above `go.mod`, use a string task and `cd` to the project directory in the script. `mode` / `userLanguage` are read only from the project-root `fgo.json` and are not inherited from ancestor directories.

## 1. File Format

```json
{
  "mode": "wild",
  "userLanguage": "chs",
  "scripts": {
    "dev": ["run", "."],
    "build": ["build", "-o", "./app", "."],
    "test": ["test", "./..."],
    "vet": "go vet ./..."
  }
}
```

- `mode` / `level` configure the user mode, and `userLanguage` configures the interface language (`chs` by default or `en`); omitted values use the defaults. Project overrides are read only from the project-root `fgo.json`; fields omitted by the project may inherit global defaults from `~/.fgo/fgo.json`, and project-root fields take precedence.
- `scripts` is a mapping from task names to task definitions.
- Task definitions take two forms:
  1. **String array**: treated as FGO subcommand arguments and executed within the current fgo process.
     ```json
     "dev": ["run", "."]
     ```
     Equivalent to running the following in the `fgo.json` directory:
     ```bash
     fgo run .
     ```
  2. **String**: executed through the platform shell.
     ```json
     "vet": "go vet ./..."
     ```
     - Unix uses `sh -c`.
     - Windows uses `cmd.exe /C`.
     - String tasks inherit stdin/stdout/stderr and additionally receive:
       - `FGO_TASK`: the current task name.
       - `FGO_TASK_ROOT`: the directory containing `fgo.json`.
       - `PATH` is prepended with the directory containing the fgo executable so scripts can keep invoking `fgo`.

Task names are case-sensitive and cannot be empty. String tasks cannot be empty; array tasks must contain at least one argument.

## 2. Builtin Init Scripts

`fgo init` generates by default:

```json
{
  "mode": "wild",
  "userLanguage": "chs",
  "scripts": {
    "dev": ["run", "."],
    "build": ["build", "-o", "./app", "."],
    "test": ["test", "./..."]
  }
}
```

It also adds `.gengo/`, `/app`, and `.fgo/*` to `.gitignore` while preserving `.fgo/itsmygo/`; the root `fgo.json` is not affected.

Usage:

```bash
fgo run dev
fgo run build
fgo run test
```

## 3. Execution Semantics

- Array tasks:
  - Run in the directory containing `fgo.json`;
  - Call the current fgo command dispatch logic directly without depending on `fgo` being in `PATH`;
  - May use global flags directly, such as `["--verbose", "run", "."]`;
  - Exit code is the inner fgo command's exit code;
  - Direct recursive invocation of `task` is not allowed.
- String tasks:
  - Run in the directory containing `fgo.json`;
  - Exit code is returned as-is;
  - Cross-platform shell syntax differs; prefer the array form for pure Go tasks.
- `fgo run --list` lists tasks; `fgo run` without arguments still runs the current package `.`; `fgo run <task-name>` accepts only one task name and cannot take appended command-line arguments.
- In `fgo run <name>`, if `name` is not a path-like form and matches a task name in `fgo.json`, the task is executed; otherwise it is treated as a package path and passed to the Go build/run flow.
- Non-builtin command names are only tried as top-level task shorthands when there are no extra arguments, so `go tool fgo dev` is equivalent to `go tool fgo run dev`; `fgo dev extra` does not look up tasks.
- Builtin commands take precedence; `build`, `test`, `run`, etc. are builtin commands. Top-level shorthands in `fgo.json` with the same name as a builtin command are ignored, and the builtin command wins the conflict; to run a same-named task, explicitly use `fgo run <name>`.
- Unknown tasks: if `missing` is not a task, `fgo run missing` treats it as a package path and fails to compile; `fgo run --list` returns 1 when `fgo.json` is missing.
- Tasks run one at a time; there is no parallel orchestration and no support for appending arguments from the command line to a task; put arguments in the array or string task.

## 4. Relationship with npm

npm is not a required dependency. Projects that use npm can forward through `package.json`:

```json
{
  "private": true,
  "scripts": {
    "fgo:dev": "fgo run dev",
    "fgo:build": "fgo run build",
    "fgo:test": "fgo run test"
  }
}
```

The prerequisite is that `fgo` is in `PATH`.

You can also use directly:

```json
"fgo:dev": "fgo run ."
```

However, using `fgo run <task-name>` as the unified entry point is recommended to avoid npm and FGO each maintaining their own set of arguments.

## 5. Running fgo in a Project

Go's module system does not automatically create `node_modules/.bin` or add a tool directory to PATH the way npm does. Therefore "running `fgo` directly in a project" requires choosing one approach:

### Option 1: Global Install and PATH Configuration

The least effort for individual development:

```bash
cd /path/to/fgo
go run ./cmd/fgo install
```

`fgo install` saves the executable to `~/.fgo/fgo` (`%USERPROFILE%\.fgo\fgo.exe` on Windows) instead of writing to `GOBIN` / `GOPATH/bin`; if the target exists, it first reads the old version, prints a version comparison (`upgrade` / `downgrade` / `same version`), then overwrites it, and automatically writes to the shell config (zsh/bash/fish/sh; Windows updates the user-level PATH) when the directory is not in PATH. `--dir <dir>` specifies the directory, and `--no-path` installs only without changing config. Released modules can bootstrap with `go run github.com/fr1g/fgo/cmd/fgo@latest install`; any existing binary can run `fgo install`.

To uninstall, run `fgo uninstall` (also supporting `--dir` and `--no-path`): it deletes `~/.fgo/fgo`, removes the install directory if it becomes empty, and removes the marked PATH snippet from shell config or Windows user-level PATH without deleting manually written PATH lines.

You can also continue running manually:

```bash
cd /path/to/fgo
go install ./cmd/fgo
```

`go install` writes to `$(go env GOBIN)`; when `GOBIN` is unset, it writes to `$(go env GOPATH)/bin`. Make sure the corresponding directory is in PATH:

```bash
export PATH="$(go env GOPATH)/bin:$PATH"
```

Then in any FGO project:

```bash
fgo run dev
```

No fgo binary is produced in the project directory. The downside is that multiple projects share the same installed version.

### Option 2: go tool + tool Directive (Go 1.24+)

Declare a tool dependency in the project's `go.mod`, then run with `go tool`:

```bash
# released version
go get -tool github.com/fr1g/fgo/cmd/fgo@latest

# local development version
go mod edit -require=github.com/fr1g/fgo@v0.0.0
go mod edit -replace=github.com/fr1g/fgo=/path/to/fgo
go get -tool github.com/fr1g/fgo/cmd/fgo

go tool fgo run dev
# shorthand is only available without extra arguments
go tool fgo dev
```

`go tool` builds the binary in the Go build cache without writing to the project directory. The project stays clean, the version is pinned by `go.mod`, and it works well for team collaboration.

### Want to Type `fgo` Instead of `go tool fgo`

Go does not automatically generate PATH shims for projects. You can place a tiny wrapper script in the project:

```sh
#!/bin/sh
exec go tool fgo "$@"
```

Save it as `fgo` in the project root, then:

```bash
chmod +x fgo
./fgo run dev
```

On Windows, the corresponding `fgo.cmd`:

```bat
@echo off
go tool fgo %*
```

To remove the `./`, you need project-level shell configuration (for example, direnv adding the project directory to PATH) or a shell alias. Go itself provides no such automatic behavior.

## 6. Current Non-goals

- No watch; `fgo run dev` is a one-shot run.
- No HMR/hot reload.
- No task dependency graph, parallel execution, or incremental task graph.
- No file watching or automatic restart.

If watch is added later, it can be implemented inside `fgo` as `fgo dev` or by adding a watch mode to tasks without changing the basic structure of `fgo.json`.
