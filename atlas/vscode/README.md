# FGO VS Code 扩展

最小可用版本，只做基础能力：

- `.fgo` 语法高亮
- FGO 关键字补全（含 `self`、`this`、`async`、`dispatch`、`callback`、`alike` 等新语法）
- `??` 与三元表达式高亮（`keyword.operator.*.fgo`）及基础 snippet
- `$` 模板字符串高亮（`string.quoted.raw.template.fgo` / `variable.other.interpolation.fgo`）
- 词法级变量名补全
- 函数、类型、class 名补全
- 包名补全
- `Format.` / `String.` 等已知包的成员补全
- 基础符号 snippet：`()`、`{}`、`[]`、`""`、`` `...` ``、`` @`...`@ ``、`??`、带显式类型的 `var ... = cond ? a : b`、`` $`...` `` 模板字符串
- 大小写不敏感匹配

不做 IntelliSense、类型检查、跳转、重命名、诊断或 LSP。

## 文件

```text
atlas/vscode/
  package.json
  language-configuration.json
  syntaxes/fgo.tmLanguage.json
  completion.js
  extension.js
```

## 运行

在 VS Code 中按 F5 使用扩展开发宿主，或：

```bash
code --extensionDevelopmentPath="$(pwd)/atlas/vscode"
```

## 打包

```bash
cd atlas/vscode
npx @vscode/vsce package
```

## 补全说明

- 变量、函数、类型、class、字段名通过词法扫描收集。
- 大小写不敏感匹配；输入前缀的大小写会保留在过滤文本中。
- 包成员来自静态表，不做真实类型分析。
- `Format.`、`String.`、`Text.`、`OS.`、`IO.`、`File.`、`Path.`、`Time.`、`Errors.`、`Sync.` 有成员补全。
- 基础符号只在显式触发补全且没有单词前缀时出现。

## 原生块提示

grammar 在 `@` 原样块内嵌入 `source.go`。如果安装了 Go 扩展，块内会使用 Go 语法高亮；没有 Go 扩展时，原样块可能只有外层 scope。

补全包含 FGO 关键字（含 `out`、`import ... as ...` 别名）、`Format.ReadLine`、重命名后的 `fmt` 成员以及 `BufferIO`、`OS.Input`/`OS.Output`/`OS.ErrorOutput` 等映射。
