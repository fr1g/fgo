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
