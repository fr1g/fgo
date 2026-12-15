# 介绍

::: danger 不要用FGO到你的生产环境

除非你很有把握。

:::

FGO（Formal Go）是 Go 的表层方言，不是新的运行时或类型系统。它由一层源码转译实现：

```text
.fgo 源码
  ├─ 预处理：关键字、let、catch、控制结构、类型语法、import
  ├─ 生成 .gengo/ 影子模块
  └─ Go 工具链编译/测试/运行
```

因此：

- 仍然使用 Go 的包、类型、接口、goroutine、channel、cgo 和 `go.mod`。
- 可以与现有 `.go` 文件混排。
- 不引入第三方运行时依赖。
- 生成的 Go 代码在 `.gengo/` 中，可随时删除并重建。

## Looks familiar?

- FGO与Fate/Grand Order没有任何关系（认真）。单纯是Formal GO。
- 库映射生成源文件“.itsmygo”实际上是“Index Tool of SeMantic Yarn of GO”的摘要缩写。看着生硬？我第一次看到`fmt.Println`这种雷霆命名时也是同感。同样和某些番剧作品没有任何关系。
- 主要制约是人脑上下文，不然我会把整套C#写法和TypeScript写法都塞进去的。

## 它解决什么

所有命名都遵循同一套规则：先看语义，再避免缩写和历史包袱；FGO 用 `function`、`channel`、`returns`、`throws`、`servantof` 等正式词，标准库的包名和成员名则统一由 itsmygo 表重映射，例如 `fmt.Println` → `Format.PrintLine`、`strconv.Atoi` → `Text.ToInteger`。

FGO 主要改三类问题：

1. 标准库名称不够正式、缩写多。
   - `fmt.Println` → `Format.PrintLine`
   - `strconv.Atoi` → `Text.ToInteger`
   - `strings.ToUpper` 保持 `String.ToUpper`
2. Go 声明读起来偏符号化。
   - `:=` → `let`
   - 类型后置 → `type name`/`name: type`
   - `[N]T` / `[]T` → `T[N]` / `T[]` / `T/[]`
3. 常见错误处理和控制结构啰嗦。
   - `if err != nil` → `catch`
   - `(value, error)` → `returns ... throws`
   - `if v, ok := <-ch; ok` → `if using (v, ok = <-ch)`
   - `defer func() { ... }()` → `predict { ... }`

## 文档地图

指南：

- [设计原则](/guide/principles)：FGO 的判断标准。
- [与 Go 的差异](/guide/differences)：一张总表，先看这个。
- [快速开始](/guide/getting-started)：安装、最小项目、任务脚本。
- [基础语法](/guide/syntax)：let、catch、returns、null、raw block。
- [类型系统](/guide/types)：数组/切片、var/const、解构、泛型、接口。
- [假 class 语法](/guide/classes)：class、servantof、realize、commandspell。
- [标准库映射](/guide/stdlib)：itsmygo 和正式名称。
- [导入与构建](/guide/tooling)：import 列表、`.gengo`、`go tool`、任务脚本。
- [示例](/guide/examples)：常见写法的完整示例。
- [Playground](/playground)：浏览器内的语法编辑与词法补全页，不运行代码。
- [当前限制](/guide/limitations)：尚未完成的语法。

规范参考：

- [FGO 方言规范](/spec/)：完整的语法与构建规则。
- [类型与变量声明](/spec/types)：类型语法的逐条规则。
- [itsmygo 对照表](/spec/itsmygo)：包名与成员名的映射规则。
- [任务脚本](/spec/tasks)：`fgo.json` 与任务执行语义。

## 还有人类吗？
有的有的包有的。
- 随处可见（吗）俏皮话：这要是看不出人类那你可以确诊非人类了。
- 比较完整的基于主观C系体验的改造结构和思路
- 提示词不是我自己写难道还不得不去让Gemini代劳吗笑吐、、、

::: warning

Gōgle evil est.

:::