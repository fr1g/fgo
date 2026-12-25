# Differences from Go

The following lists the main differences as "Go → FGO". See the corresponding sections for details.

## User modes

FGO supports three user modes, switched via `fgo.json` (JSON) in the project root: `wild` is the default current state; `pure` strictly restricts to FGO syntax and formal names (Go raw blocks only warn, and classes accept only `this`); `learner` keeps FGO fallback behavior but outputs Go usage caveats as translation-time warnings. See [User modes in the dialect spec](/en/spec/index).

## Overview table

| Go | FGO |
|---|---|
| `.go` | `.fgo` |
| `func` | `function` (also accepts `func`) |
| `chan` | `channel` (also accepts `chan`) |
| `:=` | `let` |
| `if err != nil` | `catch` |
| `(value, error)` | `returns ... throws` |
| `nil` | `null` |
| `[N]T` | `T[N]` |
| `[]T` | `T[]` or `T/[]` |
| `type Name Type` | `type Name from Type` |
| `switch v := x.(type)` | `switch oftype x` or `switch typeof x` |
| `&Type{...}` / constructor | `new Type{...}` / `new Type(...)` |
| `var name T` | `var T name` or `var name: T` |
| `func f(x int)` | `function f(x: int)` or `function f(int x)` |
| `func f[T any]` | `function f<T: any>` |
| `Foo[T]` | `from Foo<T>` |
| `struct` + embedding + interface assertion | `class` / `servantof` / `realize` |
| Manually calling an embedded field method | `base.Method()` |
| `x.(T)` | `x is T` (boolean check) |
| `if v, ok := <-ch; ok` | `if using (v, ok = <-ch)` |
| `defer func() { ... }()` | `predict { ... }` |
| `fmt.Println` | `Format.PrintLine` |
| `strconv.Atoi` | `Text.ToInteger` |
| `strings.ToUpper` | `String.ToUpper` |
| `import "fmt"` | `import "fmt"` or `import { Format }` |

### Keywords

The following shows the keywords used by Go and FGO.

| Keyword | Belongs to | Keyword | Belongs to |
|---|---|---|---|
| `break` | Go | `break` | FGO |
| `case` | Go | `case` | FGO |
| `chan` | Go | `chan` | FGO |
| `const` | Go | `const` | FGO |
| `continue` | Go | `continue` | FGO |
| `default` | Go | `default` | FGO |
| `defer` | Go | `defer` | FGO |
| `else` | Go | `else` | FGO |
| `fallthrough` | Go | `fallthrough` | FGO |
| `for` | Go | `for` | FGO |
| `func` | Go | `func` | FGO |
| `go` | Go | `go` | FGO |
| `goto` | Go | `goto` | FGO |
| `if` | Go | `if` | FGO |
| `import` | Go | `import` | FGO |
| `interface` | Go | `interface` | FGO |
| `map` | Go | `map` | FGO |
| `package` | Go | `package` | FGO |
| `range` | Go | `range` | FGO |
| `return` | Go | `return` | FGO |
| `select` | Go | `select` | FGO |
| `struct` | Go | `struct` | FGO |
| `switch` | Go | `switch` | FGO |
| `type` | Go | `type` | FGO |
| `var` | Go | `var` | FGO |
|  |  | `function` | FGO |
|  |  | `channel` | FGO |
|  |  | `let` | FGO |
|  |  | `catch` | FGO |
|  |  | `as` | FGO |
|  |  | `returns` | FGO |
|  |  | `throws` | FGO |
|  |  | `throwable` | FGO |
|  |  | `void` | FGO |
|  |  | `while` | FGO |
|  |  | `predict` | FGO |
|  |  | `null` | FGO |
|  |  | `from` | FGO |
|  |  | `using` | FGO |
|  |  | `is` | FGO |
|  |  | `class` | FGO |
|  |  | `servantof` | FGO |
|  |  | `realize` | FGO |
|  |  | `base` | FGO |
|  |  | `new` | FGO (contextual) |
|  |  | `oftype` | FGO (contextual) |
|  |  | `typeof` | FGO (contextual) |
|  |  | `async` | FGO (contextual) |
|  |  | `dispatch` | FGO (contextual) |
|  |  | `callback` | FGO (contextual) |
|  |  | `alike` | FGO (contextual) |

::: warning
"Belongs to" indicates which source syntax a keyword belongs to. Go keywords also belong to FGO; the extra entries on the right are FGO-specific or contextual keywords. `function`/`func`, `channel`/`chan`, and `throws`/`throwable` all map to the same Go semantics; the documentation recommends the long forms or `throws`.
:::

::: warning
`nil` is not a Go keyword but a predeclared identifier, so it is not included in the keyword table above; FGO explicitly forbids it and uses `null` instead.
:::

```fgo
function main() {
    var input: channel int = make(channel int)
    _ = input
}
```

Both `function`/`func` and `channel`/`chan` work, but the long forms are recommended.

## let and catch

Go:

