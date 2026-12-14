# Atlas：FGO 文档代码高亮与补全研究

本目录记录 FGO 文档站（VitePress）代码高亮与编辑器补全的选型研究。

## 结论

**不要直接改现有 Go 插件。**

采用两层方案：

1. **代码高亮**：基于 Go 的 Shiki grammar 在本地派生一个 FGO grammar。
   - 不修改 `@shikijs/langs/go`。
   - 通过 VitePress 的 `markdown.languages` 注册 `go` 和 `fgo`。
   - `@` 原样块嵌入 `source.go`，所以块内保留原生 Go 高亮。
   - 静态文档高亮已接入；补全在 `/playground` 使用 CodeMirror。
2. **关键字/变量补全**：不使用 Shiki。
   - Shiki 是静态语法高亮器，没有补全 API。
   - 如果需要交互式补全，单独使用 CodeMirror 6 或 Monaco。
   - 第一版用轻量 FGO 词法/作用域分析提供关键字、导入名和局部变量补全；需要类型信息时再考虑 Go WASM 或 LSP 代理。
   - 不建议 fork gopls/VS Code Go。

## 为什么不直接改 Go 插件

### Shiki 的 Go grammar

- 直接修改 `@shikijs/langs/go` 会影响所有 Go 代码块，且升级 Shiki/VitePress 时容易丢失。
- 通过 `include: source.go` 扩展的试验不可靠：Go grammar 的规则会抢先匹配，FGO 新关键字没有稳定高亮。
- 正确做法是复制 Go grammar 对象，修改 `name`/`scopeName`，在 pattern 列表前插入 FGO 关键字规则。

### VS Code Go / gopls

- gopls 只理解 Go 语法；FGO 的 `let`、`returns`、后缀类型、`from`、`null` 等都不是 Go 语法。
- 要复用 gopls，必须先做 FGO → Go 预处理，并做位置映射；这相当于再写一个语言服务器。
- 直接改 gopls 或 VS Code Go 属于高成本、高维护、且与上游目标不一致的路线。

## 文件

- [PLUGIN_IMPLEMENTATION.md](PLUGIN_IMPLEMENTATION.md)：高亮/补全插件实现备忘。
- [CLASS_NOTES.md](CLASS_NOTES.md)：FGO 假 class 设计讨论。
- [research.md](research.md)：完整调研、对比矩阵、证据和推荐路线。
- [shiki/README.md](shiki/README.md)：Shiki 原型说明。
- [shiki/fgo.tmLanguage.json](shiki/fgo.tmLanguage.json)：失败的 `source.go` include 试验。
- [shiki/test.mjs](shiki/test.mjs)：运行 include 试验。
- [shiki/merge-test.mjs](shiki/merge-test.mjs)：可工作的“克隆 Go grammar + FGO 关键字前置”原型。
- [completion/README.md](completion/README.md)：补全路线与建议。
- [vscode](vscode)：最小可用的 VS Code 扩展。

## 快速运行原型

先安装文档站依赖：

```bash
cd docs
npm install
```

然后：

```bash
cd ..
node atlas/shiki/merge-test.mjs
```

原型会输出一段 Shiki HTML；块外 `function`、`let`、`null`、`is` 使用 FGO 关键字颜色，块内 `func`、`:=`、`nil` 使用 Go 颜色。
