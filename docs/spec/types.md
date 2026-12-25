# FGO 类型与变量声明

本文描述当前已经落地的类型声明规则。类型语法仍在收敛中，未完成的部分见文末。

## 1. 数组和切片

FGO 使用后缀类型：

```text
T/[]   -> []T      // 显式切片
T[]    -> []T      // 回退切片
T[N]   -> [N]T     // 固定长度数组
```

示例：

```fgo
let values = int/[]{1, 2, 3}
let fixed = int[3]{1, 2, 3}
var items: string/[] = string/[]{"a", "b"}
```

- `T[]` 和 `T/[]` 都表示切片。
- `T[N]` 表示数组。
- 数组长度支持整数字面量、常量标识符和 `...`。泛型实例化使用 `from`，不会和数组方括号混淆。
- 泛型实例化必须写 `from Foo<Bar>`；`Foo[Bar]` 是数组。
- 旧 `[]T`、`[N]T` 在已经接入类型解析的位置会报错；raw block 和 `.go` 文件不受影响。

## 2. `var` / `const`

支持 type-first 和 colon：

```fgo
var int count
var count: int
var string first
var string last
var (first, last): string
var first: string, last: string
var a: int, b: string
```

冒号只绑定紧邻的名字：

```fgo
var a, b: string = "a", "b"    // a 推断，b 是 string
```

如果想给多个名字同一个类型：

```fgo
var string a, string b
// 或
var (a, b): string
```

规则：

::: warning
`var string a, b` 是错误写法。类型只作用于紧邻的名字；`b` 不会继承 `string`。
:::

- 同一行不能混用 type-first 和 colon。
::: warning
括号名字组只用于没有初始化器的共享类型；有初始化器时必须使用方括号解构。圆括号表示“共享类型”，方括号表示“解构赋值”。
:::

- 括号名字组只用于**没有初始化器**的共享类型声明：
  ```fgo
  var (a, b): string
  ```
  有初始化器时使用方括号解构：
  ```go
  var [a, b]: string = ["x", "y"]
  ```
  原因：圆括号只表达“这几个名字共享同一个类型”，方括号表达“从右边解构/赋值”。两者语义不同，不混用。
- `var` 没有类型且没有初始化器的名字报错。
- `const` 必须有初始化器。
- 支持分组声明和多行单条声明。

### 2.1 分组声明

```fgo
var (
    count: int = 1
    name: string = "fgo"
)

const (
    A: int = iota
    B
    C
)
```

分组内部每个 spec 使用与单条声明相同的规则；`const` 组的 bare name 保留 Go 的继承语义。

### 2.2 多行单条声明

```fgo
var value: int =
    42
```

多行声明会保持源码行数。

## 3. 解构声明

`let` / `var` / `const` 支持等号左侧的顶层 `[a, b]` 模式：

```fgo
let [first, second] = [10, "ten"]
let [count, label: string] = [20, "twenty"]
var [x, y]: int = [1, 2]
const [left, right]: string = ["a", "b"]
```

规则：

- 只有赋值语句等号左侧存在顶层 `[a, b]` 时，这一行等号两侧的顶层 `[...]` 都按绑定处理。
- 其他位置的 `[...]` 是数组字面量。
- 解构行中嵌套在元素内部的 `[...]` 仍然是数组或类型。
- 模式类型：
  - `[a, b]`：全部推断。
  - `[a, b: T]`：只有 `b` 显式类型。
  - `[a: T, b: U]`：逐项类型。
  - `[a, b]: T`：整个模式共享类型。
- 模式必须在一行内。
- rest 和默认值只在右侧是顶层元组列表时可用：
  ```fgo
  let [a, b = 2] = [1]
  let [head, ...tail] = [1, 2, 3]
  let [first, ...rest: int/[]] = [4, 5, 6]
  ```
  - 缺失元素且没有默认值时使用 `null`（生成 Go 的 `nil`）。
  - rest 只支持最后一个元素；无类型 rest 生成 `[]any`。
  - rest 不能同时使用共享类型；`const` rest 不支持。
  - 右侧是单个多返回值表达式时，不能使用 rest 或默认值（例如 `let [a, ...rest] = pair()` 会报错）。
- 右侧是顶层元组列表时，`let` / `var` / `const` 分别生成短声明、`var` 声明和常量声明；右侧是单个多返回值表达式时，`let` / `var` 按多返回值赋值处理，`const` 不支持。带类型的模式会先声明有类型的名字，再完成绑定；例如 `let [a: int, b] = pair()` 会生成 `var a int; a, b := pair()`。
- 暂不支持真实数组/切片变量解构、嵌套模式、对象解构。

## 4. 泛型

泛型定义使用尖括号：

```fgo
type Box<T: any> struct {
    Value: T
}

function identity<T: any>(value: T) returns (out: T) {
    out = value
    return
}
```

- 类型参数列表使用 `<...>`。
- 每个类型参数逐项写约束：`<T: any, U: comparable>` 或 `<any T, comparable U>`。
- 禁止 `<T, U any>` 共享约束。
- 禁止用 `[...]` 定义泛型参数。

嵌套泛型需要一层圆括号，避免 `>>` 被当作位移运算：

