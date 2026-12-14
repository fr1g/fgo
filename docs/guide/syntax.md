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

函数只返回 `error` 时，可以直接对调用写 `catch`，不需要 `let`：

```fgo
catch useFunction() as err {
    panic(err)
}
```

生成：

```go
if err := useFunction(); err != nil {
    panic(err)
}
```

限制：

- 绑定形式 `catch value as err { ... }` 只支持紧随单变量 `let`，绑定名必须与 `let` 变量一致，假定右侧返回 `(value, error)`。
- 表达式形式 `catch <表达式> as <错误名> { ... }` 用于只返回 `error` 的方法/函数调用，生成 `if <错误名> := <表达式>; <错误名> != nil { ... }`；错误变量作用域限于 catch 块，表达式不能为空。
- 头必须一行。
- 错误变量不能是 `_`，也不能与绑定变量同名。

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
- 只支持独立单行的 `let name = a ?? b` / `name = a ?? b`。
- 不支持 `var` 声明、`return`、函数参数、条件、嵌套表达式或一条语句内多次 `??`。

## 三元表达式

FGO 的三元表达式需要显式类型，并且只能作为独立的单行 `var` 声明初始化器：

```fgo
var string a = isN ? "b" : "c"
var count: int = flag ? compute() : 0
```

生成：

```go
var a string; if isN { a = "b" } else { a = "c" }
var count int; if flag { count = compute() } else { count = 0 }
```

- 转译期捕获四部分：布尔条件、值类型、true 分支、false 分支。
- 支持 `var <类型> <变量> = <条件> ? <值> : <值>` 和 `var <变量>: <类型> = ...`。
- 条件先求值，只计算被选中的分支，保持短路语义。
- 不支持嵌套三元、`let`/`const` 声明、已有变量赋值，或放进函数参数、`return`、`if` 条件等表达式位置。
- 必须独立占一行，`?` 和 `:` 前后的表达式不能为空。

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
- 使用 `throws` / `throwable` 的函数中，`return` 省略末尾 error 值时会自动补 `nil`：`return value` 生成 `return value, nil`，`return a, b` 生成 `return a, b, nil`；转译期只改写该 `return` 语句。
- 显式返回 error 时写完整返回值，例如 `return value, err` 或 `return value, null`；已包含 error 的 `return` 与裸 `return` 保持不变。
- 所有多返回值透传统一必须写 `return from <表达式>`，例如 `return from Text.ToInteger(text)`；转译期去掉 `from`，不会自动补 `nil`。普通 `return` 不承担隐式透传。
- `void` 表示无结果。
- 普通返回值未命名而 error 命名时，按顺序生成 `___anonymous_return_value_1`、`___anonymous_return_value_2` 等命名结果，例如 `returns (string) throws ex` 生成 `(___anonymous_return_value_1 string, ex error)`。
::: warning
`throws` / `throwable` 只改变签名，不会自动捕获或传播内部调用错误。
:::

- 命名 error 不会自动传播内部错误。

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
