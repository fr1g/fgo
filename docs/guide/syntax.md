# 基础语法

## 长写关键字

```fgo
function main() {
    var input: channel int = make(channel int)
    _ = input
}
```

`function`/`func`、`channel`/`chan` 都接受。

## let

```fgo
let name = "fgo"
let value, ok = mapping[key]
let _ = sideEffect()
```

- `let` 替代 `:=`。
- `:=` 在 FGO 中是错误。
- 包级作用域不能使用 `let`。
- 简单 `let` 不支持类型签名；需要类型时使用 `var`/`const` 或解构模式。

## catch

```fgo
let value = Text.ToInteger("42")
catch value as err {
    panic(err)
}
```

生成：

```go
value, err := fgo_strconv.ToInteger("42")
if err != nil {
    panic(err)
}
```

已有变量重新赋值后也可以接 `catch`：

```fgo
value = readValue()
catch value as err {
    panic(err)
}
```

生成：

```go
var ___temp_err error
value, ___temp_err = readValue()
if err := ___temp_err; err != nil {
    panic(err)
}
```

错误变量 `err` 只在 catch 块内可见，因此外层仍可自由声明自己的 `err` 变量；隐藏临时变量按 `___temp_err`、`___temp_err_2`… 分配，不会冲突。

返回值可以有多个，只要最后一个返回值是 `error`，就可以在 `let` 或赋值后接 `catch`：

```fgo
let score, name = readPair()
catch score as pairErr {
    panic(pairErr)
}
```

生成：

```go
score, name, pairErr := readPair()
if pairErr != nil {
    panic(pairErr)
}
```

也可以直接对调用写 `catch`，不需要 `let`；表达式返回多少个值都行，只要最后一个是 `error`，普通返回值会用 `_` 丢弃：

```fgo
catch useFunction() as err {
    panic(err)
}

catch readPair() as pairErr {
    panic(pairErr)
}
```

生成：

```go
if err := useFunction(); err != nil {
    panic(err)
}

if _, _, pairErr := readPair(); pairErr != nil {
    panic(pairErr)
}
```

限制：

- 绑定形式 `catch value as err { ... }` 支持紧随一个或多个变量的 `let` 或重新赋值；绑定名必须与前一语句左侧的某个变量名一致，右侧返回列表的最后一项必须是 `error`。`let` 形式把错误变量追加到左侧末尾，错误变量在当前作用域可见；重新赋值形式通过隐藏临时变量 `___temp_err` 追加到左侧末尾，并用 `if err := ___temp_err; err != nil` 生成，错误变量仅作用于 catch 块，不会占用外层 `err` 名称，也不会遮蔽外层变量。
- 表达式形式 `catch <表达式> as <错误名> { ... }` 用于返回列表以 `error` 结尾的方法/函数调用；只有一个 `error` 结果时生成 `if <错误名> := <表达式>; <错误名> != nil { ... }`，有多个结果时为普通返回值补 `_`；错误变量作用域限于 catch 块，表达式不能为空。
- 头必须一行。
- 错误变量不能是 `_`，也不能与前一语句左侧的任一变量同名。

## Format.ReadLine

`Format.ReadLine` 类似 JS 的 `prompt()`，用于读取标准输入的一整行：

```fgo
let input = Format.ReadLine("Please input your Code: ")
catch input as inputError {
    Format.PrintLine("input error:", inputError)
}
Format.PrintLine($`You typed: ${input}`)
```

- 可选参数为一个字符串提示，输出到标准输出且不自动换行。
- 每次读取一行，去掉行尾 `\n` 和 `\r`。
- 返回 `(string, error)`；EOF 且没有读到内容时返回空字符串和 error，EOF 前的部分内容按成功返回。
- 内部维护持久 Reader，连续调用不会丢失缓冲输入。
- 三种用户模式都可用，不需要手动创建 `bufio.Scanner` 或 `bufio.Reader`。

## 静默失败（单变量赋值自动捕获 error）

单变量赋值或 `let` 声明右侧是已确认返回 `(T, error)` 的函数调用时，可以省略 error 捕获；转译器会生成 `___temp_wild_error_序号` 临时变量接住 error，非 nil 时用标准输出（`Format.PrintLine`）打印后忽略：

```fgo
var string value
value = read()
```

生成：

