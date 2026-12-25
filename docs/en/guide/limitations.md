# Current Limitations

FGO is still converging. Below, syntax limitations, build limitations, and capabilities that are already complete are distinguished.

## User Mode Limitations

- Project mode and interface language are configured in `fgo.json` (JSON) and may inherit optional global defaults from `~/.fgo/fgo.json`; when both are missing, they default to `wild` and `chs`; invalid JSON, an unknown mode, an invalid `userLanguage` value, or a `mode`/`level` conflict causes translation to fail. `userLanguage` can be `chs` (default) or `en` and currently affects generated apidoc UI and notices.
- `pure` mode only allows FGO-style imports (`import { Package }`, supporting `Package as Alias` with items separated by commas) and the long keywords `function`/`channel`. It rejects Go native imports, native import aliases, `func`/`chan`, and Go standard package/member names. Wrapper packages only export symbols with explicit itsmygo naming rules (unrenamed native Go symbols are not generated). Go raw blocks only warn and are not rejected.
- In `pure` mode, class methods only accept `this` to refer to the current object; `self` is disallowed in both regular methods and template strings. In `wild`/`learner`, both are available, and `learner` emits a warning for `self`.
- Therefore, when a `pure` project needs standard library APIs whose members are not covered by the built-in table (for example, `net/http`'s `ListenAndServe` or `FileServer`), you need to add rules for those members under the project's `.fgo/itsmygo/` so the wrapper exposes the corresponding FGO names; do not switch back to `wild` just to use them. See [Hands-on Tutorial Chapter 6](/en/guide/tutorial/06-http-server).
- `learner` mode only adds translation-time warnings and does not change the generated output; the warnings cover points of attention between FGO fallbacks/syntax sugar and actual Go code, and do not block the build.

## Syntax Limitations

- The old `[]T` / `[N]T` in type positions reports an error; `[]T{...}` in ordinary expression positions may still pass through directly (see "Semantic Notes" below).
- Destructuring of actual array/slice variables (for example, `let [a, b] = values`), nested destructuring, and object destructuring are not yet supported.
- Destructuring rest and default values are only supported when the right-hand side is a top-level tuple list; `const` destructuring does not support rest, and rest cannot be used together with a shared type.
- Typed destructuring with `let` / `var` (such as `let [a: int, b] = f()`) first declares the typed names and then binds them; when not all names are given explicit types, `var` generates a short variable declaration `a, b := f()`. Write explicit types or a tuple list when you need true `var` semantics.
- Parenthesized name groups only support no initializer; use `[a, b]: T = [...]` for initialization.
- `func`, `struct`, and `interface` type expressions are not yet wired in for `var` / `const` type annotations, parameters, results, or struct fields; `type F func(...)` and `returns func() int` are exceptions.
- Type-first custom types depend on the known type names in the current file; for cross-file types, class names, generic parameters, and dot-imported types, prefer `name: Type`.
- Multi-return `var` declarations with different explicit types are not yet supported.
- Complex nested generics need parentheses, for example `Box<(Box<int>)>`; an unparenthesized `>>` reports an error.
- Interface method parameters/results follow function rules, but interface method signatures do not support `returns` / `throws`; write native Go result types instead.
- `is` only supports simple names, qualified names, pointers, and suffix array/slice types; map, func, chan, struct, and generic type assertions report an error.
- Classes do not support generic parameters; `servantof` allows only one base class.
- `from` is a reserved prefix and cannot be used as a variable name, field name, or selector.
- `new`, `oftype`, and `typeof` are contextual keywords: `new` is recognized only in `new Type(...)` / `new Type{...}`, and `oftype` / `typeof` only in switch headers; elsewhere they remain ordinary identifiers.
- `while` is a contextual keyword; do not name struct fields or interface methods `while`, as they are currently rewritten as the loop keyword.
- Mixing type-first and colon styles within the same parameter/result list does not report an error, but the result list may be reinterpreted by Go as named results; using only one style per list is recommended.

## Build and Wrapper Limitations

- Wrappers are only generated for packages with an itsmygo table; packages without a table keep native imports.
- The built-in tables only cover common standard libraries; project `.fgo/itsmygo/` tables can override built-in rules and can add tables for custom packages resolvable by `go list`.
- Package-level variable wrappers are snapshots: assigning to wrapper variables such as `OS.Output`, `OS.Input`, and `OS.ErrorOutput` does not affect the original standard library variables.
- Generic functions generate forwarding functions; generic type aliases are not yet supported and are skipped with a warning.
- Shadow builds use `GOWORK=off`, so `go.work` is not involved.
- Nested modules are skipped with a warning; `fgo_std` (case-insensitive) is a reserved name at the root directory.
- `fgo clean` only deletes `.gengo` directories marked with `.fgo_shadow`; manually created `.gengo` directories are not deleted.
- Users are responsible for ensuring raw block content is valid Go.

## Completed

- Long keywords, let, catch
- returns / throws / named error
- null
- while, parenthesized control headers
- is / using / predict
- Interface method parameters/results, generic parameters, multiline returns
- var/const type ordering
- Destructuring declarations (top-level tuples, including rest/default values)
- Struct fields
- Per-item function parameter/result types
- Generic definitions `<...>` and `from Foo<T>`
- `type Name from Type` new type definitions
- Nested generic parentheses
- Mixed import lists and native `@"path"` / `"path"`
- Statement-level `??` (standalone single-line `let` / simple assignment only)
- Statement-level ternary expressions with explicit types (standalone single-line `var` declaration initializers, or assignments to declared variables/`obj.field` simple selectors)
- Fake classes, plus `new Type(...)` / `new Type{...}` class construction and `___Constructor<ClassName>`
- Type switch headers `switch oftype` / `switch typeof` (including parenthesized forms)
- Missing external dependency checks with interactive installation before build/run/test
- Grouped `var` / `const`, multiline single declarations
- Array-length constants and `from Foo<T>`
- Project custom itsmygo tables (standard library or custom packages)

## Semantic Notes

- `is` is a boolean check and does not bind the asserted value.
- Named errors do not automatically pass through errors from inner calls.
- When `throws` uses a named error, a missing `return` at the end of the function body gets a bare `return` automatically appended at translation time; an existing trailing `return` is not duplicated, and unnamed errors do not get one automatically.
- All multi-return pass-throughs must uniformly be written as `return from <expression>`; a plain `return` only handles ordinary return values or explicit error returns.
- With two variables, `using` uses the second variable as the condition; with one variable, it generates `!= nil`.
- `catch` supports the binding form immediately after a `let` or reassignment with one or more variables, as well as writing `catch <expression> as <errorName> { ... }` directly as long as the last result in the expression's return list is `error` (ordinary results are discarded as `_`). Result-list inference covers local functions, type methods, and imported package functions and named-type methods (including third-party packages without itsmygo tables).
- `??` only supports `let name = a ?? b` and simple assignment `name = a ?? b`, and requires the left-hand side to be a nullable type; it cannot be used in `var`/`const` declarations, function parameters, `return`, or nested expressions. `const` is not supported even with an explicit type.
- Ternary expressions only support standalone single-line single-variable/simple-selector assignments: a `var` declaration with an explicit type (`var string a = cond ? b : c` / `var a: string = cond ? b : c`), an assignment to a declared variable (`a = cond ? b : c`), or `obj.field = cond ? b : c` (through a `___temp_variable_pick_teritary_N` temporary variable); only the matched branch is evaluated, and `const`, index/call receiver lvalues, and nested ternaries are not supported.
- `const` (even with an explicit type) cannot use `??` or ternary expressions: Go constants cannot be nullable types and cannot be assigned in `if/else`, while `??`/ternary lower to statements in FGO; use `var`/`let` variables when you need these behaviors.
- `[]T{...}` / `[N]T{...}` in expression positions may still pass through directly; new code should use `T[]` / `T[N]`.
- Template strings support simple variables or simple expressions in which all referenced variables are declared; complex expressions (such as `${err.Error()}`) use `___temp_string_insert_placement_N` temporary variables. Empty `${}`, undeclared variables, spaced `${ name }`, pure literals (such as `${1}`), and function literals inside expressions are kept as-is; FGO dialect preprocessing does not run inside expressions.
- Silent failure only applies to single-variable assignments/`let` declarations confirmed to return `(T, error)`; it does not fix type mismatches between the first return value and the target variable, nor does it handle expression statements or multi-variable assignments.
