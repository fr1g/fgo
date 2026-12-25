# Introduction

::: danger Do not use FGO in your production environment

Unless you are very confident.

:::

FGO (Formal Go) is a surface dialect of Go, not a new runtime or type system. It is implemented as a source-to-source translation layer:

```text
.fgo source
  ├─ preprocessing: keywords, let, catch, control flow, type syntax, import
  ├─ generate the .gengo/ shadow module
  └─ Go toolchain build/test/run
```

Therefore:

- It still uses Go's packages, types, interfaces, goroutines, channels, cgo, and `go.mod`.
- It can be mixed with existing `.go` files.
- It introduces no third-party runtime dependencies.
- Generated Go code lives in `.gengo/` and can be deleted and rebuilt at any time.

## Looks familiar?

- FGO has nothing to do with Fate/Grand Order (seriously). It is simply Formal GO.
- The library mapping source file `.itsmygo` is actually an abbreviated form of "Index Tool of SeMantic Yarn of GO". Looks awkward? I felt the same the first time I saw imposing naming like `fmt.Println`. It also has nothing to do with any anime works.
- The main constraint is human context; otherwise I would cram in all the C# and TypeScript styles.

## How this came about

While getting a deep♂ dive into Tauri, I felt a strong sense of insecurity: I don't know Rust at all. When reviewing AI-generated code, it is easy to lose track of where ownership went. Then I learned about a project called Wails, whose architectural design seemed friendlier to me, and learning Golang looked cheaper too. So should I switch to Wails? That's why I tried learning Go first.

And, as mentioned above, I was baffled by that inexplicable pile of names, and even **the evil gugugaga** seemed proud of itself, believing its humorous naming scheme was highly efficient. If you ask me, it's a joke: a simple lump like `fmt.println` is a natural-logarithm-base times better than some random big **P** at the start followed by another lump. Since gugugaga has already been this undignified, why not bring out the love-it-or-hate-it Pascal naming to save the day?

So really, those who can use it will find a use for it; those who can't can at least have a laugh. This project already has quite a lot of neta elements, doesn't it =)

## What it solves

All naming follows the same rule: prioritize semantics, then avoid abbreviations and historical baggage. FGO uses formal words such as `function`, `channel`, `returns`, `throws`, and `servantof`, while standard library package and member names are uniformly remapped by the itsmygo table, e.g. `fmt.Println` → `Format.PrintLine`, `strconv.Atoi` → `Text.ToInteger`.

FGO mainly addresses three categories of problems:

1. Standard library names are not formal enough and full of abbreviations.
   - `fmt.Println` → `Format.PrintLine`
   - `strconv.Atoi` → `Text.ToInteger`
   - `strings.ToUpper` stays `String.ToUpper`
2. Go declarations read too much like symbols.
   - `:=` → `let`
   - Type placement → `type name`/`name: type`
   - `[N]T` / `[]T` → `T[N]` / `T[]` / `T/[]`
3. Common error handling and control structures are verbose.
   - `if err != nil` → `catch`
   - `(value, error)` → `returns ... throws`
   - `if v, ok := <-ch; ok` → `if using (v, ok = <-ch)`
   - `defer func() { ... }()` → `predict { ... }`

The human-maintained official FGO itsmygo will place great emphasis on sensible naming. I will keep trying to find suitable names for the common standard library; combined with case-insensitive tab completion, it will still be efficient. *I mean, even if everyone uses AI to write code now, writing it yourself will surely become a little plot of your own in the tide of the times, right?*

And the ultimate goal is, at the very least, to provide a set of standard library names that people can recognize as genuine at a glance (rather than staring at SscanFscanFscanfSscanfScanfScan and trying to stave off a seizure). Even if nobody uses it, I hope FGO can become at least one person's final stepping stone into the Go world—a stepping stone that gently transitions from C-family languages to Go. If you want to transition gradually by comparing against Go syntax, you can use `learner` mode; if you want to first complete a project in strict FGO style, follow the [tutorial](/en/guide/tutorial/) and use `pure` mode from the start.

## Documentation map

Guide:

- [Design principles](/en/guide/principles): the criteria for FGO.
- [Differences from Go](/en/guide/differences): an overview table; start here.
- [Getting started](/en/guide/getting-started): installation, minimal project, task scripts.
- [Basic syntax](/en/guide/syntax): let, catch, returns, null, type switch (`oftype` / `typeof`), raw blocks.
- [Type system](/en/guide/types): arrays/slices, var/const, destructuring, generics, interfaces, `type Name from Type` new type definitions.
- [Fake class syntax](/en/guide/classes): class, servantof, realize, base, `new Type(...)` / `new Type{...}`.
- [Standard library mapping](/en/guide/stdlib): itsmygo and formal names.
- [Imports and builds](/en/guide/tooling): import lists, `.gengo`, `go tool`, task scripts.
- [Examples](/en/guide/examples): complete examples of common patterns.
- [Tutorial](/en/guide/tutorial/): a chapter-by-chapter project from Hello World to a static file server.
- [Playground](/en/playground): an in-browser syntax editor and lexical completion page; it does not run code.
- [Current limitations](/en/guide/limitations): syntax not yet completed.

Specification reference:

- [FGO dialect specification](/en/spec/): complete syntax and build rules.
- [Types and variable declarations](/en/spec/types): rule-by-rule type syntax.
- [itsmygo mapping table](/en/spec/itsmygo): mapping rules for package and member names.
- [Task scripts](/en/spec/tasks): `fgo.json` and task execution semantics.

## Are there still humans here?

Yes, yes—plenty, the package has plenty.
- Puns everywhere (right?): if you can't tell a human wrote this, you can diagnose yourself as non-human.
- A relatively complete redesign structure and rationale based on subjective C-family experience
- As if I didn't write the prompts myself and had to let Gemini do it instead, LMAO...

::: warning

Gōgle evil est.

:::
