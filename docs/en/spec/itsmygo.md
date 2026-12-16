# itsmygo Mapping Table Specification

`itsmygo` is FGO's library name mapping system. The name comes from "index tool of semantic yarn of GO", and also pays tribute to the work of the same name.

It solves two problems:

1. Assigning FGO qualifiers/member names to packages and members.
2. Maintaining these rules in a directory structure that is modular, overridable, and verifiable.

## 1. Direction

Rule directions:

```text
Go original name = FGO new name
Go original name += FGO alias
```

For example:

```text
*.Println = *.PrintLine
strings = String
strconv = Text
Atoi = ToInteger
ToUpper += Uppercase
Atoi += ParseNumber
```

- `=` denotes renaming: `Println` is the Go original name and `PrintLine` is the FGO name; `Atoi` is the original name of `strconv.Atoi`, and `ToInteger` is the FGO name.
- `+=` denotes creating an alias: the Go original name is kept while a wrapper with the right-side alias is also generated; both the original name and the alias are usable under any user mode (`wild`, `learner`, `pure`).
- When generating wrappers, the right side of `=` becomes the primary exported name; `+=` exposes both the original name and the alias.
- When transpiling FGO source, the original name of `=` is rewritten to the primary name under `wild`, while `pure` allows only the formal primary name; both the original name and alias of `+=` are usable in all three modes.

## 2. Syntax

### 2.1 Basic Form

```text
left = right
left += right
```

- `=` is a rename rule; `+=` is an alias rule (keeps the left original name and generates a right-side alias wrapper).
- One rule per line.
- Both sides are dot-separated identifiers.
- `*` may only be a whole qualifier segment, and the number of `*` on both sides must match.
- The member segment (last segment) cannot be `*`.
- The first version allows at most one package qualifier segment; type method rules (two or more segments, such as `Time.Time.Format`) are not yet supported.
- `//` starts an inline comment that runs to the end of the line.
- Blank lines are ignored.
- CRLF is supported.
- Line-break sensitive: line continuations are unsupported; multiple rules on one line are an error.
- Duplicate left sides within the same file with different mappings report an error; identical mappings are not applied twice.

### 2.2 Package Renaming

Package renaming is written as a bare rule:

```text
fmt = Format
strings = String
strconv = Text
```

How it is recognized: when the left side of a bare rule equals the package's real Go package name (from `go/types`), it is a package rename rule.

Rules match by real Go package name, so they also handle packages whose import path differs from their package name; for example, when creating a table for `math/rand/v2`, the package rule should be written `rand = ...`.

### 2.3 Member Renaming

Other rules in a package file are member rules:

```text
Atoi = ToInteger
Println = PrintLine
```

They may also include qualifiers, which serve as a readability check:

```text
strconv.Atoi = Text.ToInteger
fmt.Println = Format.PrintLine
```

Member rules apply to both:

- Wrapper generation: exposes `strconv.Atoi` as `Text.ToInteger`;
- Source transpilation: both `Atoi` and `ToInteger` are usable, and both resolve to the wrapper's `ToInteger`.

### 2.4 Global Rules

Only `core.itsmygo` at the top level of the table directory is a global rules file, and it may contain only `*.Member = *.Member` or `*.Member += *.Member`. A nested `net/core.itsmygo` is an ordinary package table.

```text
*.Println = *.PrintLine
*.Printf = *.PrintFormat
*.Errorf = *.ErrorFormat
```

These rules apply to all packages covered by wrappers; packages without the corresponding symbol are skipped. A package table may also contain `*.Member = *.Member`, but it applies only to the package that table corresponds to.

### 2.5 Alias Rules (`+=`)

```text
ToUpper += Uppercase
Atoi += ParseNumber
```

- `+=` keeps the Go original name on the left and generates a wrapper for the right-side alias; both the original name and the alias are usable in FGO source under any mode.
- For example, `strings.ToUpper += Uppercase` makes the wrapper export both `ToUpper` and `Uppercase`, and both `String.ToUpper` and `String.Uppercase` are usable.
- Multiple `+=` rules may be stacked on the same original name to generate multiple aliases.
- `+=` may also coexist with an `=` rule for the same name: `=` determines the primary name, while `+=` additionally keeps the original name and appends an alias; for example, with builtin `Atoi = ToInteger` plus the project rule `Atoi += ParseNumber`, the wrapper exports `ToInteger`, `Atoi`, and `ParseNumber`.
- Global rules also support aliases: `*.Old += *.New`.
- Aliases, primary names, and retained original names must all be valid exported identifiers; an error is reported when an alias conflicts with another export in the same package, an original Go symbol, or an existing FGO name.
- `+=` does not support package rename rules; for package-level aliases, use `import { Package as Alias }` in FGO source.

## 3. Directory Mapping

Table file paths mirror Go import paths:

