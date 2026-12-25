# Basic Syntax

## Long Keywords

```fgo
function main() {
    var input: channel int = make(channel int)
    _ = input
}
```

Both `function`/`func` and `channel`/`chan` are accepted.

## let

```fgo
let name = "fgo"
let value, ok = mapping[key]
let _ = sideEffect()
```

- `let` replaces `:=`.
- `:=` is an error in FGO.
- `let` cannot be used at package scope.
- Simple `let` does not support type annotations; use `var`/`const` or destructuring when a type is needed.

## catch

```fgo
let value = Text.ToInteger("42")
catch value as err {
    panic(err)
}
```

Generates:

```go
value, err := fgo_strconv.ToInteger("42")
if err != nil {
    panic(err)
}
```

Reassigning an existing variable can also be followed by `catch`:

```fgo
value = readValue()
catch value as err {
    panic(err)
}
```

Generates:

```go
var ___temp_err error
value, ___temp_err = readValue()
if err := ___temp_err; err != nil {
    panic(err)
}
```

The error variable `err` is visible only inside the catch block, so outer scopes can still freely declare their own `err` variable; hidden temporaries are allocated as `___temp_err`, `___temp_err_2`, … and will not conflict.

A call can return multiple values as long as the last result is `error`; a `let` or assignment followed by `catch` still works:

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

You can also write `catch` directly on the call without `let`; the expression may return any number of values as long as the last one is `error`, and ordinary results are discarded with `_`:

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

Restrictions:

- The binding form `catch value as err { ... }` supports a `let` or reassignment with one or more variables immediately before it; the binding name must match one of the variables on the left side of the previous statement, and the last result of the right-hand side must be `error`. In the `let` form, the error variable is appended to the end of the left side and is visible in the current scope; the reassignment form appends the hidden temporary `___temp_err` to the end of the left side and generates `if err := ___temp_err; err != nil`, so the error variable is scoped only to the catch block, does not take the outer `err` name, and does not shadow outer variables.
- The expression form `catch <expression> as <errName> { ... }` is for method/function calls whose return list ends with `error`; with a single `error` result it generates `if <errName> := <expression>; <errName> != nil { ... }`, and with multiple results it fills ordinary results with `_`; the error variable is scoped to the catch block, and the expression cannot be empty.
- The header must be on one line.
- The error variable cannot be `_`, nor have the same name as any variable on the left side of the previous statement.

## Format.ReadLine

`Format.ReadLine` is similar to JS's `prompt()` and reads a full line from standard input:

```fgo
let input = Format.ReadLine("Please input your Code: ")
catch input as inputError {
    Format.PrintLine("input error:", inputError)
}
Format.PrintLine($`You typed: ${input}`)
```

- The optional argument is a string prompt, printed to standard output without a trailing newline.
- Each call reads one line and strips trailing `\n` and `\r`.
- Returns `(string, error)`; at EOF with no content read, it returns an empty string and an error, while partial content before EOF is returned as success.
- Internally maintains a persistent Reader, so buffered input is not lost across consecutive calls.
- Available in all three user modes; no need to manually create a `bufio.Scanner` or `bufio.Reader`.

## Silent Failure (Single-Variable Assignment Automatically Captures error)

When the right-hand side of a single-variable assignment or `let` declaration is a function call confirmed to return `(T, error)`, error capture can be omitted; the transpiler generates a `___temp_wild_error_<n>` temporary to hold the error and, when non-nil, prints it to standard output (`Format.PrintLine`) and ignores it:

```fgo
var string value
value = read()
```

Generates:

```go
var ___temp_wild_error_1 error; value, ___temp_wild_error_1 = read(); if ___temp_wild_error_1 != nil { fgo_fmt.PrintLine(___temp_wild_error_1) }
```

- Only handles single-variable assignments of the form `x = call()` / `let x = call()` where the call returns `(T, error)`; the first return value is still type-checked like a normal assignment.
- `Format.CollectTextParsed` returns `(int, error)`; assigning it to a string is a type mismatch, so use the appropriate read API.
- Expression statements, multi-variable assignments, and functions whose only result is an error do not automatically use this rule.

## out Address Passing

Use `out` only in function call argument positions to pass an address:

```fgo
var int n
var string text
let count, err = Format.CollectTextParsed("42 hello", out n, out text)
```

Generates:

```go
count, err := fgo_fmt.CollectTextParsed("42 hello", &n, &text)
```

- `out` can only appear at the start of a function call argument; it cannot be used in non-call positions such as `let p = out n`, nor as a standalone ordinary variable.
- The target after `out` must start with an identifier and supports address expressions such as `out n`, `out obj.Field`, and `out values[0]`; whether it is addressable is checked by the Go compiler.
- `out` does not change the function's return values; for example, `Format.CollectTextParsed` still returns `(success count, error)`.
- `out` is supported in all three user modes; `learner` mode additionally warns that Go requires an explicit `&`.

## `??`

