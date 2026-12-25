# 类型系统

## 数组和切片

```text
T/[]   -> []T
T[]    -> []T
T[N]   -> [N]T
```

```fgo
let values = int/[]{1, 2, 3}
let fixed = int[3]{1, 2, 3}
var items: string/[] = string/[]{"a", "b"}
```

- `T[]` 和 `T/[]` 都是切片，`/` 是显式标记。
- `T[N]` 是固定数组。
- 数组长度支持整数字面量、常量标识符（如 `int[Size]`）和 `...`。
- 旧 `[]T`/`[N]T` 在已接入类型解析的位置报错；表达式位置仍可能接受，见限制页。

## var / const

```fgo
var total: int = 1
var int count = 2
const answer: int = 42

var first: string, last: string = "a", "b"
var int x, int y = 3, 4
```

- type-first 与 colon 不能在同一行混用。
- 冒号只绑定紧邻名字：
  ```fgo
  var a, b: string = "a", "b"
  // a 推断，b 是 string
  ```
::: warning
`var string a, b` 不会让 `b` 变成 string。共享类型必须重复类型或使用 `var (a, b): string`。
:::

- 类型只作用于紧邻的名字：
  ```go
  var string a, string b
  var (a, b): string
  ```
- `var string a, b` 是错误写法；b 不会继承 string。
- 括号名字组只用于无初始化器；初始化用 `[a, b]: T = [...]`。
- 支持分组声明和多行单条声明：
  ```fgo
  var (
      first: int = 1
      second: string = "two"
  )

  var value: int =
      42
  ```
- 没有类型且没有初始化器的名字报错。

## 解构

```fgo
let [first, second] = [10, "ten"]
let [count, label: string] = [20, "twenty"]
var [x, y]: int = [1, 2]
const [left, right]: string = ["a", "b"]
```

规则：

- 等号左侧顶层 `[a, b]` 是绑定模式。
- 同一行等号两侧的顶层 `[...]` 都是绑定。
- 其他位置的 `[...]` 是数组字面量。
- `[a, b]: T` 整体类型。
- `[a, b: T]` 只有 b 显式类型。
- `[a: T, b: U]` 逐项类型。
- 支持元组的 rest 和默认值：
  ```fgo
  let [a, b = 2] = [1]
  let [head, ...tail] = [1, 2, 3]
  ```
- 当前限制：真实数组/切片变量解构、嵌套模式、对象解构未完成。

## 函数和方法

```fgo
function parse(text: string, base: int) returns (value: int) throws err
function parse(string text, int base) returns (int value) throws err
```

- 参数/结果逐项显式类型。
- 不允许 `Type first, last`。
- 同一个参数/结果列表内建议保持一致；实现按项解析，混用不会报错，但结果列表混用可能被 Go 重新解释为命名结果。
- receiver 按单个声明处理，写成 `func (t: *T) M()` 或 `func (*T) M()`；原生 `func (t *T) M()` 会报错。
- 函数字面量、函数类型同样处理。

## 结构体字段

```fgo
type Person struct {
    Name: string
    Age:  int
}
```

也支持 type-first：

::: warning
结构体字段同样遵守类型紧邻名字；`string First, Second` 不允许。
:::

```fgo
type Pair struct {
    string First
    string Second
}
```

旧 `Name string` 字段写法报错。

## 指针类型

`*T` 表示“指向 `T` 类型值的指针”。`var room: Room` 保存一个房间值本身；`var roomPointer: *Room = &room` 保存房间所在的内存地址。`&room` 是取地址，读作“room 的指针”。

```fgo
type Counter struct {
    Value: int
}

function bump(counter: *Counter) {
    counter.Value = counter.Value + 1
}

function main() {
    let counter = Counter{Value: 0}
    bump(&counter)
    let pointer = &counter
    pointer.Value = pointer.Value + 1
}
```

- `bump` 的参数类型是 `*Counter`，调用时传 `&counter`；函数内部通过指针修改原来的 `counter`，而不是修改一份副本。
- `pointer.Value` 会自动解引用到 `counter.Value`，不需要额外写解引用符号。
- 传递 `Counter` 值而不是 `*Counter` 时，函数拿到的是结构体副本；修改字段不会影响调用方。
- 指针变量可以是 `null`；使用前要确保它指向有效对象。Go 也把指针类型用于 receiver 和库返回值，例如 `function (room: *Room) ...`、`BufferIO.NewScanner` 返回的 `*BufferIO.Scanner` 以及 `*HTTP.Request`。
- 方法使用指针 receiver（如 `function (room: *Room)`）时，方法内的改动会作用在原对象上；`class` 生成的方法默认也是指针 receiver。

## 接口方法

```fgo
type Reader interface {
    Read(data: byte/[]) (count: int, err: error)
    Close() error
}
```

接口方法参数/结果遵循函数规则，但接口方法签名不支持 `returns` / `throws`，需要写原生 Go 结果类型（如上面的 `(...)` 和 `Close() error`）。
## 泛型

定义：

```fgo
type Box<T: any> struct {
    Value: T
}

function identity<T: any>(value: T) returns (out: T) {
    out = value
    return
}
```

- 定义使用 `<...>`。
- 逐项写约束：`<T: any, U: comparable>` 或 `<any T, comparable U>`。
- 禁止 `<T, U any>`。
- 禁止 `[...]` 定义泛型参数。

实例化：

```fgo
let same = from identity<int>(value)
let box = from Box<string>{Value: "x"}
var value: from Box<int>
```

嵌套：

```fgo
from Box<(Box<int>)>
type Holder<T: (Box<int>)> struct{}
```

无括号 `>>` 会报错，提示加括号。

### `alike` 类型集合

Go 类型约束里的 `~T` 在 FGO 中写成 `alike T`，并可使用后缀数组写法：

```fgo
type Number interface {
    alike int | alike float64
}

type Slice interface {
    alike int/[] | alike string/[]
}
```

生成：

```go
type Number interface {
    ~int | ~float64
}

type Slice interface {
    ~[]int | ~[]string
}
```

`alike` 也可以直接用在泛型参数约束中，例如 `<T: alike int | alike string>`；原来的 `~` 写法继续兼容。

### `callback` 函数类型

在参数和类型位置可以用 `callback(type...)` 表示 Go 的 `func(type...)`：

```fgo
function register(callback(string, int) done) {
    _ = done
}
```

生成 `func register(done func(string, int))`。它最常用于 `async function` 的签名，也可以单独作为函数类型使用。

### 类型定义

`type Name from Type` 用于基于已有类型定义新类型：

```fgo
type TickMessage from Time.Time
```

生成：

```go
type TickMessage time.Time
```

`TickMessage` 是新类型，和 `Time.Time` 不是同一个类型：不会继承 `Time.Time` 的方法，构造或赋值时需要写 `TickMessage(value)`；如果要完全替代 `Time.Time`，使用类型别名 `type TickMessage = Time.Time`。

`from` 后的类型仍使用 FGO 类型写法，例如 `int/[]` 或 `Box<int>`。`type ( ... )` 分组中也可以逐条使用 `from`。

`from` 是保留前缀，不能作为变量名、字段名或选择器。

## returns

```fgo
function parse(text: string) returns (
    value: int,
) throws
```

多行结果列表逐项规范化，保持行数。正常返回值与 `throws` 追加的 error 是两组结果，不要把 error 同时写在普通返回值和 `throws` 里。

## null

FGO 使用 `null`，生成 Go 的 `nil`。
