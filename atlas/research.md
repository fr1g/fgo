# FGO 文档代码高亮与补全调研

## 1. 问题

文档站需要：

1. FGO 代码块语法高亮；
2. FGO 关键字补全；
3. 变量补全。

候选路线：

- A. 直接改现有 Go 插件；
- B. 自己基于 Go 的 Shiki grammar 做高亮，并另外实现补全。

## 2. 当前技术基线

文档站是 VitePress 1.6.4，内部使用 Shiki 2.5.0。

本地证据：

- `docs/node_modules/vitepress/dist/node/index.d.ts` 提供：
  - `markdown.languages?: LanguageInput[]`
  - `markdown.languageAlias?: Record<string, string>`
  - `markdown.shikiSetup?: (shiki: Highlighter) => void`
- Shiki 自带 Go grammar：`@shikijs/langs/go`，scope 为 `source.go`。
- VitePress 代码块是构建期静态高亮，不包含编辑器或补全 UI。

Shiki 官方文档明确：自定义语言通过传入 TextMate grammar 对象到 `langs` 来加载，或后续 `loadLanguage()`。
参考：<https://shiki.style/guide/load-lang>

## 3. 路线 A：直接改现有 Go 插件

### A1. 改 Shiki Go grammar

做法：直接修改 `@shikijs/langs/go` 或 VitePress 内部 grammar。

问题：

- 影响所有 Go 代码块，FGO 关键字会污染 Go。
- `node_modules` 修改不可持久；升级依赖后丢失。
- VitePress/Shiki 内部 grammar 不是稳定扩展点。
- 仍然只解决高亮，不解决补全。

结论：不推荐。

### A2. 改 VS Code Go / gopls

做法：给 Go 语言服务器加入 FGO 语法支持。

问题：

- gopls 基于 Go AST/type checker；FGO 不是 Go 语法。
- 需要先实现 FGO parser，或者 FGO → Go 预处理 + 位置映射。
- 上游改动成本高，且 FGO 是独立方言，不适合塞进 Go 官方工具。
- 对 VitePress 文档站而言过重。

结论：不推荐。

## 4. 路线 B：本地派生 Shiki grammar

### 4.1 试验一：include Go grammar

`atlas/shiki/fgo.tmLanguage.json`：

```json
{
  "name": "fgo",
  "scopeName": "source.fgo",
  "patterns": [
    { "match": "\\b(function|let|...)\\b", "name": "keyword.control.fgo" },
    { "include": "source.go" }
  ]
}
```

结果：`function` 被着色，但 `let`、`null`、`is` 没有稳定命中 FGO 规则。原因是 Go grammar 的规则在组合时抢占了 token 分类。该方案不适合作为最终 grammar。

### 4.2 试验二：克隆 Go grammar 并前置 FGO 关键字

`atlas/shiki/merge-test.mjs`：

```js
const fgo = {
  ...go,
  name: 'fgo',
  scopeName: 'source.fgo',
  patterns: [
    { match: '\\b(function|channel|let|catch|...)\\b', name: 'keyword.control.fgo' },
    ...go.patterns,
  ],
}
```

结果：`function`、`let`、`null`、`is` 均得到关键字颜色；Go 原有 token 仍按 Go grammar 处理。

结论：**推荐**。它是一个自包含的派生 grammar，不修改上游包，也不会影响 Go 代码块。

### 4.3 原生块里的 Go 高亮

FGO 有 `@\`...\`@` 原样块。块内是原始 Go，不能按 FGO 关键字规则处理；否则 `func`、`:=`、`nil` 等会失去 Go 语义。

派生 grammar 必须在其它 pattern 之前加入原样块规则，并把块内容嵌入 Go grammar：

```js
const fgo = {
  ...go,
  name: 'fgo',
  scopeName: 'source.fgo',
  patterns: [
    {
      begin: '@`',
      end: '`@',
      name: 'meta.embedded.block.go.fgo',
      patterns: [{ include: 'source.go' }],
    },
    fgoKeywords,
    ...go.patterns,
  ],
}
```

同时必须把 Go grammar 也加载到 Shiki/VitePress，`include: source.go` 才能解析：

```ts
markdown: {
  languages: [go, fgo],
}
```

原型 `atlas/shiki/merge-test.mjs` 已覆盖：

```fgo
function main() {
    let value = null
    @`
    func raw() {
        value := 1
        _ = nil
    }
    `@
    if value is int/[] {
    }
}
```

实测块内 `func` 按 Go 关键字着色，`:=` 按赋值操作符着色，`nil` 按 Go 常量着色；块外 `function`、`let`、`null` 按 FGO 关键字着色。两者不会互相污染。

### 4.4 VitePress 接入方式

```ts
// docs/.vitepress/config.mts
import goLanguages from '@shikijs/langs/go'