```text
internal/itsmygo/builtin/core.itsmygo
internal/itsmygo/builtin/fmt.itsmygo
internal/itsmygo/builtin/strings.itsmygo
internal/itsmygo/builtin/strconv.itsmygo
internal/itsmygo/builtin/net/http.itsmygo
internal/itsmygo/builtin/path/filepath.itsmygo
```

Project override tables are uniformly placed under `.fgo/itsmygo/` at the project root; loading recursively scans all `.itsmygo` files in that directory:

```text
<project root>/.fgo/itsmygo/core.itsmygo
<project root>/.fgo/itsmygo/fmt.itsmygo
<project root>/.fgo/itsmygo/strconv.itsmygo
<project root>/.fgo/itsmygo/net/http.itsmygo
```

The builtin presets in source remain at `internal/itsmygo/builtin/` and are loaded via compile-time embedding; they do not change with the project table directory and are not affected by the existence of project tables. Project tables only append to or override rules on top of the builtin presets.

Load order:

1. Builtin tables (priority 0).
2. Project tables (priority 1).

Tables with the same import path are merged, with priority from low to high:

1. Builtin `core.itsmygo` global rules.
2. Project `core.itsmygo` global rules.
3. Builtin package table rules.
4. Project package table rules.

Package table rules always take precedence over global rules; to override a member of a package, write it in that package's own table rather than only editing `core.itsmygo`. Conflicts on the same left side are resolved by priority; different left sides mapping to the same final name are not resolved by priority and instead report a uniqueness error directly.

`--itsmygo <dir>` points the project override table directory elsewhere; when unspecified, `.fgo/itsmygo/` is used by default.

### 3.1 Override Example

To change only `strconv.Atoi` to `AsInteger`:

```text
// <project root>/.fgo/itsmygo/strconv.itsmygo
strconv = Text
Atoi = AsInteger
```

To keep the builtin `Itoa = ToString`, there is no need to repeat it; the project table merges with the builtin table.

If a project rule creates a conflict, for example:

```text
Atoi = ParseInt
```

it reports an error, because `strconv.ParseInt` already exists and is formal; the final name `ParseInt` would belong to two symbols at once.

### 3.2 Custom Package Tables

Table paths likewise mirror import paths. Packages within the project can also have tables:

```text
<project root>/.fgo/itsmygo/example.com/app/lib.itsmygo
```

```text
mylib = MyLib
Greet = SayHello
```

The prerequisite is that `go list` can resolve the import path. At build time `.gengo/fgo_std/example.com/app/lib/wrap.go` is generated, and `MyLib.SayHello` becomes usable in FGO source.

## 4. Current Builtin Coverage

The builtin tables cover 25 high-frequency standard library packages. `strings -> String` and `strconv -> Text` are temporary mappings and can be adjusted later by changing only the tables.

| Go import path | FGO qualifier |
|---|---|
| fmt | Format |
| strings | String |
| strconv | Text |
| os | OS |
| io | IO |
| errors | Errors |
| sort | Sort |
| time | Time |
| math | Math |
| bytes | Bytes |
| bufio | BufferIO |
| path | Path |
| path/filepath | FilePath |
| net/http | HTTP |
| net/url | URL |
| encoding/json | JSON |
| log | Log |
| flag | Flag |
| context | Context |
| sync | Sync |
| unicode | Unicode |
| unicode/utf8 | UTF8 |
| math/rand | Random |
| crypto/rand | SecureRandom |
| os/exec | Process |

### 4.1 `core.itsmygo`

```text
*.Println = *.PrintLine
*.Printf = *.PrintFormat
*.Errorf = *.ErrorFormat
*.Fatalln = *.FatalLine
*.Fatalf = *.FatalFormat
*.Panicln = *.PanicLine
*.Panicf = *.PanicFormat
```

### 4.2 `fmt.itsmygo`

```text
fmt = Format
Printf = PrintFormatted
Println = PrintLine
Errorf = ErrorFormatted
Sprintf = FormatText
Sprint = FormatValue
Sprintln = FormatLine
Fprintf = WriteFormatted
Fprint = Write
Fprintln = WriteLine
Scanf = ScanFormatted
Scanln = ScanLine
Scan = Scan
Sscan = CollectTextParsed
Sscanf = CollectTextFormattedParsed
Sscanln = CollectTextLineParsed
Fscan = ReaderScan
Fscanf = ReaderScanFormatted
Fscanln = ReaderScanLine
Appendf = AppendFormatted
Appendln = AppendLine
```

Kept: formal names such as `fmt.Print`, `fmt.Append`, and `fmt.FormatString`. The original name of `fmt.Scan` itself meets the formal requirements, and is explicitly registered in the table as `Scan = Scan`, so **pure** mode can use `Format.Scan` directly.

Note: `Format.ReadLine` is an FGO builtin prompt-input helper (generated by the wrapper, not a member of Go `fmt`), available in all three user modes; see the [dialect specification](/en/spec/index) for details.

### 4.3 `strings.itsmygo`

```text
strings = String
```

`ToUpper`, `ToLower`, `Fields`, `Split`, and others already meet the formal requirements and are unchanged.

