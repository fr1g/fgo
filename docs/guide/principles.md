# 设计原则

FGO 不是新语言，而是 Go 的可读投影。下面这些原则用于判断一个新语法该不该加、该怎么加。

## 1. Go 语义优先

所有 sugar 都必须能直接映射到 Go：

```text
.fgo -> 预处理 -> .gengo 中的普通 Go -> Go 工具链
```

::: warning
如果某个语法需要 FGO 自己实现运行时、vtable、异常传播或类型检查器，它就不应该进入当前阶段。
:::

## 2. 可读性优先于简短

- `function` 优先于 `func`
- `channel` 优先于 `chan`
- `throws` 优先于 `throwable`
- `Format.PrintLine` 优先于 `fmt.Println`

长写别名（`func`、`chan`）和原生 `import` 仍兼容；`:=`、`nil`、旧类型顺序等 Go 声明写法会被拒绝。文档只推荐正式写法。

::: tip
别名是为了迁移和互操作，不是为了鼓励长期混用。
:::

## 3. 显式优于隐式

- 类型只作用于紧邻名字。
- 函数参数必须逐项写类型。
- 命名 error 不会自动传播。
- `base` 必须显式调用基类方法。
- 空值必须写 `null`。

::: warning
`var string a, b` 不会让 `b` 变成 string。类型只作用于 `a`；共享类型必须重复类型或使用 `var (a, b): T`。
:::

## 4. 一个概念一个主要写法

| 概念 | 推荐写法 |
|---|---|
| 泛型定义 | `<T: any>` |
| 泛型实例化 | `from Box<T>` |
| 数组 | `T[N]` |
| 切片 | `T[]` 或 `T/[]` |
| 名字组共享类型 | `var (a, b): T` |
| 解构赋值 | `var [a, b]: T = [...]` |
| 类 | `class` |
| 类构造 | `new Type(...)` / `new Type{...}` |
| 继承/嵌入 | `servantof` |
| 接口实现 | `realize` |
| 父方法调用 | `base` |

## 5. 类型绑定到紧邻名字

```fgo
var string a, string b    // 允许
var (a, b): string        // 允许
var string a, b           // 禁止
```

共享类型必须重复类型，或者用括号名字组。

## 6. 类型分组和解构是两件事

```fgo
var (a, b): string
```

圆括号表示“这些名字共享类型”，没有初始化。

```fgo
var [a, b]: string = ["x", "y"]
const [a, b]: string = ["x", "y"]
```

方括号表示“从右侧解构并赋值”。

::: warning
`var (a, b): string = [...]` 不是允许的写法；有初始化时用方括号解构。
:::

## 7. 不隐藏 Go

- `.go` 文件可共存。
- raw block 逐字节保留。
- raw block 内是原生 Go，使用原生 import。
- `import { Format as F, @"strconv" }` 可以混用 FGO 名和原生路径；正式导入项之间必须用逗号分隔，可用 `as` 指定 FGO 别名。
- 普通 import path 继续可用。

::: warning
不要直接 import `<module>/fgo_std/...`；wrapper 是生成物。
:::

## 8. 错误处理必须显式

```fgo
function parse(text: string) returns (value: int) throws err {
    ...
}
```

`throws` 只是命名/追加 error 结果：

- 不自动捕获；
- 不自动返回；
- `catch` 只是调用点语法糖；
- 命名 error 是普通 Go 命名结果。

::: warning
`throws` 不会自动透传内部调用产生的 error。
:::

需要透传另一个调用的全部返回值时显式写 `return from <表达式>`；所有多返回值透传都必须使用 `from`，普通 `return` 不做隐式透传。

## 9. 假 class 不等于继承

```fgo
class Saber servantof Go realize Greeter {
    Rank: int

    function Greet() returns (string) {
        return base.Greet() + "!"
    }
}
```

`servantof` 生成 Go embedding：

- 没有虚分派；
- 基类方法内部不会调用子类覆盖；
- 没有构造函数链、析构、访问控制。

::: warning
需要真正的多态时，使用方法接收 interface 的 Go 惯用法，不要模拟 vtable。
:::

## 10. 工具可替换、生成物可删除

- `.gengo` 是临时影子模块。
- 可用全局 `fgo`、`go tool fgo` 或项目 tool 指令。
- 任务脚本不依赖 npm。
- 当前没有 watch/HMR。

## 11. 文档、测试、限制一起变

每增加一条语法，应同时有：

- 生成规则；
- 负向诊断；
- 行号保持；
- 文档说明；
- 测试；
- 当前限制。

::: warning
文档中的限制页必须反映真实状态，不能把“尚未实现”写成“已支持”。
:::
