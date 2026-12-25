# FGO Types and Variable Declarations

This document describes the type declaration rules currently implemented. Type syntax is still converging; see the end of the document for unfinished parts.

## 1. Arrays and Slices

FGO uses suffix types:

```text
T/[]   -> []T      // explicit slice
T[]    -> []T      // fallback slice
T[N]   -> [N]T     // fixed-length array
```

Examples:

```fgo
let values = int/[]{1, 2, 3}
let fixed = int[3]{1, 2, 3}
var items: string/[] = string/[]{"a", "b"}
```

- Both `T[]` and `T/[]` denote slices.
- `T[N]` denotes an array.
- Array lengths support integer literals, constant identifiers, and `...`. Generic instantiation uses `from`, so it does not collide with array brackets.
- Generic instantiation must be written `from Foo<Bar>`; `Foo[Bar]` is an array.
- Legacy `[]T` and `[N]T` report errors where type parsing is wired in; raw blocks and `.go` files are unaffected.

## 2. `var` / `const`

Both type-first and colon forms are supported:

```fgo
var int count
var count: int
var string first
var string last
var (first, last): string
var first: string, last: string
var a: int, b: string
```

A colon binds only to the immediately preceding name:

```fgo
var a, b: string = "a", "b"    // a inferred, b is string
```

To give multiple names the same type:

```fgo
var string a, string b
// or
var (a, b): string
```

Rules:

::: warning
`var string a, b` is invalid. A type applies only to the adjacent name; `b` does not inherit `string`.
:::

- A single line cannot mix type-first and colon forms.
::: warning
A parenthesized name group is only for shared types without initializers; when initializers are present, bracket destructuring must be used. Parentheses mean "shared type"; square brackets mean "destructuring assignment".
:::

- A parenthesized name group is only for shared-type declarations **without initializers**:
  ```fgo
  var (a, b): string
  ```
  With initializers, use square-bracket destructuring:
  ```go
  var [a, b]: string = ["x", "y"]
  ```
  Rationale: parentheses express only "these names share one type", while square brackets express "destructure/assign from the right". Their semantics differ and they are not mixed.
- A `var` name with neither a type nor an initializer reports an error.
- `const` must have an initializer.
- Grouped declarations and multi-line single declarations are supported.

### 2.1 Grouped Declarations

```fgo
var (
    count: int = 1
    name: string = "fgo"
)

const (
    A: int = iota
    B
    C
)
```

Each spec inside a group follows the same rules as a single declaration; bare names in a `const` group preserve Go's inheritance semantics.

### 2.2 Multi-line Single Declarations

```fgo
var value: int =
    42
```

Multi-line declarations preserve source line counts.

## 3. Destructuring Declarations

`let` / `var` / `const` support a top-level `[a, b]` pattern on the left side of `=`:

```fgo
let [first, second] = [10, "ten"]
let [count, label: string] = [20, "twenty"]
var [x, y]: int = [1, 2]
const [left, right]: string = ["a", "b"]
```

Rules:

- Only when a top-level `[a, b]` exists on the left side of an assignment's `=` are top-level `[...]` on both sides of that line treated as bindings.
- `[...]` elsewhere is an array literal.
- Nested `[...]` inside elements of a destructuring line remain arrays or types.
- Pattern types:
  - `[a, b]`: all inferred.
  - `[a, b: T]`: only `b` has an explicit type.
  - `[a: T, b: U]`: per-item types.
  - `[a, b]: T`: the whole pattern shares a type.
- Patterns must fit on one line.
- Rest and defaults are only available when the right side is a top-level tuple list:
  ```fgo
  let [a, b = 2] = [1]
  let [head, ...tail] = [1, 2, 3]
  let [first, ...rest: int/[]] = [4, 5, 6]
  ```
  - Missing elements without a default use `null` (generates Go `nil`).
  - Rest is supported only in the last position; untyped rest generates `[]any`.
  - Rest cannot be combined with a shared type; `const` rest is not supported.
  - When the right side is a single multi-return expression, rest and defaults cannot be used (for example, `let [a, ...rest] = pair()` reports an error).
- When the right side is a top-level tuple list, `let` / `var` / `const` generate a short declaration, `var` declaration, and constant declaration respectively; when the right side is a single multi-return expression, `let` / `var` are handled as multi-return assignment and `const` is unsupported. Typed patterns declare the typed names first and then complete the binding; for example, `let [a: int, b] = pair()` generates `var a int; a, b := pair()`.
- Real array/slice variable destructuring, nested patterns, and object destructuring are not yet supported.

## 4. Generics

Generic definitions use angle brackets:

```fgo
type Box<T: any> struct {
    Value: T
}

function identity<T: any>(value: T) returns (out: T) {
    out = value
    return
}
```

- Type parameter lists use `<...>`.
- Each type parameter states its constraint individually: `<T: any, U: comparable>` or `<any T, comparable U>`.
- Shared constraints such as `<T, U any>` are forbidden.
- Defining generic parameters with `[...]` is forbidden.

