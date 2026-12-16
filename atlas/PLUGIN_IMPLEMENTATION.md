# FGO 文档插件实现备忘

## 范围

目标是给 VitePress 文档站提供：

1. FGO 代码块语法高亮；
2. `@\`...\`@` 原样块内的原生 Go 高亮；
3. 可选的关键字/变量补全。

补全不是 Shiki 的职责；Shiki 只负责静态高亮。

## 已确定的技术路线

### 高亮

- 不修改 `@shikijs/langs/go`。
- 在本地克隆 Go grammar，派生 `fgo` grammar。
- FGO grammar 的关键字规则放在 Go pattern 之前。
- raw block 规则放在最前面，并用 `source.go` 嵌入原生 Go。
- 同时加载 `go` 和 `fgo` 两个 grammar。

### 补全

- 不放在 VitePress 静态代码块里。
- 需要 playground 时使用 CodeMirror 6 + `@codemirror/autocomplete`。
- 第一版补全来源：
  - FGO 关键字；
  - itsmygo 包名；
  - 当前文件局部变量；
  - 标准库成员静态表。
- 需要类型信息时再考虑 Go WASM 或 LSP 代理，不 fork gopls。

## Grammar 形状

```js
const fgo = {
  ...go,
  name: 'fgo',
  displayName: 'FGO',
  scopeName: 'source.fgo',
  patterns: [
    {
      begin: '@`',
      end: '`@',
      name: 'meta.embedded.block.go.fgo',
      patterns: [{ include: 'source.go' }],
    },
    {
      begin: '\\$`',
      end: '`',
      name: 'string.quoted.raw.template.fgo',
      patterns: [
        { match: '\\$\\{[^}]*\\}', name: 'variable.other.interpolation.fgo' },
      ],
    },
    {
      match: '\\?\\?',
      name: 'keyword.operator.null-coalescing.fgo',
    },
    {
      match: '\\?',
      name: 'keyword.operator.ternary.fgo',
    },
    {
      match: '\\b(function|channel|let|catch|as|returns|throwable|throws|void|while|predict|null|from|using|is|out|class|servantof|realize|commandspell|self|this|async|dispatch|callback|alike)\\b',
      name: 'keyword.control.fgo',
    },
    ...go.patterns,
  ],
}
```

VitePress：

```ts
markdown: {
  languages: [go, fgo, itsmygo],
}
```

注意：`include: source.go` 依赖 Go grammar 已经加载；只注册 `fgo` 不够。

## 当前状态

- 高亮：已接入 `docs/.vitepress/config.mts`，注册 `go` / `fgo` grammar，raw block 嵌入 Go。
- 文档中 `fgo` 代码块已不再 fallback 到 txt。
- 补全：已接入 `/playground`，使用 CodeMirror 6 + 轻量 FGO completion。
- 实现文件：
  - `atlas/fgo-grammar.mjs`
  - `atlas/fgo-completion.mjs`
  - `docs/.vitepress/theme/components/FgoPlayground.vue`
  - `docs/playground.md`
- VS Code：`atlas/vscode/` 提供最小扩展：
  - TextMate 高亮
  - 关键字、变量、符号、包名/成员补全
  - 大小写不敏感匹配
  - 不做 IntelliSense/LSP

## 已验证原型

- [atlas/shiki/merge-test.mjs](shiki/merge-test.mjs)
- 块外 `function`、`let`、`null`、`is` 使用 FGO 关键字颜色。
- 块内 `func`、`:=`、`nil` 使用 Go 颜色。
- [atlas/research.md](research.md) 记录了失败的 `include: source.go` 扩展方案。

## 接入 VitePress 的步骤

1. 在 `docs/.vitepress/languages/` 放派生 grammar 生成器或静态 JSON。
2. 在 `docs/.vitepress/config.mts` 注册 `go` 和 `fgo`。
3. 将 FGO 示例代码块语言从 `go` 改为 `fgo`。
4. 生成 Go 代码的示例继续使用 `go`。
5. 检查 raw block 的闭合标记 `` `@ `` 不会与普通 Go raw string 冲突。
6. 构建并抽查：
   - FGO 关键字；
   - raw block 内 Go 关键字；
   - raw block 内注释/字符串；
   - `@` 原样块结束标记。

## 补全实现备忘

### CodeMirror 6

- 已实现 `/playground` 页面。
- 语言支持使用 `@codemirror/lang-go`，补全使用 `@codemirror/autocomplete`。
- 补全：`autocompletion({override: [fgoCompletionSource]})`。
- 第一版做词法级：
  - 扫描 `let`、`var`、解构模式、参数、receiver；
  - 收集当前文件可见名字；
  - 合并关键字和 itsmygo 包名；
  - 不做类型检查。
- 后续可接 Go WASM：
  - 用现有 `dialect.Prepare` + `go/parser` 做 AST/scope；
  - 把 FGO 位置映射回 Go 行号（现有 `//line` 机制可复用）。

### 不建议

- 用 Shiki 做补全。
- fork gopls。
- 把 Monaco/CodeMirror 引入每个普通文档页；只在 playground 页加载。

## 测试清单

- [ ] `fgo` grammar 注册成功。
- [ ] 块外关键字颜色正确。
- [ ] 块内 `func`、`:=`、`nil` 颜色正确。
- [ ] raw block 结束标记不会吞掉后续代码。
- [ ] 普通 Go 代码块不受影响。
- [ ] 构建时无 Shiki grammar 报错。
- [ ] 补全只在 playground 页加载。
