# 与 Go 的差异

下面按“Go → FGO”列出主要差异。细节见对应章节。

## 用户模式

FGO 支持三种用户模式，通过项目根目录 `fgo.json`（JSON）切换：`wild` 为默认现状，`pure` 严格限制只能使用 FGO 语法和正式名称（Go 原样块只警告，class 只接受 `this`），`learner` 保留 FGO 兜底但把 Go 使用注意事项作为翻译期警告输出。详见[方言规范的“用户模式”](/spec/index)。

## 总表

| Go | FGO |
|---|---|
| `.go` | `.fgo` |
| `func` | `function`（也接受 `func`） |
| `chan` | `channel`（也接受 `chan`） |
| `:=` | `let` |
| `if err != nil` | `catch` |
| `(value, error)` | `returns ... throws` |
| `nil` | `null` |
| `[N]T` | `T[N]` |
| `[]T` | `T[]` 或 `T/[]` |
| `type Name Type` | `type Name from Type` |
| `switch v := x.(type)` | `switch oftype x` 或 `switch typeof x` |
| `&Type{...}` / 构造函数 | `new Type{...}` / `new Type(...)` |
| `var name T` | `var T name` 或 `var name: T` |
| `func f(x int)` | `function f(x: int)` 或 `function f(int x)` |
| `func f[T any]` | `function f<T: any>` |
| `Foo[T]` | `from Foo<T>` |
| `struct` + embedding + interface assertion | `class` / `servantof` / `realize` |
| 手动调用嵌入字段方法 | `base.Method()` |
| `x.(T)` | `x is T`（布尔检查） |
| `if v, ok := <-ch; ok` | `if using (v, ok = <-ch)` |
| `defer func() { ... }()` | `predict { ... }` |
| `fmt.Println` | `Format.PrintLine` |
| `strconv.Atoi` | `Text.ToInteger` |
| `strings.ToUpper` | `String.ToUpper` |
| `import "fmt"` | `import "fmt"` 或 `import { Format }` |

### 关键字

以下展示了Go和FGO使用的关键字。

| 关键字 | 所属 | 关键字 | 所属 |
|---|---|---|---|
| `break` | Go | `break` | FGO |
| `case` | Go | `case` | FGO |
| `chan` | Go | `chan` | FGO |
| `const` | Go | `const` | FGO |
| `continue` | Go | `continue` | FGO |
| `default` | Go | `default` | FGO |
| `defer` | Go | `defer` | FGO |
| `else` | Go | `else` | FGO |
| `fallthrough` | Go | `fallthrough` | FGO |
| `for` | Go | `for` | FGO |
| `func` | Go | `func` | FGO |
| `go` | Go | `go` | FGO |
| `goto` | Go | `goto` | FGO |
| `if` | Go | `if` | FGO |
| `import` | Go | `import` | FGO |
| `interface` | Go | `interface` | FGO |
| `map` | Go | `map` | FGO |
| `package` | Go | `package` | FGO |
| `range` | Go | `range` | FGO |
| `return` | Go | `return` | FGO |
| `select` | Go | `select` | FGO |
| `struct` | Go | `struct` | FGO |
| `switch` | Go | `switch` | FGO |
| `type` | Go | `type` | FGO |
| `var` | Go | `var` | FGO |
|  |  | `function` | FGO |
|  |  | `channel` | FGO |
|  |  | `let` | FGO |
|  |  | `catch` | FGO |
|  |  | `as` | FGO |
|  |  | `returns` | FGO |
|  |  | `throws` | FGO |
|  |  | `throwable` | FGO |
|  |  | `void` | FGO |
|  |  | `while` | FGO |
|  |  | `predict` | FGO |
|  |  | `null` | FGO |
|  |  | `from` | FGO |
|  |  | `using` | FGO |
|  |  | `is` | FGO |
|  |  | `class` | FGO |
|  |  | `servantof` | FGO |
|  |  | `realize` | FGO |
|  |  | `base` | FGO |
|  |  | `new` | FGO（上下文） |
|  |  | `oftype` | FGO（上下文） |
|  |  | `typeof` | FGO（上下文） |
|  |  | `async` | FGO（上下文） |
|  |  | `dispatch` | FGO（上下文） |
|  |  | `callback` | FGO（上下文） |
|  |  | `alike` | FGO（上下文） |

::: warning
“所属”表示该关键字属于哪一套源码语法。Go 关键字也属于 FGO；右侧多出的部分是 FGO 新增或上下文关键字。`function`/`func`、`channel`/`chan`、`throws`/`throwable` 都落到同一套 Go 语义；文档推荐长写或 `throws`。
:::

::: warning
`nil` 不是 Go 关键字，而是预声明标识符，所以没有放进上面的关键字表；FGO 明确禁止它，统一改用 `null`。`new` 也是 Go 的预声明内建标识符，FGO 在 `new Type(...)` / `new Type{...}` 中把它作为上下文构造语法处理。
:::

```fgo
function main() {
    var input: channel int = make(channel int)
    _ = input
}
```

`function` 与 `func`、`channel` 与 `chan` 都可用，但长写是推荐形式。