Nested generics require one level of parentheses to prevent `>>` from being parsed as a shift:

```fgo
type Holder<T: (Box<int>)> struct {
    Value: T
}

let outer = from Box<(Box<int>)>{Value: inner}
```

Not allowed:

```fgo
type Holder<T: Box<int>> struct{}    // error
let outer = from Box<Box<int>>{}     // error
```

Generic instantiation uses the `from` prefix:

```fgo
let same = from identity<int>(value)
let box = from Box<string>{Value: "x"}
var value: from Box<int>
```

Generates Go:

```go
identity[int](value)
Box[string]{Value: "x"}
Box[int]
```

- `from` may be followed by a generic instantiation; `type Name from Type` also declares a new type, as described in section 8.
- `from` is a reserved prefix and cannot be used as a variable name, field name, or selector; a non-generic `from Foo` in an expression is not rewritten and fails at Go compile time.
- Type parameters in type parameter lists and return types use `Foo<T>`.
- Arrays still use the suffix `T[N]`; generic instantiation no longer uses `Foo[T]`.

## 5. `null`

FGO uses `null`; generated Go code uses `nil`:

```fgo
var value: any = null
if value == null {
}
```

- `null` is transpiled to Go `nil`.
- `nil` in `.fgo` reports an error.
- Raw blocks and standalone `.go` files are unaffected.

## 6. Functions and Methods

Parameters and results in function/method definitions must each have an explicit type:

```fgo
function parse(text: string, base: int) returns (value: int) throws err
function parse(string text, int base) returns (int value) throws err
```

Shared-type name lists are forbidden:

```fgo
function f(string first, last)    // forbidden
```

Rules:

- Keep each parameter/result list consistent: all type-first or all colon. The implementation parses per item, so mixing does not report an error, but mixing in a result list may be reinterpreted by Go as named results and should be avoided.
- Every parameter/result must have an explicit type.
- A receiver is treated as a single declaration; the FGO form is `func (t: *T) M()` or `func (*T) M()`, and the native `func (t *T) M()` reports an error.
- Function literals and function types follow the same rules.
- Struct fields must repeat the type on every item; shared types apply only to `var` / `const` forms `(a, b): T` or `[a, b]: T`.
- Interface method parameters/results follow the same rules, but interface method signatures do not support `returns` / `throws`; write native Go result types instead.

## 7. Struct Fields

```fgo
type Person struct {
    Name: string
    Age:  int
}

type Pair struct {
    First:  string
    Second: string
}
```

Type-first is also supported, but the type applies only to the adjacent name:

```fgo
type Pair struct {
    string First
    string Second
}
```

::: warning
Struct fields also obey "a type binds only to the adjacent name": `string First, Second` is not allowed; repeat the type or declare each field separately.
:::

Both the legacy `Name string` form and shared-type `string First, Second` form report errors.

## 8. Type Definitions

FGO uses `from` to define a new type based on an existing type:

```fgo
type TickMessage from Time.Time
```

Generates:

```go
type TickMessage time.Time
```

- `type Name from Type` generates Go's `type Name Type`, which defines a new type. It is distinct from `Type`, does not inherit `Type`'s methods, and requires explicit conversion on assignment, such as `TickMessage(value)`.
- `type Name = Type` still means a Go type alias: `Name` and `Type` are the same type.
- Types after `from` use FGO type syntax, for example `Time.Time`, `int/[]`, or `Box<int>`.
- Both single type definitions and `type ( ... )` groups are supported; each definition in a group writes its own `from`.

## 9. `returns` / `throws`

`throws` is equivalent to `throwable`; `throws` is recommended.

The new ordering in type positions also applies to `returns` results:

```fgo
function parse(text: string) returns (value: int) throws err {
    let parsed, parseErr = Text.ToInteger(text)
    value = parsed
    err = parseErr
    return
}
```

- `returns (value: int)` generates the Go named result `value int`.
- `throws err` appends `err error` at the end.
- A named error is still just a normal Go named result; it does not automatically propagate errors from internal calls.
- In a `throws` function, a `return` missing the error automatically fills in the named error (or `nil` when the error is unnamed); all multi-return forwarding must uniformly use `return from <expression>`.

## 10. Current Limitations

The following areas are not yet fully wired into the unified type syntax:

- `func` / `struct` / `interface` type expressions as `var` / `const` annotations, or as types of function/method parameters and struct fields. `type F func(...)` and `returns func() int` are not subject to this limitation.
- Type-first unknown custom types depend on known type names; for cross-file, class, generic parameter, and dot-imported types, prefer `name: Type`.
- Multi-return `var` declarations with differing explicit types.
- Uniform errors for legacy `[]T` / `[N]T` in ordinary expressions.
- Real array/slice variable destructuring.
- Top-level tuples support rest and defaults; nested destructuring and object destructuring are unsupported.
- Fake classes, see [Fake class syntax](/en/guide/classes).
- Grouped `var` / `const`, multi-line single declarations, and parenthesized no-initializer name groups are supported.