```go
value, err := strconv.Atoi("42")
if err != nil {
    panic(err)
}
```

FGO:

```fgo
let value = Text.ToInteger("42")
catch value as err {
    panic(err)
}
```

`let` replaces `:=`, and `:=` is an error in FGO (except inside `@` raw blocks). `catch` supports a binding form directly following a `let` or reassignment with one or more variables, as well as an expression form for calls whose return list ends with `error`; the call may return multiple values as long as the last one is `error`. The binding form appends the error variable to the end of the left side:

```fgo
let score, name = readPair()
catch score as err {
    panic(err)
}
```

Equivalent Go:

```go
score, name, err := readPair()
if err != nil {
    panic(err)
}
```

When the call returns only `error`, `catch` can be written directly on the expression; with multiple results, earlier ordinary results are discarded as `_`:

```fgo
catch useFunction() as err {
    panic(err)
}

catch readPair() as err {
    panic(err)
}
```

Equivalent Go:

```go
if err := useFunction(); err != nil {
    panic(err)
}
```

## `??` and ternary expressions

FGO's `??` is statement-level sugar and can only be used in a standalone `let` / simple assignment:

```fgo
let value = first() ?? fallback()
```

Generates:

```go
value := first(); if value == nil { value = fallback() }
```

FGO's ternary expression is used for single-variable assignment; declarations require an explicit type, and already-declared variables can be assigned directly again:

```fgo
var string a = isN ? "b" : "c"
var string label
label = isN ? "b" : "c"
box.Value = isN ? "b" : "c"
```

Generates:

```go
var a string; if isN { a = "b" } else { a = "c" }
if isN { label = "b" } else { label = "c" }
___temp_variable_pick_teritary_1 := box.Value; if isN { ___temp_variable_pick_teritary_1 = "b" } else { ___temp_variable_pick_teritary_1 = "c" }; box.Value = ___temp_variable_pick_teritary_1
```

Both evaluate only the needed branch/right-hand expression, and neither supports nesting or use as part of an arbitrary expression. The assignment form of `??` can reassign a previously declared variable (including an explicit type; the left side must be a nullable type). The ternary supports already-declared variables and simple `obj.field` selector targets. `const` (even with an explicit type) does not support `??` or ternaries: Go constants can only have constant types such as bool/numeric/string, cannot be nullable types, and cannot be assigned in if/else or take part in statement-level lowering; ternary conditions are also not constant-evaluated at translation time, so no const initializer expression can be generated.

## Return values

Go:

```go
func parse(text string) (int, error)
```

FGO:

```fgo
function parse(text: string) returns int throws
```

Both `throws` and `throwable` are accepted; `throws` is recommended because it fits English grammar better.

Supported forms:

```fgo
function f() throws
function f() returns (int) throws
function f() returns (int, string) throws
function f() returns void
function f() void throws
```

Named error:

```fgo
function parse(text: string) returns (value: int) throws err {
    let parsed, parseErr = Text.ToInteger(text)
    value = parsed
    err = parseErr
    return
}
```

::: warning
A named error is an ordinary Go named result and does not automatically pass through errors from internal calls.
:::

FGO return statement normalization rules:

- `return value` automatically appends `, err` in a `throws err` function; it appends `, nil` when the error result is unnamed.
- `return value, err` explicitly returns the error.
- All multi-value passthrough must be written as `return from <expression>`, e.g. `return from Text.ToInteger(text)`; a plain `return` does not perform implicit passthrough.

## null

FGO writes `null`, which generates Go's `nil`:

```fgo
var value: any = null
```

Using `nil` in a `.fgo` file is an error; `@` raw blocks and standalone `.go` files are unaffected.

## Template strings

Go has no built-in template strings; FGO prefixes raw strings with `$`:

```fgo
let name = "fgo"
let count = 3
Format.PrintLine($`hello ${name}: ${count}`)
```

`${variable}` and `${expression}` (such as `${err.Error()}`) are translated into `fmt.Sprint` string conversions; complex expressions are first written to a temporary variable named `___temp_string_insert_placement_N`. If `${}` is empty, the variable does not exist in the current scope, or the content is invalid, it is left as-is. See the [dialect spec](/en/spec/index) for detailed rules.

## Silent failure

FGO allows single-variable assignment to omit the error of a call with a known `(T, error)` signature: the translator captures it in `___temp_wild_error_N`, prints the error to stdout, and ignores it. When you need to handle errors explicitly, still use `catch` or check the error.

## Arrays and slices

```fgo
let values = int/[]{1, 2, 3}
let fallback = int[]{1, 2, 3}
let fixed = int[3]{1, 2, 3}
```

- `T[]` / `T/[]`: slice.
- `T[N]`: fixed-size array.
- Array lengths support numbers, constant identifiers, and `...`; generic instantiation uses `from`, so it is not confused with bracketed arrays.

## Type declarations

Go:

```go
var name string
var count int = 1
```

FGO:

```fgo
var name: string
var count: int = 1
// or
var string name
var int count = 1
// shared type
var string first, string last
var (first, last): string

var (
    count: int = 1
    name: string = "fgo"
)
```

