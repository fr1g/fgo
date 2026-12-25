# FGO Dialect Specification

This document describes the syntax and build behavior of the current FGO (formal Go) dialect. FGO aims to be a more readable surface dialect of Go, without changing Go's runtime, type system, or toolchain semantics.

For the complete rules on type and variable declarations, see [Types and Variable Declarations](/en/spec/types). For fake class syntax, see [Fake Class Syntax](/en/guide/classes).

## User Modes (`fgo.json`)

The `fgo.json` file at the project root configures the user behavior level using JSON:

```json
{
  "mode": "pure",
  "userLanguage": "chs"
}
```

- The field name is `mode`, and the alias `level` is also supported; if both are present, they must agree.
- If the file is missing, empty, or no value is specified, the default is `wild`.
- `userLanguage` controls the interface language: `chs` is Simplified Chinese (the default), and `en` is English. It currently applies to generated apidoc UI and apidoc notices; Go documentation content itself is not translated.
- Invalid JSON, an unknown mode, an invalid language, or conflicting configuration causes an error during transpilation.
- `fgo init` generates `fgo.json`; without global defaults, its top level contains `"mode": "wild"` and `"userLanguage": "chs"`, along with the default tasks.

`fgo` also reads `~/.fgo/fgo.json` as optional global defaults. It only uses fields such as `mode` / `level` and `userLanguage` (any `scripts` there are ignored). Precedence is: project-root `fgo.json` > `~/.fgo/fgo.json` > built-in defaults (`wild` / `chs`); fields omitted from the project file inherit from the global file. `fgo init` resolves the global defaults first and writes the resulting values into the new project's `fgo.json`.


| Mode | Behavior |
|---|---|
| `wild` | Wild mode (default, current behavior): FGO and Go syntax can be mixed; original Go package names/member names, native imports, raw blocks, etc. are handled as before, with no mode warnings. |
| `pure` | **Pure** mode: strictly requires FGO syntax and disallows Go features such as native Go imports and original Go naming; itsmygo only generates wrapper exports with explicit FGO naming rules. |
| `learner` | Go learner transition mode: preserves FGO fallback behavior, but reports issues to watch for or that you will encounter in Go as transpile-time warnings, without affecting builds or execution. |

### `pure` Mode Restrictions

- Only FGO-style imports are allowed, such as `import { Format, Text }`; native `import "fmt"`, native Go import aliases, grouped native imports, and native paths in import lists (`@"path"` or string paths) are rejected. FGO-style aliases such as `import { Format as F }` are supported, and formal import items must be separated by commas.
- FGO long keywords `function` / `channel` are required; the Go forms `func` / `chan` produce errors.
- Original Go package qualifiers (such as `fmt`; you must use the FGO package name `Format` or an explicit FGO alias) and original Go member names (such as `Format.Println` and `fmt.Println`; you must use formal FGO names such as `Format.PrintLine`) are rejected.
- Inside class methods, only `this` may refer to the current object; `self` is not allowed. Both `self` in ordinary method code and in template string interpolation are rejected. `wild`/`learner` accept both `this` and `self`, with `learner` warning when `self` is used.
- Wrapper packages only export symbols with explicit itsmygo FGO naming rules; wrapper exports of original Go names that have no FGO naming rule (such as `Format.Print` and `Format.Stringer`) are not generated and cannot be used in **pure** mode FGO code.
- When encountering `@`...`` Go raw blocks, **only a warning is produced at transpile time**; they are not rejected. The raw block is still preserved and compiled, and the warning is output via `fgo: warning:`.
- Other FGO syntax (`let`, `catch`, `throws`, template strings, `??`, ternary expressions, etc.) remains available.

### `learner` Mode Warnings

`learner` mode does not change the generated output, but at transpile time it warns about the FGO fallbacks/syntactic sugar being used and explains what needs to be handled in actual Go, for example:

- `let` hides Go's `:=` rule that "at least one variable on the left must be new";
- `catch` / `returns` / `throws` hide Go's explicit result lists and `if err != nil` checks;
- `while` has no corresponding statement in Go;
- `predict` hides `defer func() { ... }()` and `recover`;
- `using` / `is` hide initialization statements, type assertion comma-ok, and similar constructs;
- `out` is equivalent to Go's explicit `&address` argument passing;
- `null` corresponds to Go's `nil` and only applies to nullable types;
- differences between FGO syntactic sugar such as `from` / `class` and Go generics/struct/interface syntax;
- using `self` to refer to the current object inside class methods (`pure` only accepts `this`);
- template string interpolation requires explicit conversion (FGO uses fmt conversion);
- `??` and ternary expressions are lowered to `if` statements;
- fallback behaviors such as `throws` automatically returning the named error (or `nil` when unnamed), automatically adding a bare `return`, and single-variable assignment silently capturing error.

All mode warnings have the format `file:line:column: learner mode: ...` (or `pure mode: ...`) and are output to stderr by the fgo CLI as `fgo: warning:`.


## 0. Naming

