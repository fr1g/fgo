# Pseudo-class Syntax

FGO provides a set of class syntax sugar that generates Go structs, methods, constructors, and interface assertions.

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
        return commandspell.Greet() + "!"
    }
}
```

## Keywords

| FGO | Go mapping |
|---|---|
| `class` | `type` + methods |
| `servantof` | anonymous field embedding |
| `realize` | compile-time interface assertion |
| `commandspell` | explicit base-class method call |
| `this` | current object; `wild`/`learner` also accept `self` |

## Generated Result

```fgo
type Greeter interface {
    Greet() string
}

type Go struct {
    Name string
}

func (this *Go) Greet() string {
    return "hello " + this.Name
}

func NewGo(Name string) *Go {
    return &Go{Name: Name}
}

type Saber struct {
    Go
    Rank int
}

func (this *Saber) Greet() string {
    return this.Go.Greet() + "!"
}

func NewSaber(Name string, Rank int) *Saber {
    return &Saber{Go: Go{Name: Name}, Rank: Rank}
}

var _ Greeter = (*Saber)(nil)
```

## Rules

::: warning
`go` is a Go keyword and cannot be used as a class name; write `class Go` instead.
:::

- A `class` name must be an identifier; `go` is a Go keyword and cannot be a class name, so use `Go`.
- `servantof` allows only one base class.
- `realize` can have multiple interfaces:
  ```fgo
  class Saber servantof Go realize Hero, Spirit { ... }
  ```
- Methods generate pointer receivers by default. **"Pure"** mode generates a receiver named `this`; `wild`/`learner` generate `self` and normalize `this` in the source to `self`. The generated result above uses **"Pure"** mode as an example.
- The constructor is named `New<ClassName>` and takes the recursively expanded fields as parameters.
- Base class fields and `commandspell` method paths can be resolved recursively within the same file.
- For cross-file or unknown base classes, the constructor takes a `base Base` parameter, and `commandspell` only points to the direct base class.
- `commandspell` only allows `commandspell.Method(...)`, not field access.
- Inside methods, use `this` to access the current object. `wild` and `learner` also accept `self`; `learner` warns when `self` is used, and `pure` accepts `this` only in current-object positions, erroring on `self`. The same rule applies in template string interpolation.
- `class` does not support generic parameters; use `type` and ordinary functions when generics are needed.

## Important Limitation: Not Inheritance

::: warning
`servantof` generates Go embedding, not virtual inheritance. Base class methods are not virtually dispatched to subclasses, and `commandspell` merely calls base class methods explicitly.
:::

`servantof` generates Go embedding, not virtual inheritance:

- Base class methods are promoted to the subclass;
- When a subclass overrides a method, calls to its own methods inside the base class are not virtually dispatched to the subclass;
- No vtable, constructor chain, destructors, or access control;
- `commandspell` merely calls the embedded base class method explicitly.

When polymorphism is truly needed, use the idiomatic Go approach of methods accepting an `interface`, not simulated vtables.

## Constructor Field Conflicts

If the base class and subclass have a field with the same name, constructor parameters conflict and generation reports an error. Rename the field explicitly.