### 4.4 `strconv.itsmygo`

```text
strconv = Text
Atoi = ToInteger
Itoa = ToString
```

Kept: `strconv.ParseInt`, `strconv.FormatInt`, `strconv.ParseFloat`, `strconv.FormatFloat`, `strconv.Quote`, and others.

### 4.5 `os.itsmygo`

```text
os = OS
Stdin = Input
Stdout = Output
Stderr = ErrorOutput
Getenv = GetEnvironmentVariable
Setenv = SetEnvironmentVariable
LookupEnv = LookupEnvironmentVariable
Environ = EnvironmentVariables
Mkdir = CreateDirectory
MkdirAll = CreateDirectories
MkdirTemp = CreateTemporaryDirectory
CreateTemp = CreateTemporaryFile
Getwd = GetWorkingDirectory
Chdir = ChangeDirectory
Getpid = GetProcessId
```

Kept: `os.RemoveAll`, `os.Remove`, `os.ReadFile`, `os.WriteFile`, `os.Open`, `os.Create`, `os.Rename`, `os.Stat`, and others.

For the first version, remaining packages only get package-name straightening; member rules can be extended as pure data.

## 5. Naming Conflict Handling

Principle: first consider the original API semantics; keep names that already meet formal requirements unchanged; give only informal names short, clear new names; when conflicts occur, change the informal name and never rename a formal API.

| Conflict | Handling |
|---|---|
| `Atoi = ParseInt` conflicts with `strconv.ParseInt` | Keep `ParseInt`; `Atoi = ToInteger` (alternatives `ParseInteger`, `AsInteger`) |
| `Itoa = FormatInt` conflicts with `strconv.FormatInt` | Keep `FormatInt`; `Itoa = ToString` |
| `Sprintf = FormatString` conflicts with `fmt.FormatString` | Keep `FormatString`; `Sprintf = FormatText` |
| A renamed symbol collides with an unrenamed symbol in the same package | Uniqueness validation reports an error; change the informal name |
| Two rules map to the same new name | Uniqueness validation reports an error |
| Two packages accept the same FGO qualifier | Transpilation reports an error; aliases cannot resolve it, and the table must be changed so qualifiers are unique |

`fgo explain` can query any rule:

```text
$ fgo explain Text.ToInteger
Text.ToInteger
  Go: strconv.Atoi
  Package: strconv = Text (builtin/strconv.itsmygo:3)
  Rule: Atoi = ToInteger (builtin/strconv.itsmygo:4)

$ fgo explain Text.ParseInt
Text.ParseInt
  Go: strconv.ParseInt
  Package: strconv = Text (builtin/strconv.itsmygo:3)
  Rule: none (formal name kept)

$ fgo explain Text.Atoi
Text.Atoi was renamed to Text.ToInteger
  Rule: Atoi = ToInteger (builtin/strconv.itsmygo:4)
```

## 6. How Wrappers Consume Tables

- For each imported package with an itsmygo table, read the merged table; packages without a table keep native imports.
- Read the real Go package exported symbols (`go/types`).
- For each exported symbol, compute the final FGO name: use the right side if a rule exists, otherwise the original name.
- Generate `.gengo/fgo_std/<import path>/wrap.go`:
  - Non-generic functions: `var NewName = src.OrigName`.
  - Generic functions: generate a forwarding function with type parameters.
  - Types: aliases; generic types are currently skipped with a warning.
  - Constants, variables: redeclared; package-level variables are snapshots, and modifying the wrapper variable does not affect the original variable.
- The wrapper imports the original package internally using the `src` alias.

The transpiler then rewrites import paths in source to wrapper paths and gives each wrapper an internal alias (such as `fgo_fmt`) to avoid collisions with source identifiers.

## 7. Validation

Validation has two layers: table syntax is checked at load time, and any syntax error blocks the build; symbol existence and final names are checked only when the relevant package is planned. Because FGO package-name imports plan all tables, a table with a symbol error or duplicate name causes all bare-name imports to fail; with native imports only, unplanned tables do not block the build due to symbol issues.

Specific validation checks:

- The left side of a named rule must be a real exported member of the package.
- FGO member names must be exported identifiers.
- Package qualifiers must be valid Go identifiers and cannot be keywords, `_`, `main`, or `init`.
- Final FGO names are unique within each package.
- Method rules, illegal wildcards, empty rules, and duplicate `=` all report errors.

Builtin tables cover only the standard library; project tables can add tables for custom packages resolvable by `go list`, generating the same wrapper.

## 8. Extension Guidelines

- Prefer adding new member rules to the table file for the corresponding import path.
- Keep member names in PascalCase and avoid abbreviations.
- Do not rename Go names that are already clear just for "stylistic consistency".
- If a new name conflicts with an existing symbol, pick a new name first and do not touch formal APIs.
- After modifying tables, run `go test ./...` to confirm symbol existence, final-name uniqueness, and wrapper compilation.
