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

## 心路历程

在对Tauri进行深♂入使用的时候深刻感受到一种不安全感：Rust我完全不会。Review AI代码的时候很容易就忘记所有权到哪去了。然后了解到这里有个项目叫Wails，其架构设计对我来说还更友好，而且看起来学习Golang成本也更低。那我转头去用Wails吧？然后我就先尝试上手学习Go了。

然后如上所述，我被莫名其妙的那坨命名震惊到了，甚至**邪恶咕咕嘎嘎**好像还很自豪觉得它那套幽默命名能很高效。我说是搞笑吧，`fmt.println`这样单纯的一坨比莫名其妙开头大大的一个**P**然后再写一坨要好自然对数的底数倍。既然咕咕嘎嘎已经如此不体面了，那不如请出让人又爱又恨的那套Pascal命名来救一下吧？

所以说真的，能用上它的人自然会找到用处，用不上的人可以博一笑。此项目的neta元素已经非常之多了不是吗=）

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

人类维护的FGO官方itsmygo将会十分注重命名的合理性。我会一直尝试给常用标准库准备合适的名字，搭配大小写不敏感的tab补全仍然会很高效。*我是说，即便大家都用AI写代码了，但是自己写想必能成为时代洪流中的自留地吧？*

而且最终目标其实是，最起码提供一套人一眼盯真的标准库命名（而不是对着SscanFscanFscanfSscanfScanfScan然后抑制癫痫发作）。即便没人用，希望FGO能够成为至少一个人的最终迈向Go世界的跳板——这是一个能温和地从C系语言切换到Go的跳板。想对照 Go 写法逐步过渡，可以使用 `learner` 模式；想先按严格的 FGO 写法完成一个项目，可以跟[实践教程](/guide/tutorial/)从头使用 `pure` 模式。

## 文档地图

指南：

- [设计原则](/guide/principles)：FGO 的判断标准。
- [与 Go 的差异](/guide/differences)：一张总表，先看这个。
- [快速开始](/guide/getting-started)：安装、最小项目、任务脚本。
- [基础语法](/guide/syntax)：let、catch、returns、null、类型 switch（`oftype` / `typeof`）、raw block。
- [类型系统](/guide/types)：数组/切片、var/const、解构、泛型、接口、`type Name from Type` 新类型定义。
- [假 class 语法](/guide/classes)：class、servantof、realize、base、`new Type(...)` / `new Type{...}`。
- [标准库映射](/guide/stdlib)：itsmygo 和正式名称。
- [导入与构建](/guide/tooling)：import 列表、`.gengo`、`go tool`、任务脚本。
- [示例](/guide/examples)：常见写法的完整示例。
- [实践教程](/guide/tutorial/)：从 Hello World 到静态文件服务器的分章项目。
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
