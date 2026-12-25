# Design principles

FGO is not a new language, but a readable projection of Go. The following principles are used to decide whether a new syntax feature should be added and how it should be added.

## 1. Go semantics first

All sugar must map directly to Go:

```text
.fgo -> preprocessing -> plain Go in .gengo -> Go toolchain
```

::: warning
If a syntax feature would require FGO to implement its own runtime, vtable, exception propagation, or type checker, it should not enter the current stage.
:::

## 2. Readability over brevity

- `function` over `func`
- `channel` over `chan`
- `throws` over `throwable`
- `Format.PrintLine` over `fmt.Println`

Long-form aliases (`func`, `chan`) and native `import` remain compatible; Go declaration styles such as `:=`, `nil`, and the old type order are rejected. The documentation only recommends the formal forms.

::: tip
Aliases exist for migration and interoperability, not to encourage long-term mixing.
:::

## 3. Explicit over implicit

- A type applies only to the immediately adjacent name.
- Function parameters must each declare a type.
- A named error does not propagate automatically.
- `base` must explicitly call the base class method.
- Null values must be written as `null`.

::: warning
`var string a, b` does not make `b` a string. The type applies only to `a`; shared types must repeat the type or use `var (a, b): T`.
:::

## 4. One concept, one primary spelling

| Concept | Recommended form |
|---|---|
| Generic definition | `<T: any>` |
| Generic instantiation | `from Box<T>` |
| Array | `T[N]` |
| Slice | `T[]` or `T/[]` |
| Name group sharing a type | `var (a, b): T` |
| Destructuring assignment | `var [a, b]: T = [...]` |
| Class | `class` |
| Class construction | `new Type(...)` / `new Type{...}` |
| Inheritance/embedding | `servantof` |
| Interface implementation | `realize` |
| Parent method call | `base` |

## 5. Types bind to the immediately adjacent name

```fgo
var string a, string b    // allowed
var (a, b): string        // allowed
var string a, b           // forbidden
```

Shared types must repeat the type or use a parenthesized name group.

## 6. Type grouping and destructuring are two different things

```fgo
var (a, b): string
```

Parentheses mean "these names share a type", with no initialization.

```fgo
var [a, b]: string = ["x", "y"]
const [a, b]: string = ["x", "y"]
```

Square brackets mean "destructure from the right-hand side and assign".

::: warning
`var (a, b): string = [...]` is not an allowed form; when there is an initializer, use square-bracket destructuring.
:::

## 7. Do not hide Go

- `.go` files can coexist.
- Raw blocks are preserved byte for byte.
- Inside raw blocks is native Go, using native imports.
- `import { Format as F, @"strconv" }` can mix FGO names and native paths; formal import items must be separated by commas, and `as` can specify an FGO alias.
- Plain import paths remain usable.

::: warning
Do not directly import `<module>/fgo_std/...`; the wrapper is a generated artifact.
:::

## 8. Error handling must be explicit

```fgo
function parse(text: string) returns (value: int) throws err {
    ...
}
```

`throws` only names/appends an error result:

- does not catch automatically;
- does not return automatically;
- `catch` is merely call-site sugar;
- a named error is an ordinary Go named result.

::: warning
`throws` does not automatically pass through errors from internal calls.
:::

When you need to pass through all return values of another call, explicitly write `return from <expression>`; all multi-value passthrough must use `from`, and a plain `return` does not perform implicit passthrough.

## 9. A fake class is not inheritance

```fgo
class Saber servantof Go realize Greeter {
    Rank: int

    function Greet() returns (string) {
        return base.Greet() + "!"
    }
}
```

`servantof` generates Go embedding:

- no virtual dispatch;
- base class methods do not call subclass overrides;
- no constructor chaining, destructors, or access control.

::: warning
When you need real polymorphism, use the idiomatic Go approach of a method taking an interface rather than simulating a vtable.
:::

## 10. Tooling is replaceable, generated artifacts are deletable

- `.gengo` is a temporary shadow module.
- You can use the global `fgo`, `go tool fgo`, or project tool directives.
- Task scripts do not depend on npm.
- There is currently no watch/HMR.

## 11. Docs, tests, and limitations change together

Every added syntax feature should come with:

- generation rules;
- negative diagnostics;
- line-number preservation;
- documentation;
- tests;
- current limitations.

::: warning
The limitations page in the documentation must reflect the real state; it must not describe "not yet implemented" as "supported".
:::