## let 和 catch

Go：

```go
value, err := strconv.Atoi("42")
if err != nil {
    panic(err)
}
```

FGO：

```fgo
let value = Text.ToInteger("42")
catch value as err {
    panic(err)
}
```

`let` 是 `:=` 的替代，`:=` 在 FGO 中是错误（`@` 原样块内除外）。`catch` 支持紧跟在声明一个或多个变量的 `let` 或重新赋值后面的绑定形式，也支持返回列表以 `error` 结尾的表达式形式；返回值可以有多个，只要最后一个是 `error`。绑定形式会把错误变量追加到左侧末尾：

```fgo
let score, name = readPair()
catch score as err {
    panic(err)
}
```

对应 Go：

```go
score, name, err := readPair()
if err != nil {
    panic(err)
}
```

只返回 `error` 时可以直接对表达式写 `catch`；有多个返回值时，前面的普通返回值会丢弃为 `_`：

```fgo
catch useFunction() as err {
    panic(err)
}

catch readPair() as err {
    panic(err)
}
```

对应 Go：

```go
if err := useFunction(); err != nil {
    panic(err)
}
```

## `??` 与三元表达式

FGO 的 `??` 是语句级语法糖，只能在独立的 `let` / 简单赋值中使用：

```fgo
let value = first() ?? fallback()
```

生成：

```go
value := first(); if value == nil { value = fallback() }
```

FGO 的三元表达式用于单变量赋值，声明时需要显式类型；已声明变量可直接再次赋值：

```fgo
var string a = isN ? "b" : "c"
var string label
label = isN ? "b" : "c"
box.Value = isN ? "b" : "c"
```

生成：

```go
var a string; if isN { a = "b" } else { a = "c" }
if isN { label = "b" } else { label = "c" }
___temp_variable_pick_teritary_1 := box.Value; if isN { ___temp_variable_pick_teritary_1 = "b" } else { ___temp_variable_pick_teritary_1 = "c" }; box.Value = ___temp_variable_pick_teritary_1
```

两者都只计算需要的分支/右侧表达式，不支持嵌套或作为任意表达式的一部分；`??` 的赋值形式可用于提前声明（含显式类型）的变量再次赋值（左侧需为可空类型）；三元支持已声明变量和 `obj.field` 简单选择器目标。`const`（即使带显式类型）不支持 `??` 和三元：Go 常量只能是 bool/数值/字符串等常量类型，不能是可空类型，也不能在 if/else 中被赋值或参与语句级降级；三元条件也没有被转译期常量求值，因此无法生成 const 初始化表达式。

## 返回值

Go：

```go
func parse(text string) (int, error)
```

FGO：

```fgo
function parse(text: string) returns int throws
```

`throws` 和 `throwable` 都接受；推荐 `throws`，更符合英语语法。

支持的写法：

```fgo
function f() throws
function f() returns (int) throws
function f() returns (int, string) throws
function f() returns void
function f() void throws
```

命名 error：

```fgo
function parse(text: string) returns (value: int) throws err {
    let parsed, parseErr = Text.ToInteger(text)
    value = parsed
    err = parseErr
    return
}
```

::: warning
命名 error 是 Go 命名结果，不会自动透传内部调用的 error。
:::

FGO 返回语句的规范化规则：

- `return value` 在 `throws err` 函数中会自动补 `, err`；未命名 error 时补 `, nil`。
- `return value, err` 显式返回 error。
- 所有多返回值透传必须写 `return from <表达式>`，例如 `return from Text.ToInteger(text)`；普通 `return` 不做隐式透传。

## null

FGO 写 `null`，生成 Go 的 `nil`：

```fgo
var value: any = null
```

`.fgo` 里出现 `nil` 会报错；`@` 原样块和独立的 `.go` 文件不受影响。

## 模板字符串

Go 没有内建模板字符串；FGO 在原始字符串前加 `$`：

```fgo
let name = "fgo"
let count = 3
Format.PrintLine($`hello ${name}: ${count}`)
```

`${变量}` 和 `${表达式}`（如 `${err.Error()}`）会转译为 `fmt.Sprint` 字符串转换；复杂表达式先写入 `___temp_string_insert_placement_序号` 临时变量。`${}` 为空、变量在当前作用域不存在或内容不合法时原样保留。详细规则见[方言规范](/spec/index)。

## 静默失败

FGO 允许单变量赋值省略已知 `(T, error)` 调用的 error：转译器用 `___temp_wild_error_序号` 接住并打印 error 到标准输出后忽略。需要显式处理错误时仍使用 `catch` 或检查 error。

## 数组和切片

```fgo
let values = int/[]{1, 2, 3}
let fallback = int[]{1, 2, 3}
let fixed = int[3]{1, 2, 3}
```

- `T[]` / `T/[]`：切片。
- `T[N]`：固定数组。
- 数组长度支持数字、常量标识符和 `...`；泛型实例化使用 `from`，不会与方括号数组混淆。

## 类型声明

Go：

```go
var name string
var count int = 1
```

FGO：

