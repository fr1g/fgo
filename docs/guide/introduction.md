# 介绍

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

## 它解决什么

FGO 主要改三类问题：

1. 标准库名称不够正式、缩写多。
   - `fmt.Println` → `Format.PrintLine`
   - `strconv.Atoi` → `Text.ToInteger`
   - `strings.ToUpper` 保持 `String.ToUpper`
2. Go 声明读起来偏符号化。
   - `:=` → `let`
   - 类型后置、`type name`/`name: type`
   - `[N]T` / `[]T` → `T[N]` / `T[]` / `T/[]`
3. 常见错误处理和控制结构啰嗦。
   - `if err != nil` → `catch`
   - `(value, error)` → `returns ... throws`
   - `if v, ok := <-ch; ok` → `if using (v, ok = <-ch)`
   - `defer func() { ... }()` → `predict { ... }`

## 文档地图

- [设计原则](/guide/principles)：FGO 的判断标准。
- [与 Go 的差异](/guide/differences)：一张总表，先看这个。
- [基础语法](/guide/syntax)：let、catch、returns、null、raw block。
- [类型系统](/guide/types)：数组/切片、var/const、解构、泛型、接口。
- [标准库映射](/guide/stdlib)：itsmygo 和正式名称。
- [导入与构建](/guide/tooling)：import 列表、`.gengo`、`go tool`、任务脚本。
- [当前限制](/guide/limitations)：尚未完成的语法。

完整规范在 [FGO 方言规范](/FGO) 和 [类型与变量声明](/TYPES)。
