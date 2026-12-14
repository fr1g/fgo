# Playground

下面的编辑器使用 CodeMirror 6，提供：

- FGO 关键字补全；
- 常用 itsmygo 包名补全；
- 当前文档中 `let` / `var` / `const`、解构和常见 `name: Type` 参数的词法级变量补全；
- Go 语法高亮（CodeMirror 的 Go 语言支持）；FGO 专属关键字和原样块不做额外着色。

::: warning
这是词法级补全，不做类型检查、作用域分析和跨文件分析；页面只负责编辑，不构建、不运行、不产生诊断。
:::

需要完整类型信息时，后续应接入 Go WASM 或 LSP 代理。

<FgoPlayground />

## 说明

- 输入 `let ` 后按 `Ctrl-Space` 可以手动触发补全。
- 变量补全是词法级：不做作用域、类型和重名分析，type-first 参数（如 `string name`）不会进入补全列表。
- 该页面只在浏览器加载 CodeMirror，不影响普通文档页。