```fgo
var name: string
var count: int = 1
// 或
var string name
var int count = 1
// 共享类型
var string first, string last
var (first, last): string

var (
    count: int = 1
    name: string = "fgo"
)
```

类型只作用于紧邻的名字；`var string first, last` 不允许让 `last` 也变成 string。括号名字组只用于无初始化器；初始化用 `[a, b]: T = [...]` 解构。

冒号只绑定紧邻名字：

```fgo
var a, b: string = "a", "b"    // a 推断，b 是 string
```

函数/方法参数必须逐项显式：

```fgo
function f(first: string, last: string)
function f(string first, string last)
```

禁止：

```fgo
function f(string first, last)
```

## 解构

```fgo
let [first, second] = [10, "ten"]
const [left, right]: string = ["a", "b"]
var [x, y]: int = [1, 2]
```

顶层元组解构支持 rest 和默认值；真实数组/切片变量解构、嵌套模式、对象解构仍未完成。

## 泛型

定义使用尖括号：

```fgo
type Box<T: any> struct {
    Value: T
}

function identity<T: any>(value: T) returns (out: T) {
    out = value
    return
}
```

实例化使用 `from`：

```fgo
let same = from identity<int>(1)
let box = from Box<string>{Value: "x"}
```

嵌套泛型需要括号：

```fgo
from Box<(Box<int>)>
type Holder<T: (Box<int>)> struct{}
```

## 假 class

```fgo
type Greeter interface {
    Greet() string
}

class Go {
    Name: string
    function Greet() returns (string) {
        return "hello " + this.Name
    }
}

class Saber servantof Go realize Greeter {
    Rank: int
    function Greet() returns (string) {
        return base.Greet() + "!"
    }
}
```

- `class` 生成 struct + 方法 + 构造函数；源码用 `new Type(...)`，生成 `___ConstructorType(...)`。
- `servantof` 生成 Go 匿名字段嵌入，不是虚继承。
- `realize` 生成编译期接口断言。
- `base` 生成显式基类方法调用。
- 当前对象关键字在 `pure` 中只接受 `this`；`wild`/`learner` 也接受 `self`，`learner` 使用 `self` 时会警告。
::: warning
`servantof` 是 Go embedding，不是虚继承；没有 vtable、构造函数链和动态分派。
:::

- 详细语义见 [假 class 语法](/guide/classes)。

## 控制结构

```fgo
while (index < 3) {
    index = index + 1
}

for (let index = 0; index < 3; index++) {
}

if (index > 0) {
}
```

`while` 是 `for` 的别名；`for`、`if`、`while`、`switch` 的头部允许 `()`。

## 类型断言、using、predict

```fgo
if value is string {
}

if using (value, ok = mapping[key]) {
}

if using (recovered = recover()) {
}

predict {
    if using (recovered = recover()) {
        Format.PrintLine("recovered", recovered)
    }
}
```

::: warning
`is` 是布尔检查，不绑定断言值；`using` 的两变量形式以第二个变量为条件，一变量形式生成 `!= nil`。
:::

- `is` 是布尔检查，不绑定断言值；类型只支持简单名字、限定名、指针和后缀数组/切片，map、func、chan、struct 和泛型类型不支持。
- `using` 两变量时第二个是条件，一变量时条件是 `!= nil`。
- `predict` 生成 `defer func() { ... }()`。

## 导入

普通路径导入仍然可用：

```go
import "fmt"
```

FGO 名称导入：

```fgo
import {
    Format,
    String,
    @"strconv",
}
```

- 裸名字通过 itsmygo 解析。
- `@"path"` 是原生 Go 路径。
- 源码解析后得到原始路径，生成代码中会改写为 `<module>/fgo_std/<path>` wrapper；wrapper 在 `.gengo` 中生成，含原样块的文件还会保留原始 import。

## 标准库

| Go | FGO |
|---|---|
| `fmt.Println` | `Format.PrintLine` |
| `fmt.Sprintf` | `Format.FormatText` |
| `fmt.FormatString` | 保持 `Format.FormatString` |
| `strings.ToUpper` | `String.ToUpper` |
| `strconv.Atoi` | `Text.ToInteger` |
| `strconv.Itoa` | `Text.ToString` |
| `strconv.ParseInt` | 保持 `Text.ParseInt` |
| `os.RemoveAll` | 保持 `OS.RemoveAll` |

命名原则是语义优先；已经正式的 Go 名字不为了统一而强行改。

## 构建

- `.fgo` 不直接交给 Go 编译器，先生成 `.gengo/`。
- `.gengo` 是临时影子模块；`.fgo/docs/` 等 `.fgo` 生成物同样不应提交。`fgo init` 会把 `.gengo/` 与 `.fgo/*` 加入 `.gitignore`，但保留 `.fgo/itsmygo/`；根目录 `fgo.json` 不受影响，手工创建的项目需要自行添加这些规则。
- 可用 `fgo run/build/test`；`fgo run <任务名>` 执行 `fgo.json` 任务，`fgo run --list` 列出任务。
- 可通过 `go tool fgo` 运行，项目无需放二进制。