`??` is a statement-level null-coalescing syntax, usable only in `let` declarations or simple variable assignments:

```fgo
let value = first() ?? fallback()
value = third() ?? fourth()
```

Generates:

```go
value := first(); if value == nil { value = fallback() }
value = third(); if value == nil { value = fourth() }
```

- The left side is evaluated once, and the right side is evaluated only when the left side is `null`, preserving short-circuit semantics.
- The left side must be a nullable type; the type is inferred from the left side.
- Only standalone single-line `let name = a ?? b` / `name = a ?? b` is supported; the latter can reassign a previously declared variable.
- `var`/`const` declarations are not supported (not even `const` with an explicit type), nor are `return`, function arguments, conditions, nested expressions, or multiple `??` in one statement.

## Ternary Expressions

FGO's ternary expression is used for single-variable assignments. A declaration must include an explicit type; once the variable is declared in advance, a reassignment can use the variable name directly:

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

- Declaration form: `var <type> <variable> = <condition> ? <value> : <value>` or `var <variable>: <type> = ...`; translation captures four parts: boolean condition, value type, true branch, false branch.
- Assignment form: `variable = <condition> ? <trueValue> : <falseValue>`; the left side can be a single declared variable name or a simple selector chain of the form `obj.field`; the type comes from the previous declaration or the target field.
- A selector target generates a `___temp_variable_pick_teritary_<n>` temporary: it first writes the target's current value into the temporary to infer the type, then writes branch values in if/else, and finally writes back to the target.
- The condition is evaluated first, and only the selected branch is evaluated, preserving short-circuit semantics.
- Nested ternaries, `let`/`const` declaration forms (`const` is not supported even with an explicit type), indexed/function-call-return receivers/blank identifier lvalues, or use in expression positions such as function arguments, `return`, or `if` conditions are not supported.
- Must occupy a standalone line, and the expressions before and after `?` and `:` cannot be empty.

### Why `const` Declarations Cannot Use `??` and Ternary Expressions

Even when written as a `const` with an explicit type, these two syntaxes cannot be used in `const` declarations. The reason is not "missing a type" but the semantic limitations of Go constants themselves:

1. `??` needs to check whether the left side is `nil` and select the right side accordingly. Go constants can only be booleans, numbers, strings, and constant types derived from them; they cannot be pointers, slices, maps, interfaces, channels, or funcs, nor can they be `nil`; null coalescing has no legal semantics for constants. Moreover, `??` is lowered to a statement-level assignment like `x := a; if x == nil { x = b }`, while a `const` declaration must be a constant expression evaluable at compile time and cannot be reassigned after declaration.
2. Go has no corresponding expression for the ternary expression, so FGO lowers it to the statement assignment `if condition { target = trueValue } else { target = falseValue }`. A `const` cannot be assigned in `if/else`, and its initializer can only be a constant expression; even if the condition is a compile-time constant, the current transpilation pipeline does not perform constant evaluation and only lowers the syntax to control-flow statements, so it cannot be placed in a `const` declaration.
3. The role of an explicit type in a `var` ternary declaration is to tell the transpiler the temporary variable's type and generate an assignable `var`; even with an explicit type, `const` remains a read-only compile-time constant and does not gain storage or assignability.

Use `var` / `let` variables when you need `??` or a ternary; when you need compile-time constants, use constant expressions supported by Go directly, or compute with a `var` before the explicit branch.

## returns / throws

`throws` is equivalent to `throwable`; `throws` is recommended.

```fgo
function parse(text: string) returns (value: int) throws err {
    let parsed, parseErr = Text.ToInteger(text)
    value = parsed
    err = parseErr
    return
}
```

- `throws` appends an error result.
- `throws err` names the error.
- In functions using `throws` / `throwable`, a `return` that omits the trailing error value automatically appends the error result: with a named error such as `throws err`, `return value` generates `return value, err` and `return a, b` generates `return a, b, err`; with an unnamed error, `nil` is appended. A named error that is never assigned is naturally `nil`. Translation only rewrites that `return` statement.
- When returning an error explicitly, write the complete return list, such as `return value, err` or `return value, null`; `return` statements that already include an error and bare `return` are left unchanged.
- All multi-return forwarding must be written as `return from <expression>`, for example `return from Text.ToInteger(text)`; translation removes `from` and does not automatically append an error value. A plain `return` does not perform implicit forwarding.
- `void` means no result.
- When ordinary return values are unnamed while the error is named, results are generated in order as `___anonymous_return_value_1`, `___anonymous_return_value_2`, etc.; for example, `returns (string) throws ex` generates `(___anonymous_return_value_1 string, ex error)`.
::: warning
`throws` / `throwable` only changes the signature; it does not automatically catch or propagate errors from internal calls.
:::

- A named error does not automatically propagate internal errors.
- For a function using a named error (such as `throws err`), if the end of the function body might lack a `return`, translation automatically inserts a bare `return` before the closing brace; an existing trailing `return` is not duplicated, and `throws` with an unnamed error does not get this automatic insertion.