Please follow the [C# naming conventions](https://learn.microsoft.com/zh-cn/dotnet/csharp/fundamentals/coding-style/identifier-names#naming-conventions) as much as possible, unless your whole FGO codebase uses native Go blocks.

## 1. Files and Packages

- FGO source files use the `.fgo` extension.
- `.fgo` files and `.go` files in a directory together form the same Go package; package declarations still use `package`.
- Package import paths are still Go import paths, such as `"fmt"` and `"net/http"`.
- During a build, FGO transpiles these packages into the project root's `.gengo/` shadow module.

## 2. Long-Written Keywords

| FGO | Go |
|---|---|
| `function` | `func` |
| `channel` | `chan` |

Both forms are available:

```fgo
function main() {
    var input: channel int = make(channel int)
    _ = input
}
```

Rules:

- Only complete identifiers are matched; `functionName` is not modified.
- Strings, comments, runes, raw strings, and `@` raw blocks are not modified.
- `function` and `channel` are treated as reserved words in FGO.

## 3. `let` Short Variable Declarations

### 3.1 Syntax

```fgo
let name = expression
let a, b = f()
let value, ok = mapping[key]
let _ = sideEffect()
```

`let` is equivalent to Go's `:=` and supports:

- Single and multiple variables.
- The blank identifier `_`.
- `if` initialization:
  ```fgo
  if let value, ok = cache[key]; ok {
      Format.PrintLine(value)
  }
  ```
- `for` initialization:
  ```go
  for let index = 0; index < 10; index++ {
      // ...
  }
  ```
- `switch` initialization:
  ```go
  switch let kind = classify(value); kind {
  case 1:
  }
  ```
- `select` receive statements:
  ```go
  select {
  case let value = <-channel:
      _ = value
  }
  ```
- Nesting inside function literals:
  ```go
  let callback = function(value int) int {
      let doubled = value * 2
      return doubled
  }
  ```
- Redeclaration semantics match Go's `:=`: at least one new variable must be introduced in the same scope.

### 3.2 Restrictions

- Type annotations are not supported: `let x int = 1` is an error; use `var` when an explicit type is needed.
- `let` cannot be used at package scope; use `var`.
- `let` is a reserved word and cannot be used as a variable name, field name, method name, package name, or label.
- The variable list after `let` may only contain identifiers, `_`, and commas.

### 3.3 `:=` Is Forbidden

Outside `@` raw blocks, any occurrence of `:=` in a `.fgo` file is an error:

```text
main.fgo:6:7: FGO does not support :=; use let instead
```

A raw block is raw Go and may contain `:=`:

```fgo
@`
value := 1
`@
```

### 3.4 Control Structure Parentheses and `while`

The conditions of `if`, `for`, and `switch` may be wrapped directly in `()`; `while` is an alias for `for`:

```fgo
while (index < 3) {
    index = index + 1
}

for (let index = 0; index < 3; index++) {
    _ = index
}
```

Rules:

- `while` is equivalent to a `for` with only a condition.
- `while true` and `while (true)` generate an unconditional `for {}`, preserving Go's terminating-statement semantics.
- The outer parentheses of `for (...)` are removed, so C-style `for (init; cond; post)` also works.
- The parentheses in `if (...)` and `switch (...)` are accepted directly by Go syntax and need no extra transformation.
- `while` is a contextual keyword: at the start of a statement it is treated as a loop keyword. Variable names, concrete method names, and selector names may use `while`; do not name struct fields or interface methods `while`, since they are currently rewritten as loop keywords.

Type switches support `oftype` and `typeof` header shorthand:

```fgo
switch oftype msg {
case TickMessage:
    Format.PrintLine("tick", msg)
}

switch typeof msg {
case string:
    Format.PrintLine("text", msg)
}
```

Generates:

```go
switch msg := msg.(type) {
case TickMessage:
    Format.PrintLine("tick", msg)
}

switch msg.(type) {
case string:
    Format.PrintLine("text", msg)
}
```

- `switch oftype name { ... }` generates `switch name := name.(type) { ... }`, binding a variable with the same name as the inspected value.
- `switch typeof name { ... }` generates `switch name.(type) { ... }` without binding a new variable.
- Both are recognized as contextual keywords only in switch headers; `switch (oftype name) { ... }` and `switch (typeof name) { ... }` are also accepted.
- `name.(type)` is valid only in a Go type switch header and cannot be used as a standalone expression to return a type; use `reflect.TypeOf` when a runtime type value is needed.

### 3.5 Destructuring Declarations

`let`, `var`, and `const` support top-level destructuring patterns on the left side of `=`:

```fgo
let [first, second] = [10, "ten"]
let [count, label: string] = [20, "twenty"]
var [x, y]: int = [1, 2]
const [left, right]: string = ["a", "b"]
```

Rules:

- Only when a top-level `[a, b]` appears on the left side of an assignment statement's `=` are all top-level `[...]` on both sides of that line treated as binding/destructuring.
- `[...]` in other positions remain array literals.
- `[...]` nested inside elements of a destructuring line are still arrays or types.
- Destructuring patterns support:
  - `[a, b]`: all types inferred.
  - `[a, b: T]`: only `b` has an explicit type.
  - `[a: T, b: U]`: per-item types.
  - `[a, b]: T`: the whole pattern shares a type.
- When the right side is a top-level tuple list: `let` generates a short variable declaration, `var` generates a `var` declaration, and `const` generates a constant declaration.
- When the right side is a single multi-return expression: `let` / `var` are supported, while `const` is not; typed patterns first declare the typed names and then perform the binding. When `var` does not give explicit types to all names, it generates a short variable declaration `a, b := f()`.
- Patterns must be on a single line.
- `rest` and default values are only supported when the right side is a top-level tuple list; `rest` must be the last item, cannot be used together with a shared type, and `const` with `rest` is not supported.
- Destructuring of real array/slice variables, nested patterns, and object destructuring are not yet supported.

### 3.6 `catch` Error Handling

`catch` makes the common Go `(value, error)` check more compact:

```fgo
let number = Text.ToInteger("40")
catch number as numberErr {
    panic(numberErr)
}
```

Generates:

```go
number, numberErr := fgo_strconv.ToInteger("40")
if numberErr != nil {
    panic(numberErr)
}
```

A call can return multiple values as long as the last result is `error`; a `let` or assignment followed by `catch` still works. The binding name in `catch` may match any variable on the left side, and the error variable is appended to the end of the left side:

```fgo
let score, name = readPair()
catch score as pairErr {
    panic(pairErr)
}
```

Generates:

```go
score, name, pairErr := readPair()
if pairErr != nil {
    panic(pairErr)
}
```

You can also write `catch` directly on an expression without `let`. The expression may return any number of values as long as the last result is `error`; earlier ordinary results are discarded:

```fgo
catch useFunction() as err {
    panic(err)
}

catch readPair() as pairErr {
    panic(pairErr)
}
```

Generates:

```go
if err := useFunction(); err != nil {
    panic(err)
}

if _, _, pairErr := readPair(); pairErr != nil {
    panic(pairErr)
}
```

Semantics:

- In the binding form `let a, b = f(); catch a as err { ... }` or reassignment `a, b = f(); catch a as err { ... }`, the binding name must match one of the variables on the left side of the previous statement. The `let` form appends the error variable to the end of the short declaration, generating `a, b, err := f()`, and the error variable is visible in the current scope. The reassignment form uses a hidden temporary variable `___temp_err` (and `___temp_err_2`, etc. for additional occurrences) to generate `var ___temp_err error; a, b, ___temp_err = f()` and `if err := ___temp_err; err != nil { ... }`, so the error variable `err` is visible only within the catch block.
- In the expression form `catch <expression> as <errorName> { ... }`, no ordinary return value is bound; the expression is catchable as long as the last result in its return list is `error`. With a single `error` result it generates `if <errorName> := <expression>; <errorName> != nil { ... }`; with multiple results it fills ordinary results with `_`, for example `if _, _, <errorName> := <expression>; <errorName> != nil { ... }`. The error variable is visible only within that catch block and is not visible after the catch.
- The catch block only executes when the error is non-nil.
- If the catch block completes normally, execution continues; the value variable in the binding form may be a zero value or an incomplete value, so check it yourself before use.
- `let` and nested `catch` can continue to be used inside catch blocks.

Restrictions:

- The binding form must immediately follow a statement that declares or reassigns one or more variables, with no other statements in between; the binding name in `catch <binding> as <error> {` must match one of the variable names on the left side of the previous statement, and the last result of the right-side expression must be `error`.
- The expression form can be used for any method or function call whose return list ends with `error`, and the expression cannot be empty; ordinary results before the error are discarded as `_`, and the error result's type must be `error`.
- The catch header in both forms must be on a single line; `{` cannot be on a new line.
- The error variable cannot be `_`, cannot have the same name as any variable on the left side of the previous statement, and cannot use the FGO reserved words `let` or `catch`.
- `let` or assignment followed by `catch` inside `if`/`for`/`switch` initialization statements is not supported.
- The reassignment form does not declare a user-named error variable in the outer scope; it uses hidden temporary variables `___temp_err`, `___temp_err_2`, ... (avoiding existing identifiers in file order) and makes the error variable effective only inside the catch block via `if <error> := ___temp_err; <error> != nil { ... }`. Therefore, the same error name can be used multiple times in the same scope, and a variable with the same name can be freely declared in the outer scope.
- `catch` is a contextual keyword; it can still be used as an ordinary identifier elsewhere. `as` also has special meaning only in the catch header.

#### Built-in `Format.ReadLine` Prompt Input

FGO provides a built-in input helper in the `fmt` wrapper, similar to JS `prompt()`:

```fgo
let input = Format.ReadLine("Please input your Code: ")
catch input as inputError {
    Format.PrintLine("input error:", inputError)
}
```

Rules:

- The argument is optional and may be at most one string: when passed, the prompt is written to standard output (no newline is appended automatically).
- Reads one line from standard input, strips trailing `\n` and `\r`, and returns `(string, error)`.
- On EOF with no characters read, returns an empty string and an `error`; if some content was read before EOF, returns that content and treats it as success.
- Uses a persistent `bufio.Reader`, so buffered input is not lost across consecutive calls.
- Available in all three user modes; it is not a member of Go's `fmt` package, but a virtual member generated by the FGO wrapper.

#### Silent Failure: Single-Variable Assignment Automatically Captures error

When a single-variable assignment or `let` declaration has a right side that is a function call known to return `(T, error)`, the transpiler automatically captures the error into temporary variables `___temp_wild_error_1`, `___temp_wild_error_2`, ... (numbered in file order), prints the error to standard output via fmt (the wrapper's `PrintLine`), and then ignores it:

```fgo
function read() returns (value: string) throws err {
    return "ok"
}

function main() {
    var string value
    value = read()
}
```

Generates (kept on a single line):

```go
var ___temp_wild_error_1 error; value, ___temp_wild_error_1 = read(); if ___temp_wild_error_1 != nil { fgo_fmt.PrintLine(___temp_wild_error_1) }
```

Rules:

- Applies only to a single-variable assignment (`x = call()`) or a single-variable short declaration (`let x = call()` generating `x := call()`) in a statement list, and the call must be confirmed to return `(T, error)`: either a function signature in the same file or a known standard library wrapper function.
- The first return value is still handled as an ordinary assignment; type mismatches are reported by the Go compiler; for example, `Format.CollectTextParsed` returns `(int, error)` and cannot be assigned to a string variable.
- When the error is non-nil, its message is printed to standard output and execution continues; the program is not interrupted. Only single-result functions returning error, multi-variable assignments, expression statements, and other calls do not automatically receive this rule.
- This behavior is an explicit normalization syntactic sugar; when errors need to be truly handled, you should still use `catch` or explicit error checks.

### 3.7 `??` Null Coalescing

`??` is only allowed in standalone `let` declarations or simple variable assignment statements:

```fgo
let value = first() ?? fallback()
```

Generates:

```go
value := first(); if value == nil { value = fallback() }
```

```fgo
value = third() ?? fourth()
```

Generates:

```go
value = third(); if value == nil { value = fourth() }
```

Rules:

- The left side is evaluated only once; the right side is evaluated only when the left side is `null` (generated as `nil`), preserving short-circuit semantics.
- The left side must be a nullable type (pointer, interface, map, slice, channel, func, etc.); the type is inferred from the left side, and the Go compiler checks whether the `nil` comparison and the right-side assignment are legal.
- Only `let name = a ?? b` and `name = a ?? b` are supported; the latter can reassign a variable already declared with `var`/`let`, and the left side must be a nullable type with the type determined by the variable declaration. `var`/`const` declarations (`const` is not supported even with an explicit type; Go constants cannot have nullable types), function arguments, `return`, conditional expressions, and `??` inside nested expressions are all unsupported.
- Each statement may contain only one `??`, and the expressions on both sides cannot be empty; declaration/assignment statements must occupy a line of their own, with no other statements on that line.
- The generated result still occupies the original line and does not change line numbers; `null` continues to be converted to `nil` by subsequent passes.

### 3.8 Ternary Expressions

FGO ternary expressions are used for single-variable assignment: declarations must include an explicit type; when reassigning an already declared variable, the variable name can be used directly:

```fgo
var string a = isN ? "b" : "c"
var count: int = flag ? compute() : 0
var string label
label = isN ? "b" : "c"

let box = Box{}
box.Value = isN ? "b" : "c"
```

Generates:

```go
var a string; if isN { a = "b" } else { a = "c" }
var count int; if flag { count = compute() } else { count = 0 }
if isN { label = "b" } else { label = "c" }
___temp_variable_pick_teritary_1 := box.Value; if isN { ___temp_variable_pick_teritary_1 = "b" } else { ___temp_variable_pick_teritary_1 = "c" }; box.Value = ___temp_variable_pick_teritary_1
```

Rules:

- The declaration form captures four parts at transpile time: the boolean condition, the value type, the true-branch value, and the false-branch value; it supports `var <type> <variable> = <condition> ? <trueValue> : <falseValue>` and `var <variable>: <type> = <condition> ? <trueValue> : <falseValue>`, requires an explicit type, and supports only a single variable.
- The assignment form is `variable = <condition> ? <trueValue> : <falseValue>` or `obj.field = <condition> ? <trueValue> : <falseValue>`; the variable form reuses the previously declared variable type, and the selector form requires the root of the selector chain to be a variable name. Selector assignment generates a `___temp_variable_pick_teritary_<index>` temporary variable (numbered in order of appearance in the file): first reads the current value from the target field and obtains its type, assigns to the temporary variable in if/else, then writes back to the target field; the line and original line number are preserved.
- Only standalone single-line `var` declarations or assignments are supported; `let`/`const` declaration forms are not supported (`const` is not supported even with an explicit type; Go constants cannot be assigned via if/else or used as conditional branch results), nor are index/function-call return-value receivers/blank identifier lvalues, nested ternary expressions, or use as part of ordinary expressions such as function arguments, `return`, or `if` conditions.
- The condition and both branches must be non-empty; the condition is evaluated first, only the matching branch is computed and assigned, preserving short-circuit semantics.
- Inside parentheses, brackets, and braces of the condition or branches, ordinary expressions and colons may appear (such as slices and map/struct literals), but nested `?` is not allowed.
- The generated result still occupies the original line and does not change line numbers; the type in the declaration form continues through FGO's subsequent type preprocessing.

#### Why `const` Declarations Cannot Use `??` and Ternary Expressions

Even if written as `const` with an explicit type, these two forms cannot be used in `const` declarations; the reason is not "the type was not written", but the semantic limitations of Go constants themselves:

1. `??` needs to check whether the left side is `nil` and choose the right-side value accordingly. Go constants can only be booleans, numbers, strings, and constant types derived from them; they cannot be pointers, slices, maps, interfaces, channels, or funcs, nor can they take `nil`; null coalescing on constants has no legal semantics. Moreover, `??` is lowered to a statement-level assignment such as `x := a; if x == nil { x = b }`, whereas a `const` declaration must be a constant expression evaluable at compile time and cannot be reassigned after declaration.
2. Ternary expressions have no corresponding expression in Go; FGO lowers them to statement assignments like `if condition { target = trueValue } else { target = falseValue }`. `const` cannot be assigned in `if/else`, and its initializer can only be a constant expression; even if the condition is a compile-time constant, the current transpilation flow does not perform constant evaluation and only lowers it syntactically into control-flow statements, so it cannot be placed in a `const` declaration.
3. The role of the explicit type in a `var` ternary declaration is to tell the transpiler the type of the temporary variable and generate an assignable `var`; `const`, even with an explicit type, is still a read-only compile-time constant and does not thereby gain a storage location or assignability.

When you need `??` or a ternary, use `var` / `let` variables; when you need a compile-time constant, use a constant expression supported by Go directly, or compute with a `var` before an explicit branch and then use it.

### 3.10 `out` Address Argument Passing

`out` is only allowed at the start of a function call argument to pass the target address into the function:

```fgo
var int n
var string text
let count, err = Format.CollectTextParsed("42 hello", out n, out text)
```

Equivalent generation:

```go
count, err := fgo_fmt.CollectTextParsed("42 hello", &n, &text)
```

Rules:

- `out` is only legal as a function call argument, positioned as the first argument after the call parenthesis or as an argument after a comma; appearing elsewhere (for example `let p = out n`, on the right side of an assignment, outside call parentheses, or used alone) is a transpile-time error.
- `out` must be immediately followed by a target expression that starts with an identifier; variables, field selectors, and index expressions are supported (`out n`, `out box.Value`, `out values[0]`); whether it is addressable is checked by the Go compiler.
- During transpilation, only `out` is replaced with `&`, preserving the original line number and column position, without changing the number of function arguments or return values; `Format.CollectTextParsed` still returns `(successCount, error)`.
- All three user modes support `out`; `learner` mode warns that Go requires writing `&address` explicitly.
- `out` only acts as a keyword in call arguments when followed by a target expression; the field selector `x.out` is treated as ordinary field access.

### 3.9 Template Strings `` $`...` ``

A `$` immediately followed by a backtick forms a template string. When there is no valid interpolation, it is equivalent to Go's raw string `` `...` ``; when a valid interpolation exists, `${variable}` is replaced at transpile time with a string converted via `fmt.Sprint` (ultimately provided by the FGO wrapper's `FormatValue`) and concatenated:

```fgo
let name = "fgo"
let count = 42
Format.PrintLine($`Hello ${name}, count=${count}`)
```

The generated semantics are equivalent to:

```go
Format.PrintLine(`Hello ` + fmt.Sprint(name) + `, count=` + fmt.Sprint(count))
```

Rules:

- Function parameters, receivers, named return values, local `let`/`var`/`const` and destructured variables, `if`/`for`/`switch`/`range` initialization variables, variables introduced by `catch`/`using`, as well as package-level variables and constants participate in lexical scope determination.
- Simple variables are replaced directly; method calls and other simple expressions (such as `${err.Error()}` and `${a + b}`) require all variables referenced in the expression to be declared in the currently visible scope. Complex expressions are first written to temporary variables `___temp_string_insert_placement_1`, `___temp_string_insert_placement_2`, ... (numbered in file order); multiple interpolations are assigned from left to right, and then the final string concatenation is generated.
- Only variables currently visible at the template position in the current block and outer scopes may be referenced; variables declared later in the same block, or in other blocks or sibling scopes, are treated as undeclared.
- If `${}` is empty, its content has leading/trailing whitespace (such as `${ name }`), the referenced variable is undeclared, or it is not a valid simple variable/expression, the original `${...}` text is kept intact; pure literal expressions (such as `${1}`) are not replaced, and function literals inside expressions are not supported.
- Valid interpolations are converted via fmt's `Sprint`, supporting any printable type (int, bool, error, `fmt.Stringer`, etc.); the fmt dependency is only injected automatically when interpolation occurs, and ordinary `$`...`` still generates an ordinary raw string.
- Template content cannot contain a backtick (consistent with Go raw strings); a `$` not followed by a backtick causes a transpile-time error. `$` in `@` raw blocks, ordinary strings, and comments is not processed; FGO dialect syntax preprocessing is not supported inside expressions and they are parsed as Go expressions.
- Multi-line templates preserve the original number of newlines and line-number mapping; the generated expression uses raw string fragments to preserve newlines in the content.

## 4. `@` Backtick Raw Blocks

### 4.1 Syntax

```fgo
@`
...Go source preserved byte for byte...
`@
```

- The opening delimiter is `@` immediately followed by a backtick.
- The closing delimiter is a backtick immediately followed by `@`.
- The content between the two delimiters is preserved byte-for-byte in the generated Go.
- The delimiters themselves do not enter the generated code.
- The first `` `@ `` ends the block; the content cannot contain that sequence, and escaping is not supported.
- Raw block content does not participate in `let`, long keyword names, or package name/member name straightening.

### 4.2 Placement

Raw blocks are first replaced with comment markers with the same number of newlines, so they can be placed wherever Go comments are allowed:

- Between top-level declarations;
- Between statements in a function body;
- In positions where comments are allowed, such as import groups and struct field lists, as long as the restored syntax remains legal;
- At the start of a file, for build constraints such as `//go:build`.

If the position of a raw block requires an expression token and the surrounding code cannot complete the syntax afterwards, parsing reports an error.

### 4.3 Original Imports

Raw blocks may still use original Go names. To support this, a `.fgo` file containing raw blocks, when generating Go, will:

- Retain the original import for packages shadowed by wrappers;
- Also retain the wrapper imports and internal aliases used by FGO.

For example:

```fgo
import "fmt"

function main() {
	let message = "Hello"

	Format.PrintLine(message)

	@`
	fmt.Println(message + " raw")
	`@
}
```

The generated file imports both:

```go
import (
	fgo_fmt "example.com/app/fgo_std/fmt"
	fmt     "fmt"
)
```

- `Format.PrintLine` is rewritten to `fgo_fmt.PrintLine`.
- `fmt.Println` in the raw block uses the original `fmt`.
- FGO code uses wrapper names; raw Go uses original names.
- If the original import has an explicit alias, the raw block preserves that alias.
- If the original import is not actually used, a dummy reference is added at the end of the generated file to avoid an unused import error.
- When the same file imports both `math/rand` and `crypto/rand`, both have the original name `rand`; in this case at least one import must be given an explicit alias, otherwise an error is reported.

### 4.4 Line Numbers and Errors

- The marker preserves the same number of newlines as the original range, so `.fgo` and generated Go have matching line counts.
- The generated file contains `//line` directives pointing back to the source file; compile errors and panics can be located to `.fgo` line numbers.
- Go compile errors caused by raw block content are reported by the Go compiler.

## 5. Function Return Value Declarations

FGO provides `returns` / `throws` / `void` return value syntax after the parameter list.

`throws` and `throwable` are equivalent; `throws` is recommended as it reads better in English. Both are accepted.

```fgo
function parse(text: string) returns int throws {
    return from Text.ToInteger(text)
}

func pair() returns (int, string) {
    return 1, "one"
}

func notify() void {
}
```

### 5.1 Semantics

- The type list after `returns` defines ordinary return values.
- `throws` indicates that the function also returns an `error`, which is automatically appended to the end of the return value list.
- `void` indicates no ordinary return value.
- When there is no ordinary return value, the `returns` keyword can be omitted.
- Function bodies still use Go's `return`; `throws` only changes the signature. Rules for automatically adding the error result to `return` and for `return from` passthrough are described in 5.3.

Generation examples:

| FGO | Go |
|---|---|
| `returns (int) throws` | `(int, error)` |
| `returns int throws` | `(int, error)` |
| `returns (int, string) throws` | `(int, string, error)` |
| `returns (int)` / `returns int` | `(int)` / `int` |
| `returns (int, string)` | `(int, string)` |
| `throws` | `error` |
| `void throws` | `error` |
| `returns throws` | `error` |
| `returns void throws` | `error` |
| `throws err` | `(err error)` |
| `returns throws err` | `(err error)` |
| `returns (int) throws err` | `(___anonymous_return_value_1 int, err error)` |
| `returns (int, string) throws err` | `(___anonymous_return_value_1 int, ___anonymous_return_value_2 string, err error)` |
| `returns (value int) throws err` | `(value int, err error)` |
| `returns (value int) throws` | `(value int, _ error)` |
| `void` | no return values |
| `returns void` | no return values |
| `returns` | no return values |

### 5.2 Rules

- When there is only a single ordinary return value, the parentheses around the type can be omitted; multiple ordinary return values must be written as `returns (T, U)`.
- `returns int, string` is invalid; write `returns (int, string)` instead.
- Content after `returns` can be omitted, or `void` can be written; both mean no ordinary return value.
- `throws` alone means only error is returned: `func f() throws`.
- `void throws` also means only error is returned.
- Supported for ordinary functions, methods, function literals, function types, and generic functions.
- Native Go return value syntax remains available; `func f() (int, error)`, `func f() error`, etc. are not rewritten.
- `returns` in interface method signatures is currently not supported.
- If all return values are named, `_ error` or a named error is added automatically; partial naming that mixes named and unnamed values generates a mixed list and reports an error during FGO preprocessing. In `throws` cases, either name all of them or write types for all of them.
- `void`, `throws`, and `returns` are contextual keywords in return value positions. To use a type with the same name in a return value position, add parentheses, for example `returns (void)`.
- `catch` applies to functions or methods whose return list ends with `error`: the binding form can declare multiple ordinary return values, while the expression form discards ordinary return values; when the only result is `error`, you can write `catch <expression> as <errorName>` directly.

### 5.3 Return Statement Normalization: Automatic Error Returns and `return from`

FGO uniformly normalizes `return` inside functions with FGO return value declarations:

- **Omitting error**: in a `throws` / `throwable` function, a `return` that only gives ordinary return values automatically appends the trailing error. With a named error such as `throws err`, it appends that named result: `return value` generates `return value, err` and `return a, b` generates `return a, b, err`; with an unnamed error it appends `nil`. A named error that is never assigned is naturally `nil`. Transpilation only rewrites that `return` statement and does not change other statements or the signature.
- **Explicit error**: when returning an error, write the full value list, for example `return value, err` or `return value, null`; transpilation does not rewrite it.
- **Multi-return passthrough**: all multi-return passthrough must use `return from <expression>`, for example `return from Text.ToInteger(text)`. Transpilation strips `from` and generates `return Text.ToInteger(text)` without adding `, nil`; the number and types of return values are checked by the Go compiler.

Example:

```fgo
function parse(text: string) returns (value: int) throws err {
    let parsed, parseErr = Text.ToInteger(text)
    if parseErr != null {
        return 0, parseErr
    }
    return parsed
}

function passthrough(text: string) returns int throws {
    return from Text.ToInteger(text)
}
```

Generates:

```go
func parse(text string) (value int, err error) {
    parsed, parseErr := fgo_strconv.ToInteger(text)
    if parseErr != nil {
        return 0, parseErr
    }
    return parsed, err
}

func passthrough(text string) (int, error) {
    return fgo_strconv.ToInteger(text)
}
```

Rules:

- `return from` applies to all FGO functions, not only `throws` functions; an expression must follow `return from`, and an empty expression reports an error.
- An ordinary `return` in a `throws` function may only give ordinary return values (N values, with the named error or `nil` added automatically), or explicitly give N+1 values (the last being error); any other count reports a transpile-time error suggesting `return from`. Functions returning only error (N=0) can only give one error expression, a bare `return`, or `return from`.
- Non-`throws` FGO multi-return functions do not allow implicitly passing through multiple results with a single expression; this form reports a transpile-time error requiring `return from`. Explicitly listing ordinary return values is still allowed.
- Bare `return`, `return` in functions returning only error (`throws` with no ordinary return value), and `return` in ordinary Go functions remain unchanged.
- Nested functions/function literals are handled independently according to their own declarations; transpilation preserves original line numbers.

### 5.4 Naming the error Result

A name can follow `throws` to declare the appended `error` result as a Go named return value:

```fgo
function parse(text: string) returns (value: int) throws parseErr {
    let parsed, err = Text.ToInteger(text)
    value = parsed
    parseErr = err
    return
}
```

Generates:

```go
func parse(text string) (value int, parseErr error) {
    ...
    return
}
```

Rules:

- `throws err` or `returns ... throws err` generates a named error result.
- `error` is a type name, not a default variable name; by default `throws` does not create a named variable.
- The error variable name cannot be `_` or `error`, and cannot duplicate the name of an ordinary named return value.
- A named error is just a Go named return value:
  - Initialized to `nil` at function start;
  - Can be assigned within the function body;
  - A bare `return` returns the current named results;
  - It **does not automatically pass through** errors generated by internal calls; explicit assignment or return is still required.
- If ordinary return values are unnamed while error is named, FGO sequentially assigns ordinary return values named results `___anonymous_return_value_` plus a numeric index (starting at 1), for example:
  ```fgo
  returns (string) throws ex
  ```
  Generates:
  ```go
  (___anonymous_return_value_1 string, ex error)
  ```
  When ordinary return values are unnamed and error is named, multiple ordinary return values receive names `___anonymous_return_value_1`, `___anonymous_return_value_2`, etc. in order; for example, `returns (int, string) throws ex` generates `(___anonymous_return_value_1 int, ___anonymous_return_value_2 string, ex error)`. If the named error happens to occupy a candidate name, the index continues incrementing to avoid it. These generated names are ordinary named return values, and you can explicitly `return value, ex` or use a bare `return`; for a readable name, write:
  ```fgo
  returns (value string) throws ex
  ```
  Generates:
  ```go
  (value string, ex error)
  ```
- When ordinary return values are named while error is unnamed, FGO appends `_ error` to keep Go's result list naming rules consistent:
  ```fgo
  returns (value string) throws
  ```
  Generates:
  ```go
  (value string, _ error)
  ```
- Note: In Go, `(string, ex error)` is **not** "a string result + a named error". It is parsed as two named errors (`string` and `ex` are both names, and the type is `error`). Therefore, FGO's named error syntax generates `(___anonymous_return_value_1 string, ex error)` or `(value string, ex error)`.
- Named error is supported in function types, methods, and function literals.

### 5.5 Type Assertions, `if using`, and `predict`

Type assertions use `is`:

```fgo
if value is string {
    Format.PrintLine(value)
}
```

`is` generates a boolean type check (internally using a comma-ok assertion), rather than directly returning a value. Types may use suffix array/slice syntax:

```fgo
if value is int[] {
}
if value is int/[] {
}
if value is int[4] {
}
```

`if using` is used for initialization plus a condition check:

```fgo
if using (value, ok = <- ch) {
    Format.PrintLine(value, ok)
}

if using (value, ok = mapping[key]) {
    Format.PrintLine(value, ok)
}

if using (recovered = recover()) {
    Format.PrintLine(recovered)
}
```

Generates:

```fgo
if value, ok := <-ch; ok {
    Format.PrintLine(value, ok)
}

if value, ok := mapping[key]; ok {
    Format.PrintLine(value, ok)
}

if recovered := recover(); recovered != nil {
    Format.PrintLine(recovered)
}
```

Rules:

- Two variables: the second variable serves as the condition; `ok` is just a common name, and it does not have to be called `ok`.
- One variable: generates Go's `variable != nil`, suitable for `recover()`, calls returning error, and similar cases.
- The right side may be a channel receive, map lookup, comma-ok expression, or another expression.
- An ordinary `if init; cond` without `ok` is still written in direct Go form.

`predict` is shorthand for a deferred anonymous function block:

```fgo
predict {
    if using (recovered = recover()) {
        Format.PrintLine("recovered", recovered)
    }
}
```

Generates:

```fgo
defer func() {
    if recovered := recover(); recovered != nil {
        Format.PrintLine("recovered", recovered)
    }
}()
```

Restrictions:

- `predict` blocks have no parameters or return values.
- `is` is a boolean check and does not bind the asserted value; use an ordinary Go assertion when you need the asserted value.
- The type in `is` currently supports identifiers, selectors, pointers, and suffix array/slice syntax; complex type assertions such as map and struct are not yet supported.

## 6. Standard Library Qualifiers and Member Names

FGO generates wrapper packages from the `itsmygo` mapping tables. Source code can mix original Go names and new FGO names:

```fgo
import (
    "fmt"
    "strconv"
    "strings"
)

function main() {
    Format.PrintLine("hello")
    fmt.Println("hello")

    let upper = String.ToUpper("fgo")
    let lower = strings.ToLower("FGO")
    let number, err = Text.ToInteger("42")
    let wide, wideErr = strconv.ParseInt("2a", 16, 64)
    _ = upper
    _ = lower
    _ = number
    _ = err
    _ = wide
    _ = wideErr
}
```

The transpiler accepts:

- FGO package names (such as `Format`, `String`, `Text`);
- Original Go package names (such as `fmt`, `strings`, `strconv`) — only when the import has no explicit alias;
- Explicit import aliases;
- Original Go names or new FGO names for package-level members.

Package imports in generated code are uniformly changed to internal aliases (such as `fgo_fmt`) to avoid conflicts with user identifiers.

### 6.1 Import Rules

FGO package name import lists are supported:

```fgo
import {
    Format as F,
    BufferIO as Buffer,
    @"strconv",
}
```

- `Format` and `String` are FGO package names resolved through itsmygo; `BufferIO as Buffer` uses `as` to specify an FGO alias.
- `@"strconv"` is a native Go import path, used directly without name resolution; you can also write `"strconv"` directly, with `@` being merely an explicit marker.
- The two forms can be mixed in the same block.
- Formal import items must be separated by commas; the last item may or may not have a trailing comma, and a single import item needs no comma. Newlines, spaces, or explicit semicolons cannot serve as separators; otherwise an error is reported.
- The alias after `as` must be a valid Go identifier and cannot be a keyword, `_`, or `.`; both the alias and the original FGO package name can be used as qualifiers; importing the same path twice with different aliases reports an error.
- Native paths can also have aliases: `@"path" as Alias`.

During parsing, itsmygo's current effective table resolves `Format` to `fmt` and `String` to `strings`; during transpilation, source imports are then rewritten to generated wrapper paths, for example:

```go
import (
    fgo_fmt     "example.com/app/fgo_std/fmt"
    fgo_strings "example.com/app/fgo_std/strings"
)
```

Original paths appear only in source code and parsing results; generated code uses wrapper paths.

Rules:

- Write FGO package names as bare names; write native paths as strings.
- Resolve in reverse through the current itsmygo registry; project override tables also take effect.
- Unknown FGO package names report an error.
- FGO package names must be globally unique across all tables; duplicates cannot be resolved even with an alias and require changing the mapping table.
- After deduplication, each real import path is generated only once.
- Conflicts between original Go package names (for example `math/rand` and `crypto/rand`) can be distinguished with explicit aliases or FGO package names; files containing raw blocks must give at least one import an explicit alias.
- Source import paths use original Go import paths.
- `import . "fmt"` and `import _ "fmt"` are kept as-is without renaming; unqualified names under dot imports do not apply the mapping table.
- Do not directly import `<module>/fgo_std/...` paths.

### 6.2 Naming Principles

1. First understand the original API semantics.
2. Names that already meet the formal requirements (complete words, PascalCase, no strange abbreviations) remain unchanged.
3. Only give short, clear new names to names that are abbreviated, have odd casing, or have unclear semantics.
4. When a new name conflicts with an existing formal name, change the new name; never rename an API that was originally acceptable.

Therefore:

- `strconv.Atoi` -> `Text.ToInteger`, not `Text.ParseInt`, because `ParseInt` already exists and is formal.
- `strconv.Itoa` -> `Text.ToString`, not `FormatInt`.
- `fmt.Sprintf` -> `Format.FormatText`, not `Format.FormatString`, because newer Go already provides `fmt.FormatString`.
- `strconv.ParseInt`, `strconv.FormatInt`, `fmt.FormatString`, `os.RemoveAll`, etc. keep their original names.

## 7. Build Model

`fgo build` / `fgo run` / `fgo test` / `fgo transpile` all regenerate the project root `.gengo/`:

1. Copy the project tree; `.fgo` files are not copied directly.
2. Skip `.gengo`, `.git`, and other hidden directories, directories starting with an underscore, and nested modules.
3. Copy and fix `go.mod` and `go.sum`: relative-path `replace` directives are changed to absolute paths.
4. Generate a Go file for each `.fgo`:
   - Ordinary files: `foo.fgo` -> `foo_fgo.go`;
   - Test files: `foo_test.fgo` -> `foo_fgo_test.go` (preserving `_test.go` semantics).
5. Generate wrappers for packages with itsmygo tables (built-in tables cover common standard libraries; project tables can override or add entries):
   - `.gengo/fgo_std/<import path>/wrap.go`.
6. Write the `.fgo_shadow` marker and replace the old `.gengo`.
7. Run `go build` / `go test` in the corresponding directory of the `.gengo` mirror; `fgo run` first builds to a temporary binary and then runs it in the user's invocation directory.

Before running the build above, `fgo build` / `fgo run` / `fgo test` also scan `.fgo` / `.go` sources for external imports whose module path first segment contains a dot. If such a dependency has neither a matching `require` nor a local `replace`, FGO lists the missing dependencies and asks `[y/N]` whether to run `go get <path>@latest`; the install updates the project `go.mod` / `go.sum`, so later runs do not prompt again. `fgo transpile` does not check dependencies.

Generated Go files do not go through gofmt, to avoid changing raw block content. Wrapper files do go through gofmt.

### 7.1 Why `.gengo` Is Used

- The user's own import paths stay unchanged and resolve naturally within the shadow module.
- `.fgo` can be mixed with existing `.go`, resources, assembly, cgo, and `//go:embed` files.
- The source directory is not polluted.
- It can be deleted and rebuilt as a whole.

### 7.2 Import Paths

The shadow module's module path matches the original project. Wrapper paths are:

```text
<module>/fgo_std/<original import path>
```

For example:

```text
example.com/app/fgo_std/fmt
example.com/app/fgo_std/net/http
```

`fgo_std` is a reserved top-level directory name; the source project root cannot contain any entry named `fgo_std` (case-insensitive, counting both files and directories).

### 7.3 Build Constraints

Filename-based build constraints on `.fgo` files (for example `foo_linux.fgo`) are not preserved. Use a raw block instead:

```fgo
@`
//go:build linux

`@
package main
```

It has been confirmed that the `// Code generated` and `//line` headers in generated files do not affect build constraint recognition.

## 8. Errors

- Transpile-time errors output the complete source text of the offending line after `file:line:column: message` (or `file:line: message`), making localization direct.
- Table errors: `tableFile:lineNumber: message`.
- FGO syntax errors: `file:line:column: message`.
- `:=` errors suggest using `let`.
- `let` format errors indicate the token position.
- Unknown package-level members produce `package X has no FGO member "Y"`.
- Ordinary errors are output to stderr and exit with 1; usage errors and unknown commands exit with 2; `fgo run` passes through the program exit code, and signal exits map to 130.
- A failed generation does not leave a partial `.gengo`.
- Only a `.gengo` carrying the `.fgo_shadow` marker is deleted.

## 9. Current Limitations

- `catch` supports the binding form immediately following a one-or-more-variable `let` or reassignment (init-statement let/assignment is not supported), and also supports directly writing `catch <expression> as <errorName> { ... }` as long as the last result in the expression's return list is `error` (ordinary results are discarded as `_`).
- `??` only supports standalone single-line `let name = a ?? b` or simple assignment `name = a ?? b`; nested expressions, `var` declarations, and condition/argument/return value positions are not supported.
- Ternary expressions only support standalone single-line single-variable or simple selector assignment: `var` declarations with an explicit type (`var string a = cond ? b : c` / `var a: string = cond ? b : c`), or assignment to an already declared variable (`a = cond ? b : c` / `obj.field = cond ? b : c`, the latter using a `___temp_variable_pick_teritary_<index>` temporary variable); `const`, nested ternaries, other lvalues such as index/call receivers, and other expression positions are not supported.
- `returns` in interface method signatures is currently not supported.
- In `returns` type lists, partial naming that mixes named and unnamed values reports an FGO preprocessing error; fully named lists automatically get `_ error` appended.
- All multi-return `return` passthrough uniformly requires `return from <expression>`; ordinary `return` is only used for ordinary return values (`throws` automatically adds the named error or `nil`) or explicit error returns.
- Silent failure only covers single-variable assignments/`let` declarations confirmed to return `(T, error)`; it cannot fix type mismatches between the first return value and the target variable, and does not handle multi-variable assignments or expression statements.
- Template strings support `${variable}` and simple expressions whose referenced variables are all declared; complex expressions use `___temp_string_insert_placement_<index>` temporary variables. Empty `${}`, undeclared variables, `${ name }` with spaces, pure literals (such as `${1}`), and function literals are kept as-is; escaping backticks with backslashes inside templates is not supported.
- When a single return value is written without parentheses, `void`/`throws` used as ordinary type names need parentheses.
- Only package-level functions, types, constants, and variables are renamed; method names keep their original Go names.
- Generic functions are supported; generic type aliases are not yet supported.
- The built-in itsmygo table only covers the standard library; project tables can override built-in rules and add tables for custom packages that `go list` can resolve.
- `from` is a reserved prefix and cannot be used as a variable name, field name, or selector; struct fields and interface methods should also not be named `while`.
- Dot imports are not renamed.
- `go.work` is disabled in shadow builds.
- Mutable package-level variables are snapshots in wrappers.
- Nested modules are not supported; they are skipped with a warning when encountered.
- Raw block content is guaranteed by the user to be legal Go.
- The fgo toolchain does not yet provide a linter, LSP, or formatter; the documentation site's highlighting and Playground are independent frontend features.
