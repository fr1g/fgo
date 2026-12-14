# 补全路线

Shiki 只做静态高亮，不做补全。

当前状态：已实现 `/playground`，使用 CodeMirror 6 和词法级补全。

推荐：

- 文档代码块：Shiki FGO grammar。
- 交互式 playground：CodeMirror 6 + `@codemirror/autocomplete`。
- 第一版补全来源：
  - FGO 关键字
  - itsmygo 包名
  - 当前文件的 `let` / `var` / 解构 / 参数 / receiver 局部名
  - 标准库成员静态表
- 需要真实类型信息时，再用 Go WASM 或本地 LSP；不建议修改 gopls。

不要用 Shiki 实现补全；它没有光标/补全模型。