A type applies only to the immediately adjacent name; `var string first, last` must not make `last` a string as well. Parenthesized name groups are only for declarations without an initializer; initialization uses `[a, b]: T = [...]` destructuring.

A colon binds only to the immediately adjacent name:

```fgo
var a, b: string = "a", "b"    // a is inferred, b is string
```

Function/method parameters must be explicit for each item:

```fgo
function f(first: string, last: string)
function f(string first, string last)
```

Forbidden:

```fgo
function f(string first, last)
```

## Destructuring

```fgo
let [first, second] = [10, "ten"]
const [left, right]: string = ["a", "b"]
var [x, y]: int = [1, 2]
```

Top-level tuple destructuring supports rest and defaults; destructuring real array/slice variables, nested patterns, and object destructuring are still unfinished.

## Generics

Definitions use angle brackets:

```fgo
type Box<T: any> struct {
    Value: T
}

function identity<T: any>(value: T) returns (out: T) {
    out = value
    return
}
```

Instantiation uses `from`:

```fgo
let same = from identity<int>(1)
let box = from Box<string>{Value: "x"}
```

Nested generics require parentheses:

```fgo
from Box<(Box<int>)>
type Holder<T: (Box<int>)> struct{}
```

## Fake class

```fgo
type Greeter interface {
    Greet() string
}

class Go {
    Name: string
    function Greet() returns (string) {
        return "hello " + this.Name
    }
}

class Saber servantof Go realize Greeter {
    Rank: int
    function Greet() returns (string) {
        return base.Greet() + "!"
    }
}
```

- `class` generates a struct + methods + constructor; source uses `new Type(...)`, which generates `___ConstructorType(...)`.
- `servantof` generates Go anonymous field embedding, not virtual inheritance.
- `realize` generates a compile-time interface assertion.
- `base` generates an explicit base class method call.
- For the current object keyword, `pure` accepts only `this`; `wild`/`learner` also accept `self`, and `learner` warns when `self` is used.
::: warning
`servantof` is Go embedding, not virtual inheritance; there is no vtable, constructor chaining, or dynamic dispatch.
:::

- See [Fake class syntax](/en/guide/classes) for detailed semantics.

## Control structures

```fgo
while (index < 3) {
    index = index + 1
}

for (let index = 0; index < 3; index++) {
}

if (index > 0) {
}
```

`while` is an alias for `for`; the heads of `for`, `if`, `while`, and `switch` allow `()`.

## Type assertions, using, and predict

```fgo
if value is string {
}

if using (value, ok = mapping[key]) {
}

if using (recovered = recover()) {
}

predict {
    if using (recovered = recover()) {
        Format.PrintLine("recovered", recovered)
    }
}
```

::: warning
`is` is a boolean check and does not bind the asserted value; the two-variable form of `using` uses the second variable as the condition, and the one-variable form generates `!= nil`.
:::

- `is` is a boolean check and does not bind the asserted value; types only support simple names, qualified names, pointers, and postfix arrays/slices; map, func, chan, struct, and generic types are not supported.
- With `using`, the two-variable form uses the second variable as the condition, and the one-variable form uses `!= nil` as the condition.
- `predict` generates `defer func() { ... }()`.

## Imports

Plain path imports remain available:

```go
import "fmt"
```

FGO name imports:

```fgo
import {
    Format,
    String,
    @"strconv",
}
```

- Bare names are resolved through itsmygo.
- `@"path"` is a native Go path.
- Source parsing resolves the original path, which is rewritten in generated code to a `<module>/fgo_std/<path>` wrapper; the wrapper is generated in `.gengo`, and files containing raw blocks also keep the original import.

## Standard library

| Go | FGO |
|---|---|
| `fmt.Println` | `Format.PrintLine` |
| `fmt.Sprintf` | `Format.FormatText` |
| `fmt.FormatString` | Keep `Format.FormatString` |
| `strings.ToUpper` | `String.ToUpper` |
| `strconv.Atoi` | `Text.ToInteger` |
| `strconv.Itoa` | `Text.ToString` |
| `strconv.ParseInt` | Keep `Text.ParseInt` |
| `os.RemoveAll` | Keep `OS.RemoveAll` |

The naming principle prioritizes semantics; Go names that are already formal are not forcibly changed for consistency.

## Build

- `.fgo` files are not passed directly to the Go compiler; they are first generated into `.gengo/`.
- `.gengo` is a temporary shadow module; generated artifacts under `.fgo`, such as `.fgo/docs/`, should also not be committed. `fgo init` adds `.gengo/` and `.fgo/*` to `.gitignore` while keeping `.fgo/itsmygo/`; the root `fgo.json` is not affected, and projects created manually need to add these rules themselves.
- You can use `fgo run/build/test`; `fgo run <task-name>` runs a `fgo.json` task, and `fgo run --list` lists tasks.
- It can also be run via `go tool fgo`, so the project does not need to carry a binary.
