# Playground

The editor below uses CodeMirror 6 and provides:

- FGO keyword completion;
- completion for common itsmygo package names;
- lexical variable completion from `let` / `var` / `const`, destructuring, and common `name: Type` parameters in the current document;
- Go syntax highlighting (CodeMirror's Go language support); FGO-specific keywords and raw blocks get no extra coloring.

::: warning
This is lexical completion only: it does no type checking, scope analysis, or cross-file analysis. This page only handles editing; it does not build, run, or produce diagnostics.
:::

When full type information is needed, Go WASM or an LSP proxy should be integrated later.

<FgoPlayground />

## Notes

- After typing `let `, press `Ctrl-Space` to trigger completion manually.
- Variable completion is lexical: it does no scope, type, or duplicate-name analysis, and type-first parameters (such as `string name`) are not included in the completion list.
- This page loads CodeMirror only in the browser and does not affect regular documentation pages.