```go
var ___temp_wild_error_1 error; value, ___temp_wild_error_1 = read(); if ___temp_wild_error_1 != nil { fgo_fmt.PrintLine(___temp_wild_error_1) }
```

- 只处理 `x = call()` / `let x = call()` 形式的单变量赋值，并且调用返回 `(T, error)`；第一返回值仍按普通赋值检查类型。
- `Format.CollectTextParsed` 返回 `(int, error)`，赋给 string 会类型不匹配，应使用正确的读取 API。
- 表达式语句、多变量赋值和只有 error 一个结果的函数不会自动套用此规则。

## out 地址传参

只在函数调用参数位置使用 `out` 表示传入地址：

```fgo
var int n
var string text
let count, err = Format.CollectTextParsed("42 hello", out n, out text)
```

生成：

```go
count, err := fgo_fmt.CollectTextParsed("42 hello", &n, &text)
```

- `out` 只能作为函数调用参数开头，不能用于 `let p = out n` 等非调用位置，也不能单独作为普通变量使用。
- `out` 后目标必须以标识符开头，支持 `out n`、`out obj.Field`、`out values[0]` 等地址表达式；是否可取地址由 Go 编译器检查。
- `out` 不改变函数返回值，例如 `Format.CollectTextParsed` 仍返回 `(成功项数, error)`。
- 三种用户模式都支持 `out`；`learner` 模式会额外警告 Go 中需要显式写 `&`。

## `??`

`??` 是语句级空值合并语法，只能在 `let` 声明或简单变量赋值中使用：

```fgo
let value = first() ?? fallback()
value = third() ?? fourth()
```

生成：

```go
value := first(); if value == nil { value = fallback() }
value = third(); if value == nil { value = fourth() }
```

- 左侧只求值一次，左侧为 `null` 时才求值右侧，保持短路语义。
- 左侧必须是可空类型；类型由左侧推断。
- 只支持独立单行的 `let name = a ?? b` / `name = a ?? b`；后者可以用于已提前声明的变量再次赋值。
- 不支持 `var`/`const` 声明（即使 `const` 带显式类型也不支持）、`return`、函数参数、条件、嵌套表达式或一条语句内多次 `??`。

## 三元表达式

FGO 的三元表达式用于单变量赋值。声明时必须显式写类型；变量提前声明后，再次赋值可以直接写变量名：

```fgo
var string a = isN ? "b" : "c"
var count: int = flag ? compute() : 0
var string label
label = isN ? "b" : "c"

let box = Box{}
box.Value = isN ? "b" : "c"
```

生成：

```go
var a string; if isN { a = "b" } else { a = "c" }
var count int; if flag { count = compute() } else { count = 0 }
if isN { label = "b" } else { label = "c" }
___temp_variable_pick_teritary_1 := box.Value; if isN { ___temp_variable_pick_teritary_1 = "b" } else { ___temp_variable_pick_teritary_1 = "c" }; box.Value = ___temp_variable_pick_teritary_1
```

- 声明形式：`var <类型> <变量> = <条件> ? <值> : <值>` 或 `var <变量>: <类型> = ...`，转译期捕获四部分：布尔条件、值类型、true 分支、false 分支。
- 赋值形式：`变量 = <条件> ? <true值> : <false值>`，左侧可以是单个已声明的变量名或 `obj.field` 形式的简单选择器链；类型由之前的声明或目标字段决定。
- 选择器目标生成 `___temp_variable_pick_teritary_序号` 临时变量：先把目标当前值写入临时变量以推断类型，再在 if/else 中写入分支值，最后写回目标。
- 条件先求值，只计算被选中的分支，保持短路语义。
- 不支持嵌套三元、`let`/`const` 声明形式（`const` 即使带显式类型也不支持）、索引/函数调用返回值接收者/空白标识符左值，或放进函数参数、`return`、`if` 条件等表达式位置。
- 必须独立占一行，`?` 和 `:` 前后的表达式不能为空。

### 为什么 `const` 声明不能使用 `??` 和三元表达式

即使写成带显式类型的 `const`，这两种语法也不能用于 `const` 声明，原因不是“没写类型”，而是 Go 常量本身的语义限制：