```fgo
type Holder<T: (Box<int>)> struct {
    Value: T
}

let outer = from Box<(Box<int>)>{Value: inner}
```

不允许：

```fgo
type Holder<T: Box<int>> struct{}    // 报错
let outer = from Box<Box<int>>{}     // 报错
```

泛型实例化使用 `from` 前缀：

```fgo
let same = from identity<int>(value)
let box = from Box<string>{Value: "x"}
var value: from Box<int>
```

生成 Go：

```go
identity[int](value)
Box[string]{Value: "x"}
Box[int]
```

- `from` 后可以跟泛型实例化；`type Name from Type` 也表示新类型定义，详见第 8 节。
- `from` 是保留前缀，不能作为变量名、字段名或选择器；表达式中非泛型的 `from Foo` 不会被改写，会在 Go 编译阶段报错。
- 类型参数和返回值中的类型参数使用 `Foo<T>`。
- 数组仍使用后缀 `T[N]`；泛型实例化不再使用 `Foo[T]`。

## 5. `null`

FGO 使用 `null`，Go 生成代码使用 `nil`：

```fgo
var value: any = null
if value == null {
}
```

- `null` 会转译为 Go 的 `nil`。
- `.fgo` 中出现 `nil` 会报错。
- raw block 和独立 `.go` 文件不受影响。

## 6. 函数和方法

函数/方法定义的参数和结果必须逐项显式类型：

```fgo
function parse(text: string, base: int) returns (value: int) throws err
function parse(string text, int base) returns (int value) throws err
```

禁止共享类型名字列表：

```fgo
function f(string first, last)    // 禁止
```

规则：

- 同一个参数/结果列表内建议保持一致：全部 type-first 或全部 colon。实现按项解析，混用不会报错，但结果列表混用可能被 Go 重新解释为命名结果，应避免。
- 每个参数/结果都必须显式带类型。
- receiver 按单个声明处理；FGO 写法是 `func (t: *T) M()` 或 `func (*T) M()`，原生 `func (t *T) M()` 会报错。
- 函数字面量、函数类型沿用相同规则。
- 结构体字段必须逐项重复类型；共享类型只适用于 `var` / `const` 的 `(a, b): T` 或 `[a, b]: T`。
- 接口方法参数/结果遵循同样规则，但接口方法签名不支持 `returns` / `throws`，需要写原生 Go 结果类型。

## 7. 结构体字段

```fgo
type Person struct {
    Name: string
    Age:  int
}

type Pair struct {
    First:  string
    Second: string
}
```

也支持 type-first，但类型只作用于紧邻的名字：

```fgo
type Pair struct {
    string First
    string Second
}
```

::: warning
结构体字段也遵守“类型只绑定紧邻名字”：`string First, Second` 不允许，必须重复类型或每个字段单独写。
:::

旧 `Name string` 写法和 `string First, Second` 共享类型写法都会报错。

## 8. 类型定义

FGO 使用 `from` 定义基于已有类型的新类型：

```fgo
type TickMessage from Time.Time
```

生成：

```go
type TickMessage time.Time
```

- `type Name from Type` 生成 Go 的 `type Name Type`，定义的是新类型；它和 `Type` 不同，不继承 `Type` 的方法，赋值时需要显式转换，例如 `TickMessage(value)`。
- `type Name = Type` 仍然表示 Go 类型别名，`Name` 和 `Type` 是同一个类型。
- `from` 后的类型继续使用 FGO 类型语法，例如 `Time.Time`、`int/[]`、`Box<int>`。
- 支持单条类型定义和 `type ( ... )` 分组，分组中每条定义单独写 `from`。

## 9. `returns` / `throws`

`throws` 与 `throwable` 等价；推荐使用 `throws`。

类型位置的新顺序同样适用于 `returns` 结果：

```fgo
function parse(text: string) returns (value: int) throws err {
    let parsed, parseErr = Text.ToInteger(text)
    value = parsed
    err = parseErr
    return
}
```

- `returns (value: int)` 生成 Go 命名结果 `value int`。
- `throws err` 在末尾追加 `err error`。
- 命名 error 仍是普通 Go 命名结果，不会自动透传内部调用的 error。
- `throws` 函数中 `return` 省略 error 时会自动补命名 error（未命名 error 时补 `nil`）；所有多返回值透传统一必须使用 `return from <表达式>`。

## 10. 当前限制

以下部分还没有完全接入统一类型语法：

- `func` / `struct` / `interface` 类型表达式作为 `var` / `const` 注解，或作为函数/方法参数、结构体字段的类型。`type F func(...)` 和 `returns func() int` 不受此限制。
- type-first 的未知自定义类型依赖已知类型名；跨文件、class、泛型参数、点导入类型建议使用 `name: Type`。
- 不同显式类型的多返回值 `var` 声明。
- 旧 `[]T` / `[N]T` 在普通表达式中的统一报错。
- 真实数组/切片变量解构。
- 顶层元组已支持 rest 和默认值；不支持嵌套解构和对象解构。
- 假 class 见 [假 class 语法](/guide/classes)。
- 分组 `var` / `const`、多行单条声明、无初始化器括号名字组已支持。