const go = Array.isArray(goLanguages) ? goLanguages[0] : goLanguages

const fgo = {
  ...go,
  name: 'fgo',
  displayName: 'FGO',
  scopeName: 'source.fgo',
  patterns: [
    {
      match: '\\b(function|channel|let|catch|as|returns|throwable|void|while|predict|null|from|using|is)\\b',
      name: 'keyword.control.fgo',
    },
    ...go.patterns,
  ],
}

export default defineConfig({
  markdown: {
    languages: [go, fgo],
  },
})
```

然后把 FGO 代码块标成：

````md
```fgo
function main() {}
```
````

或者使用 `languageAlias: { fgo: 'fgo' }` 明确别名。

注意：`@shikijs/langs` 目前是 VitePress 的传递依赖；正式接入时应该把它加入 `docs/package.json` 的直接 devDependency，避免依赖提升带来的隐式依赖。

## 5. 补全：Shiki 不负责

Shiki 的输出是 HTML/token，不提供：

- 光标位置；
- 补全列表；
- 作用域/类型信息；
- 编辑器交互。

因此“用 Shiki 做关键字、变量补全”这个组合本身不成立，必须把高亮和补全拆开。

### 5.1 补全路线

| 路线 | 关键字 | 变量 | 类型信息 | 成本 | 适合 |
|---|---|---|---|---|---|
| 静态文档 + Shiki | 高亮 | 无 | 无 | 低 | 当前的 VitePress 文档 |
| CodeMirror 6 + 自定义 FGO 词法/作用域 | 强 | 局部变量可达 | 无/弱 | 中 | 文档 playground |
| Monaco + FGO language service | 强 | 强 | 取决于实现 | 中高 | 更像 IDE 的 playground |
| FGO → Go + gopls/LSP 代理 | 强 | 强 | 完整 Go 类型 | 高 | 需要真实类型/跳转的编辑器 |
| Fork gopls/VS Code Go | 强 | 强 | 完整 | 很高 | 不推荐 |

### 5.2 推荐补全方案

如果只是文档站内的 playground：

- 用 **CodeMirror 6**，它比 Monaco 轻，VitePress 页面集成简单。
- 用 `@codemirror/autocomplete` 注册 FGO completion source。
- 第一版：
  - 关键字补全：`function`、`let`、`catch`、`returns`、`throwable`、`while`、`predict`、`from`、`is`、`using`、`null`。
  - 导入补全：`Format`、`String`、`Text` 等 itsmygo 包名。
  - 局部变量补全：对当前文档做轻量词法扫描，收集 `let`、`var`、解构模式、函数参数和接收者。
  - 标准库成员补全：从 itsmygo 导出静态成员表，生成 JSON。
- 第二版如果需要类型/跳转：
  - 将 Go 的 `dialect.Prepare` + `go/parser`/`go/types` 编译为 WASM，或放在本地服务中。
  - 只对当前文件/包做分析，映射回 FGO 位置。
  - 不建议一开始就上 gopls 代理。

CodeMirror 的补全 API 参考：<https://codemirror.net/docs/ref/#autocompletion>

Monaco 适合更重的编辑器，但需要额外语言服务和 worker 配置；对 VitePress 文档站通常过重。

## 6. 结论

1. **高亮**：采用本地派生 Shiki grammar（克隆 Go grammar + 前置 FGO 关键字）。
2. **补全**：不使用 Shiki；如果需要 playground，使用 CodeMirror 6 + 自定义 FGO completion。
3. **不直接改 Go 插件**，也不 fork gopls/VS Code Go。
4. 先交付高亮；补全作为独立的 playground 功能，不和 VitePress 静态代码块耦合。

## 7. 后续落地

- 将派生 grammar 脚本放到 `docs/.vitepress/languages/` 或构建脚本中。
- 在 docs 配置注册 `fgo`。
- 把 `docs/guide/*.md` 中高亮语言从 `go` 改为 `fgo`（或同时保留 `go` 用于生成 Go 代码示例）。
- 若做 playground，新增 `/playground` 页面，使用 CodeMirror，不把这个依赖塞进普通文档页。

## 8. 参考

- Shiki 自定义语言：<https://shiki.style/guide/load-lang>
- VitePress Markdown 高亮：<https://vitepress.dev/guide/markdown#syntax-highlighting>
- CodeMirror autocompletion：<https://codemirror.net/docs/ref/#autocompletion>
- Monaco Editor：<https://microsoft.github.io/monaco-editor/>
- gopls：<https://github.com/golang/tools/blob/master/gopls/README.md>
- VS Code Go：<https://github.com/golang/vscode-go>