1. `??` 需要判断左侧是否为 `nil` 并据此选择右侧值。Go 常量只能是布尔、数值、字符串以及由它们派生的常量类型，不能是指针、slice、map、interface、channel 或 func，也不能取 `nil`；对常量做空值合并没有合法语义。并且 `??` 会转成 `x := a; if x == nil { x = b }` 这样的语句级赋值，而 `const` 声明必须是代码编译期就能求值的常量表达式，声明后也不能再次赋值。
2. 三元表达式在 Go 中没有对应表达式，FGO 会把它降级为 `if 条件 { 目标 = true值 } else { 目标 = false值 }` 的语句赋值。`const` 不能在 `if/else` 中被赋值，其初始化器也只能是常量表达式；即使条件是编译期常量，当前转译流程也不做常量求值，只会按语法降级成控制流语句，因此无法放进 `const` 声明。
3. 显式类型在 `var` 三元声明中的作用是告诉转译器临时变量的类型并生成可赋值的 `var`；`const` 即使写了显式类型，仍然是只读的编译期常量，不会因此获得存储位置或赋值能力。

需要 `??` 或三元时请使用 `var` / `let` 变量；需要编译期常量时，请直接使用 Go 支持的常量表达式或显式分支前的 `var` 计算后再使用。

## returns / throws

`throws` 与 `throwable` 等价；推荐 `throws`。

```fgo
function parse(text: string) returns (value: int) throws err {
    let parsed, parseErr = Text.ToInteger(text)
    value = parsed
    err = parseErr
    return
}
```

- `throws` 追加 error 结果。
- `throws err` 命名 error。
- 使用 `throws` / `throwable` 的函数中，`return` 省略末尾 error 值时会自动补返回值：命名 error（如 `throws err`）补 `err`，例如 `return value` 生成 `return value, err`、`return a, b` 生成 `return a, b, err`；未命名 error 时补 `nil`。命名 error 若从未赋值，其值自然是 `nil`。转译期只改写该 `return` 语句。
- 显式返回 error 时写完整返回值，例如 `return value, err` 或 `return value, null`；已包含 error 的 `return` 与裸 `return` 保持不变。
- 所有多返回值透传统一必须写 `return from <表达式>`，例如 `return from Text.ToInteger(text)`；转译期去掉 `from`，不会自动补 error 值。普通 `return` 不承担隐式透传。
- `void` 表示无结果。
- 普通返回值未命名而 error 命名时，按顺序生成 `___anonymous_return_value_1`、`___anonymous_return_value_2` 等命名结果，例如 `returns (string) throws ex` 生成 `(___anonymous_return_value_1 string, ex error)`。
::: warning
`throws` / `throwable` 只改变签名，不会自动捕获或传播内部调用错误。
:::

- 命名 error 不会自动传播内部错误。
- 使用命名 error（如 `throws err`）的函数，如果函数体末尾可能没有 `return`，转译期会在右花括号前自动补一个裸 `return`；已有末尾 `return` 不会重复补，未命名 error 的 `throws` 不自动补。

## 模板字符串 `` $`...` ``

FGO 的模板字符串以 `$` 加反引号开始，正常情况下去掉 `$` 后就是 Go 原始字符串，但会把 `${变量}` 替换为变量值：

```fgo
let name = "fgo"
let count = 42
Format.PrintLine($`Hello ${name}, count=${count}`)
```

- 插值变量会经过 `fmt.Sprint`（FGO 中的 `Format.FormatValue`）转换为字符串，因此 int、bool、error 等类型也可以直接插入。
- 简单变量直接替换；方法调用或其他简单表达式（如 `${err.Error()}`）要求引用的变量都在当前词法作用域已声明，并先写入 `___temp_string_insert_placement_序号` 临时变量后再拼接。
- 只替换 `${}` 内为简单变量或合法表达式且引用的变量在当前作用域可见的内容（参数、receiver、命名返回值、局部变量、包级变量/常量等）。
- 在 class 方法内，`${this.Name}` 里的 `this` 指向当前对象；`wild`/`learner` 也识别 `${self.Name}`，`learner` 会警告，`pure` 中写 `self` 会报错。
- `${}` 为空、变量未声明、内容含首尾空白（如 `${ name }`）或不是合法简单变量/表达式（如 `${1}`、含函数字面量、含未声明变量）时，原样保留 `${...}`。
- `$` 后必须是反引号；`@` 原样块、普通字符串和注释中的 `$` 不受影响。
- 支持多行模板，保留原有换行和行号。

