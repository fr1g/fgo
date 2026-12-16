# FGO 项目开发说明

## 用户模式（pure / learner / wild）

项目根目录的 `fgo.json` 使用 JSON 配置用户模式：

```json
{
  "mode": "pure",
  "userLanguage": "chs"
}
```

1. 字段名为 `mode`，兼容别名 `level`；两者同时存在时必须一致。
2. 配置缺失、内容为空或未指定值时默认 `wild`。
3. `userLanguage` 控制界面语言，可选 `chs`（默认）或 `en`，当前用于生成的 apidoc 界面与提示文字。
4. 非法 JSON、未知模式、非法 `userLanguage` 或 `mode`/`level` 冲突会使转译失败。
5. 可选的全局默认配置位于 `~/.fgo/fgo.json`，只提供 `mode` / `level`、`userLanguage`；优先级为项目根 `fgo.json` > `~/.fgo/fgo.json` > 内置默认值（`wild` / `chs`），项目省略的字段继承全局。
6. `fgo init` 会读取全局默认值并把解析后的 `mode` / `userLanguage` 写入新项目的 `fgo.json`。

### 三种模式

| 模式 | 定位 | 行为 |
|---|---|---|
| `wild` | 野路子模式（默认，现状） | FGO 与 Go 写法可混用；允许原生 Go 导入、Go 原版包名/成员名、raw block 等；不产生模式警告。 |
| `pure` | **「纯」**模式 | 严格要求 FGO 语法，拒绝 Go 原生导入和 Go 特性；包装包只生成有明确 itsmygo FGO 命名规则的导出；Go 原样块仅在翻译期警告，不拒绝。 |
| `learner` | Go 学习者过渡模式 | 保留 FGO 兜底和生成结果不变；对 FGO 兜底/语法糖在翻译期列出使用 Go 时会遇到的问题，作为警告输出，不阻止构建。 |

### `pure` 模式详细规则

1. 只允许 FGO 形式导入 `import { ... }`；拒绝原生 `import "fmt"`、原生 Go 导入别名、原生分组导入，以及 import 列表中的原生路径 `@"path"` 或字符串路径。
2. 正式导入支持 `Package as Alias` 别名（原生路径也支持 `@"path" as Alias`）；正式导入项之间必须用逗号分隔，最后一项后可带或不带逗号，单个导入不需要逗号；换行、空格和显式分号不能作为分隔符。
3. 要求 FGO 长关键字 `function` / `channel`；出现 `func` / `chan` 报错。
4. class 方法内只允许用 `this` 指代当前对象；普通方法体和模板字符串插值中的 `self` 都会报错。
5. 拒绝 Go 原版包名限定符（如 `fmt`，必须使用 FGO 包名 `Format` 或显式 FGO 别名）。
6. 拒绝 Go 原版成员名（如 `Format.Println`、`fmt.Println`，必须使用 FGO 正式名）。
7. 包装包只导出 `itsmygo` 中有明确 FGO 命名规则的符号；没有 FGO 命名规则的包装导出（如 `Format.Print`、`Format.Stringer` 等）不会生成。
8. 遇到 `@`...`` Go 原生块时只在翻译期产生警告，原样块仍保留并参与编译，警告通过 `fgo: warning:` 输出到 stderr。
9. 其余 FGO 语法（`let`、`catch`、`throws`、模板字符串、`??`、三元表达式、`out` 等）继续可用。

### `learner` 模式警告内容

`learner` 模式只增加翻译期警告，不改变生成代码。警告对应实际 Go 中需要处理的问题，例如：

1. `let` 与 Go `:=` 左侧至少一个新变量的规则。
2. `catch` / `returns` / `throws` 与 Go 显式结果列表、`if err != nil` 检查。
3. `while` 对应 Go 没有 while 语句。
4. `predict` 对应 Go 的 `defer func() { ... }()` 与 `recover`。
5. `using` / `is` 对应 Go 的初始化语句、类型断言 comma-ok 风险。
6. `out` 对应 Go 的显式 `&address` 传参。
7. `null` 对应 Go `nil`，只适用于可空类型。
8. `from` / `class` 等语法糖与 Go 泛型、结构体、接口、显式方法调用写法的差异。
9. 模板字符串插值需要显式转换（FGO 使用 fmt 转换）。
10. `??` 与三元表达式会被降级为 `if` 语句。
11. `throws` 自动补 `nil`、自动补裸 `return`。
12. 单变量赋值静默捕获 error 并输出后忽略。
13. `function` / `channel` 对应 Go 的 `func` / `chan`。
14. class 方法内使用 `self` 指代当前对象（`pure` 只接受 `this`）。

模式警告格式为 `文件:行:列: pure mode: ...` 或 `文件:行:列: learner mode: ...`，CLI 以 `fgo: warning:` 输出到 stderr。

### 相关实现位置

1. 配置读取与模式定义：`internal/fgoflags/fgoflags.go`。
2. 预处理期模式校验与 learner 警告：`internal/dialect/modes.go`；class 接收者关键字及模板内接收者校验：`internal/dialect/class.go`、`internal/dialect/templates.go`。
3. **「纯」**模式选择器与包装导出限制：`internal/transpile/transpile.go`、`internal/wrapgen/wrapgen.go`。
4. 静默失败的 learner 警告：`internal/transpile/wild_error.go`。
5. 项目模式加载与警告汇总：`internal/shadow/shadow.go`。
6. 转译期错误附带出错行全文：`internal/dialect/prepare.go`、`internal/transpile/transpile.go`。
7. 用户模式配置与说明文档：`README.md`、`docs/spec/index.md`、`docs/guide/syntax.md`、`docs/guide/tooling.md`、`docs/guide/limitations.md`。
