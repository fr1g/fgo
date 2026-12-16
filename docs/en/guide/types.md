# Type System

## Arrays and Slices

```text
T/[]   -> []T
T[]    -> []T
T[N]   -> [N]T
```

```fgo
let values = int/[]{1, 2, 3}
let fixed = int[3]{1, 2, 3}
var items: string/[] = string/[]{"a", "b"}
```

- `T[]` and `T/[]` are both slices; `/` is an explicit marker.
- `T[N]` is a fixed array.
- Array lengths support integer literals, constant identifiers (such as `int[Size]`), and `...`.
- The old `[]T`/`[N]T` forms are errors wherever type parsing is applied; expression positions may still accept them, see the limitations page.

## var / const

```fgo
var total: int = 1
var int count = 2
const answer: int = 42

var first: string, last: string = "a", "b"
var int x, int y = 3, 4
```

- The type-first and colon forms cannot be mixed on the same line.
- A colon binds only to the immediately preceding name:
  ```fgo
  var a, b: string = "a", "b"
  // a is inferred, b is string
  ```
::: warning
`var string a, b` does not make `b` a string. To share a type, repeat the type or use `var (a, b): string`.
:::

- A type applies only to the immediately preceding name:
  ```go
  var string a, string b
  var (a, b): string
  ```
- `var string a, b` is invalid; `b` does not inherit `string`.
- Parenthesized name groups are only for declarations without initializers; for initialization use `[a, b]: T = [...]`.
- Grouped declarations and multi-line single declarations are supported:
  ```fgo
  var (
      first: int = 1
      second: string = "two"
  )

  var value: int =
      42
  ```
- A name with neither a type nor an initializer is an error.

## Destructuring

```fgo
let [first, second] = [10, "ten"]
let [count, label: string] = [20, "twenty"]
var [x, y]: int = [1, 2]
const [left, right]: string = ["a", "b"]
```

Rules:

- A top-level `[a, b]` on the left of `=` is a binding pattern.
- A top-level `[...]` on either side of `=` on the same line is a binding.
- `[...]` in other positions is an array literal.
- `[a, b]: T` applies a type to the whole pattern.
- `[a, b: T]` gives an explicit type only to `b`.
- `[a: T, b: U]` types each item individually.
- Tuple rest and defaults are supported:
  ```fgo
  let [a, b = 2] = [1]
  let [head, ...tail] = [1, 2, 3]
  ```
- Current limitations: destructuring real array/slice variables, nested patterns, and object destructuring are not yet implemented.

## Functions and Methods

```fgo
function parse(text: string, base: int) returns (value: int) throws err
function parse(string text, int base) returns (int value) throws err
```

- Parameters and results are typed explicitly item by item.
- `Type first, last` is not allowed.
- Keeping a consistent form within one parameter/result list is recommended; the implementation parses item by item, so mixing does not error, but a mixed result list may be reinterpreted by Go as named results.
- Receivers are handled as a single declaration, written as `func (t: *T) M()` or `func (*T) M()`; native `func (t *T) M()` is an error.
- Function literals and function types are handled the same way.

## Struct Fields

```fgo
type Person struct {
    Name: string
    Age:  int
}
```

Type-first is also supported:

::: warning
Struct fields also follow the type-next-to-name rule; `string First, Second` is not allowed.
:::

```fgo
type Pair struct {
    string First
    string Second
}
```

The old `Name string` field syntax is an error.

## Interface Methods

```fgo
type Reader interface {
    Read(data: byte/[]) (count: int, err: error)
    Close() error
}
```

Interface method parameters/results follow the function rules, but interface method signatures do not support `returns` / `throws`; you must write native Go result types (such as `(...)` and `Close() error` above).
## Generics

Definitions:

```fgo
type Box<T: any> struct {
    Value: T
}

function identity<T: any>(value: T) returns (out: T) {
    out = value
    return
}
```

- Generics use `<...>` for definitions.
- Write constraints item by item: `<T: any, U: comparable>` or `<any T, comparable U>`.
- `<T, U any>` is forbidden.
- `[...]` cannot be used to define generic parameters.

Instantiation:

```fgo
let same = from identity<int>(value)
let box = from Box<string>{Value: "x"}
var value: from Box<int>
```

Nesting:

```fgo
from Box<(Box<int>)>
type Holder<T: (Box<int>)> struct{}
```

Unparenthesized `>>` is an error and prompts you to add parentheses.

### `alike` Type Sets

Go's `~T` type constraint is written as `alike T` in FGO, and postfix array syntax can be used:

```fgo
type Number interface {
    alike int | alike float64
}

type Slice interface {
    alike int/[] | alike string/[]
}
```

Generates:

```go
type Number interface {
    ~int | ~float64
}

type Slice interface {
    ~[]int | ~[]string
}
```

`alike` can also be used directly in generic parameter constraints, for example `<T: alike int | alike string>`; the original `~` syntax remains supported.

### `callback` Function Types

In parameter and type positions, `callback(type...)` can represent Go's `func(type...)`:

```fgo
function register(callback(string, int) done) {
    _ = done
}
```

This generates `func register(done func(string, int))`. It is most commonly used in `async function` signatures, but can also be used alone as a function type.

`from` is a reserved prefix and cannot be used as a variable name, field name, or selector.

## returns

```fgo
function parse(text: string) returns (
    value: int,
) throws
```

Multi-line result lists are normalized item by item, preserving line count. Ordinary return values and the error appended by `throws` are two groups of results; do not write the error in both ordinary return values and `throws`.

## null

FGO uses `null`, which generates Go's `nil`.