## Template Strings `` $`...` ``

FGO template strings start with `$` followed by a backtick. Normally, removing the `$` yields a Go raw string, except that `${variable}` is replaced with the variable's value:

```fgo
let name = "fgo"
let count = 42
Format.PrintLine($`Hello ${name}, count=${count}`)
```

- Interpolated variables are converted to strings through `fmt.Sprint` (`Format.FormatValue` in FGO), so types such as int, bool, and error can be interpolated directly.
- Simple variables are replaced directly; method calls or other simple expressions (such as `${err.Error()}`) require all referenced variables to be declared in the current lexical scope, and are first written into a `___temp_string_insert_placement_<n>` temporary before concatenation.
- Only content in `${}` that is a simple variable or valid expression with all referenced variables visible in the current scope (parameters, receiver, named return values, local variables, package-level variables/constants, etc.) is replaced.
- Inside class methods, `this` in `${this.Name}` refers to the current object; `wild`/`learner` also recognize `${self.Name}`, `learner` warns, and writing `self` in `pure` is an error.
- When `${}` is empty, the variable is undeclared, the content has leading/trailing whitespace (such as `${ name }`), or it is not a valid simple variable/expression (such as `${1}`, containing a function literal, or containing an undeclared variable), the `${...}` is left as-is.
- `$` must be followed by a backtick; `$` in `@` raw blocks, ordinary strings, and comments is unaffected.
- Multi-line templates are supported, preserving existing newlines and line numbers.

## null

```fgo
var value: any = null
if value == null {
}
```

FGO uses `null`, which generates Go's `nil`; `nil` is an error in `.fgo`.

## @ Raw Blocks

````fgo
@`
func helper(value string) string {
    return value + "!"
}
`@
````

::: warning
Raw blocks contain raw Go and do not participate in FGO type, keyword, or import rewriting; FGO syntax such as `throws` and `class` cannot be used inside them.
:::

Raw blocks are preserved byte-for-byte:

- `:=`, `func`, and `nil` can be used.
- Unaffected by FGO name mapping.
- If the standard library is needed, the file also keeps the original imports.

## while and Parenthesized Headers

```fgo
while (index < 3) {
    index = index + 1
}

for (let index = 0; index < 3; index++) {
}

if (index > 0) {
}

switch (index) {
case 0:
}
```

## Type Switch Headers

Type switches can use `oftype` / `typeof` shorthand headers:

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

- `switch oftype name { ... }` generates `switch name := name.(type) { ... }`, inspecting the type and binding `name` to the concrete type in each case.
- `switch typeof name { ... }` generates `switch name.(type) { ... }`; it only inspects the type and does not bind a new variable, so cases still use the outer `name`.
- `oftype` / `typeof` are contextual keywords in switch headers and are recognized only after `switch`; parenthesized forms `switch (oftype name) { ... }` and `switch (typeof name) { ... }` are also accepted.
- `name.(type)` is only valid in a type switch header; Go does not allow it as a standalone expression to return a type. Use `reflect.TypeOf` and similar APIs when a runtime type object is needed.

## dispatch

Use `dispatch` at the start of a statement to start a concurrent call or code block:

```fgo
dispatch work()

dispatch {
    work()
}
```

Generates, respectively:

```go
go work()

go func() {
    work()
}()
```

`dispatch` is treated as a keyword only at the start of a statement; `dispatch` in expressions or variable names is unaffected.

## async function and callback

An async function places `async` before the function name and declares callback parameters with `callback(type...) name`:

```fgo
async function load(name: string, callback(string, error) done) {
    dispatch {
        done("loaded " + name, null)
    }
}
```

Generates a function that accepts an ordinary Go function type:

```go
func load(name string, done func(string, error)) {
    go func() {
        done("loaded "+name, nil)
    }()
}
```

Rules:

- `callback(type...) name` generates the parameter `name func(type...)`; callback parameter types can use FGO forms such as `int/[]`.
- When the function body contains one or more `dispatch { ... }` blocks, each `dispatch` block generates its own `go func`, with no additional wrapping of the whole function body.
- When the function body contains no `dispatch { ... }`, the whole body is wrapped in a single `go func() { ... }()`.
- Async functions cannot declare `returns` / `throws`; results and errors should be passed back to the caller through `callback` parameters. Ordinary functions keep their existing signatures and error handling.

## is

```fgo
if value is string {
}

if values is int/[] {
}
```

`is` generates a boolean type check and does not bind the asserted value; when you need the value, write `v, ok := x.(T)`. Currently `is` only supports simple names, qualified names, pointers, and postfix array/slice types; map, func, chan, struct, and generic types are errors.

## using

```fgo
if using (value, ok = <- ch) {
}

if using (value, ok = mapping[key]) {
}

if using (err = doSomething()) {
}
```

- Two variables: the second variable is the condition.
- One variable: generates `name != nil`.
- Only supported in the `if` header.

## predict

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

`predict` has no parameters and no return value.