## null

```fgo
var value: any = null
if value == null {
}
```

FGO 使用 `null`，生成 Go 的 `nil`；`nil` 在 `.fgo` 中报错。

## @ 原样块

````fgo
@`
func helper(value string) string {
    return value + "!"
}
`@
````

::: warning
原样块内是原始 Go，不参与 FGO 的类型、关键字和 import 改写；不能在里面使用 FGO 的 `throws`、`class` 等语法。
:::

原样块逐字节保留：

- 可以使用 `:=`、`func`、`nil`。
- 不受 FGO 名称映射影响。
- 如果需要标准库，文件会同时保留原版 import。

## while 和括号头

```fgo
while (index < 3) {
    index = index + 1
}

for (let index = 0; index < 3; index++) {
}

if (index > 0) {
}

switch (index) {
case 0:
}
```

## 类型 switch 头

类型 switch 可以用 `oftype` / `typeof` 简写头部：

```fgo
switch oftype msg {
case TickMessage:
    Format.PrintLine("tick", msg)
}

switch typeof msg {
case string:
    Format.PrintLine("text", msg)
}
```

生成：

```go
switch msg := msg.(type) {
case TickMessage:
    Format.PrintLine("tick", msg)
}

switch msg.(type) {
case string:
    Format.PrintLine("text", msg)
}
```

- `switch oftype name { ... }` 生成 `switch name := name.(type) { ... }`，判断并把每个 case 的 `name` 绑定为对应具体类型。
- `switch typeof name { ... }` 生成 `switch name.(type) { ... }`，只判断类型，不绑定新变量；case 内仍使用外层的 `name`。
- `oftype` / `typeof` 是 `switch` 头部的上下文关键字，只在 `switch` 后识别；也接受括号写法 `switch (oftype name) { ... }` 和 `switch (typeof name) { ... }`。
- `name.(type)` 只能出现在类型 switch 头部；Go 不允许把它当作普通表达式单独返回类型，需要运行时类型对象时应使用 `reflect.TypeOf` 等写法。

## dispatch

在语句开头用 `dispatch` 启动并发调用或代码块：

```fgo
dispatch work()

dispatch {
    work()
}
```

分别生成：

```go
go work()

go func() {
    work()
}()
```

`dispatch` 只在语句起始位置作为关键字处理，表达式或变量名中的 `dispatch` 不受影响。

## async function 与 callback

异步函数在函数名前写 `async`，用 `callback(type...) name` 声明回调参数：

```fgo
async function load(name: string, callback(string, error) done) {
    dispatch {
        done("loaded " + name, null)
    }
}
```

会生成接收普通 Go 函数类型的函数：

```go
func load(name string, done func(string, error)) {
    go func() {
        done("loaded "+name, nil)
    }()
}
```

规则：

- `callback(type...) name` 生成参数 `name func(type...)`；回调参数类型可以使用 FGO 的 `int/[]` 等写法。
- 函数体里有一个或多个 `dispatch { ... }` 时，每个 `dispatch` 块各自生成一个 `go func`，不再额外包装整个函数体。
- 函数体里没有任何 `dispatch { ... }` 时，整个函数体包装为一个 `go func() { ... }()`。
- 异步函数不能声明 `returns` / `throws`；结果和错误应通过 `callback` 参数传回调用方。普通函数原有的签名和错误处理不受影响。

## is

```fgo
if value is string {
}

if values is int/[] {
}
```

`is` 生成布尔类型检查，不绑定断言值；需要取值时写 `v, ok := x.(T)`。当前 `is` 只支持简单名字、限定名、指针和后缀数组/切片类型，map、func、chan、struct 和泛型类型会报错。

## using

```fgo
if using (value, ok = <- ch) {
}

if using (value, ok = mapping[key]) {
}

if using (err = doSomething()) {
}
```

- 两变量：第二个变量是条件。
- 一变量：生成 `name != nil`。
- 只支持 if 头部。

## predict

```fgo
predict {
    if using (recovered = recover()) {
        Format.PrintLine("recovered", recovered)
    }
}
```

生成：

```fgo
defer func() {
    if recovered := recover(); recovered != nil {
        Format.PrintLine("recovered", recovered)
    }
}()
```

`predict` 没有参数和返回值。
