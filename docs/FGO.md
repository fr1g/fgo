# FGO 方言规范

本文描述当前 FGO（formal Go）方言的语法与构建行为。FGO 的目标是成为 Go 的可读性更高的表层方言，不改变 Go 的运行时、类型系统和工具链语义。

类型与变量声明的完整规则见 [TYPES.md](TYPES.md)。假 class 语法见 [CLASSES.md](CLASSES.md)。

## 1. 文件与包

- FGO 源文件扩展名为 `.fgo`。
- 一个目录中的 `.fgo` 文件与 `.go` 文件共同组成同一个 Go 包；包声明仍使用 `package`。
- 包导入路径仍是 Go import path，例如 `"fmt"`、`"net/http"`。
- 构建时，FGO 会把这些包转译到项目根 `.gengo/` 影子模块。

## 2. 长写关键字

| FGO | Go |
|---|---|
| `function` | `func` |
| `channel` | `chan` |

两种写法都可用：

```fgo
function main() {
    var input: channel int = make(channel int)
    _ = input
}
```

规则：

- 只匹配完整标识符；`functionName` 不会被修改。
- 不修改字符串、注释、rune、raw string 和 `@` 原样块。
- `function`、`channel` 在 FGO 中视为保留字。

## 3. `let` 短变量声明

### 3.1 语法

```fgo
let name = expression
let a, b = f()
let value, ok = mapping[key]
let _ = sideEffect()
```

`let` 等价于 Go 的 `:=`，支持：

- 单变量、多变量。
- 空白标识符 `_`。
- `if` 初始化：
  ```fgo
  if let value, ok = cache[key]; ok {
      Format.PrintLine(value)
  }
  ```
- `for` 初始化：
  ```go
  for let index = 0; index < 10; index++ {
      // ...
  }
  ```
- `switch` 初始化：
  ```go
  switch let kind = classify(value); kind {
  case 1:
  }
  ```
- `select` 接收语句：
  ```go
  select {
  case let value = <-channel:
      _ = value
  }
  ```
- 函数字面量内嵌套：
  ```go
  let callback = function(value int) int {
      let doubled = value * 2
      return doubled
  }
  ```
- 重复声明语义与 Go 的 `:=` 一致：同一作用域中至少要有一个新变量。

### 3.2 限制

- 不支持类型标注：`let x int = 1` 是错误；需要显式类型时使用 `var`。
- 包级作用域不能使用 `let`；使用 `var`。
- `let` 是保留字，不能作为变量名、字段名、方法名、包名或标签。
- `let` 后面的变量列表只能是标识符、`_` 和逗号。

### 3.3 禁止 `:=`

除 `@` 原样块内部之外，`.fgo` 中出现 `:=` 一律报错：

```text
main.fgo:6:7: FGO does not support :=; use let instead
```

原样块是原始 Go，可以包含 `:=`：

```fgo
@`
value := 1
`@
```

### 3.4 控制结构括号与 `while`

`if`、`for`、`switch` 的条件可以直接用 `()` 包裹；`while` 是 `for` 的别名：

```fgo
while (index < 3) {
    index = index + 1
}

for (let index = 0; index < 3; index++) {
    _ = index
}
```

规则：

- `while` 等价于只有条件的 `for`。
- `for (...)` 的外层括号会移除，因此 `for (init; cond; post)` 这种 C 风格写法也可用。
- `if (...)`、`switch (...)` 的括号由 Go 语法直接接受，不需要额外转换。
- `while` 只在语句位置作为循环关键字处理；作为字段或方法名仍按普通标识符处理。

### 3.5 解构声明

`let`、`var`、`const` 支持等号左侧的顶层解构模式：

```fgo
let [first, second] = [10, "ten"]
let [count, label: string] = [20, "twenty"]
var [x, y]: int = [1, 2]
const [left, right]: string = ["a", "b"]
```

规则：

- 只有赋值语句等号左侧存在顶层 `[a, b]` 时，这一行等号两侧的顶层 `[...]` 都按绑定/解构处理。
- 其他位置的 `[...]` 仍然是数组字面量。
- 解构行中嵌套在元素内部的 `[...]` 仍是数组或类型。
- 解构模式支持：
  - `[a, b]`：全部推断。
  - `[a, b: T]`：只有 `b` 显式类型。
  - `[a: T, b: U]`：逐项类型。
  - `[a, b]: T`：整个模式共享类型。
- `let` 解构生成短变量声明；`var` / `const` 解构生成对应声明。
- 模式必须在一行内。
- 暂不支持真实数组/切片变量解构、嵌套模式、默认值和 rest。

### 3.6 `catch` 错误处理

`catch` 把 Go 常见的 `(value, error)` 检查写得更紧凑：

```fgo
let number = Text.ToInteger("40")
catch number as numberErr {
    panic(numberErr)
}
```

生成：

```go
number, numberErr := fgo_strconv.ToInteger("40")
if numberErr != nil {
    panic(numberErr)
}
```

语义：

- `catch` 绑定的是前一个 `let` 声明的值变量；错误变量由 catch 引入。
- 只有错误非 nil 时执行 catch 块。
- 错误变量与值变量在同一个作用域中声明，catch 之后仍可见。
- 若 catch 块正常结束，执行继续；值变量可能是零值或不完整值，使用前需自行判断。
- catch 块内可以继续使用 `let` 和嵌套 `catch`。

限制：

- 必须紧跟在只声明一个变量的 `let` 之后，中间不能有其他语句。
- `catch <binding> as <error> {` 的绑定名必须与 let 变量名一致。
- catch 头必须在一行内，`{` 不能换行。
- 错误变量不能是 `_`，也不能与绑定变量同名。
- 假定右侧表达式返回 `(value, error)`；返回数量和类型由 Go 编译器检查。
- 不支持 `if`/`for`/`switch` 初始化语句中的 `let` 后接 catch。
- `catch` 是上下文关键字；其他位置仍可作为普通标识符。`as` 也只在 catch 头部有特殊含义。

## 4. `@` 反引号原样块

### 4.1 语法

```fgo
@`
...逐字节保留的 Go 原文...
`@
```

- 开始定界符是 `@` 后紧跟反引号。
- 结束定界符是反引号后紧跟 `@`。
- 两个定界符之间的内容逐字节保留到生成 Go 中。
- 定界符本身不进入生成代码。
- 第一个 `` `@ `` 即结束；内容中不能包含该序列，不支持转义。
- 原样块内容不参与 `let`、关键字长写、包名/成员名拉直。

### 4.2 放置位置

原样块会先被替换成等换行数的注释标记，因此可以放在 Go 注释允许的位置：

- 顶层声明之间；
- 函数体语句之间；
- import 分组、struct 字段列表等注释允许的位置，只要还原后语法仍合法；
- 文件开头，用于放置 `//go:build` 等构建约束。

如果原样块所在位置要求一个表达式 token，而后续语法又无法由周围代码补全，解析会报错。

### 4.3 原版 import

原样块里仍然可以使用原始 Go 名称。为了支持这一点，包含原样块的 `.fgo` 文件在生成 Go 时会：

- 为被 wrapper 覆盖的标准库包保留原版 import；
- 同时保留 FGO 使用的 wrapper import 和内部别名。

例如：

```fgo
import "fmt"

function main() {
	let message = "Hello"

	Format.PrintLine(message)

	@`
	fmt.Println(message + " raw")
	`@
}
```

生成文件会同时导入：

```go
import (
	fgo_fmt "example.com/app/fgo_std/fmt"
	fmt     "fmt"
)
```

- `Format.PrintLine` 重写为 `fgo_fmt.PrintLine`。
- 原样块里的 `fmt.Println` 使用原版 `fmt`。
- FGO 代码使用 wrapper 名称，raw Go 使用原版名称。
- 如果原始 import 有显式 alias，原样块保留该 alias。
- 如果原版 import 没有被实际使用，生成文件末尾会补一个 dummy 引用，避免 unused import 错误。
- 同一个文件同时导入 `math/rand` 和 `crypto/rand` 时，两者原版名都是 `rand`；此时必须给至少一个 import 加显式 alias，否则会报错。

### 4.4 行号与错误

- 标记保留与原区间相同的换行数，因此 `.fgo` 与生成的 Go 行数一致。
- 生成文件包含 `//line` 指回源文件；编译错误与 panic 可以定位到 `.fgo` 行号。
- 原样块内容引起的 Go 编译错误由 Go 编译器报告。

## 5. 函数返回值声明

FGO 在参数列表之后提供 `returns` / `throws` / `void` 返回值语法。

`throws` 与 `throwable` 等价；推荐使用 `throws`，更符合英语语法。两者都接受。

```fgo
function parse(text: string) returns int throws {
    return Text.ToInteger(text)
}

func pair() returns (int, string) {
    return 1, "one"
}

func notify() void {
}
```

### 5.1 语义

- `returns` 后面的类型列表定义普通返回值。
- `throws` 表示函数还会返回一个 `error`，该 error 自动追加到返回值列表最后。
- `void` 表示没有普通返回值。
- 没有普通返回值时，`returns` 关键字可以省略。
- 函数体仍然使用 Go 的 `return`；`throws` 只改变签名，不改变 body 的返回写法。

生成示例：

| FGO | Go |
|---|---|
| `returns (int) throws` | `(int, error)` |
| `returns int throws` | `(int, error)` |
| `returns (int, string) throws` | `(int, string, error)` |
| `returns (int)` / `returns int` | `(int)` / `int` |
| `returns (int, string)` | `(int, string)` |
| `throws` | `error` |
| `void throws` | `error` |
| `returns throws` | `error` |
| `returns void throws` | `error` |
| `throws err` | `(err error)` |
| `returns throws err` | `(err error)` |
| `returns (int) throws err` | `(_ int, err error)` |
| `returns (int, string) throws err` | `(_ int, _ string, err error)` |
| `returns (value int) throws err` | `(value int, err error)` |
| `returns (value int) throws` | `(value int, _ error)` |
| `void` | 无返回值 |
| `returns void` | 无返回值 |
| `returns` | 无返回值 |

### 5.2 规则

- 只有单个普通返回值时，类型外可以省略括号；多个普通返回值必须写成 `returns (T, U)`。
- `returns int, string` 不合法，应写 `returns (int, string)`。
- `returns` 后可以省略内容，也可以写 `void`，都表示无普通返回值。
- `throws` 单独使用表示只返回 error：`func f() throws`。
- `void throws` 也表示只返回 error。
- 支持普通函数、方法、函数字面量、函数类型和泛型函数。
- 原生 Go 返回值语法继续可用；`func f() (int, error)`、`func f() error` 等不会被改写。
- 接口方法签名里的 `returns` 当前不支持。
- 带命名的返回值与 `throws` 混用会生成混合命名/未命名结果，Go 编译器会报错；`throws` 场景请使用未命名类型。
- `void`、`throws`、`returns` 在返回值位置是上下文关键字。若要在返回值位置使用同名类型，请加括号，例如 `returns (void)`。
- `catch` 适用于返回 `(value, error)` 的函数；只返回 error 的函数请直接使用普通 `if`。

### 5.3 命名 error 结果

`throws` 后面可以跟一个名字，表示把追加的 `error` 结果声明为 Go 的命名返回值：

```fgo
function parse(text: string) returns (value: int) throws parseErr {
    let parsed, err = Text.ToInteger(text)
    value = parsed
    parseErr = err
    return
}
```

生成：

```go
func parse(text string) (value int, parseErr error) {
    ...
    return
}
```

规则：

- `throws err` 或 `returns ... throws err` 会生成命名 error 结果。
- `error` 是类型名，不是默认变量名；默认情况下 `throws` 不创建命名变量。
- 错误变量名不能是 `_` 或 `error`，也不能和普通命名返回值重名。
- 命名 error 只是 Go 的命名返回值：
  - 函数开始时被初始化为 `nil`；
  - 可以在函数体内赋值；
  - 裸 `return` 会返回当前的命名结果；
  - 它**不会自动透传**内部调用产生的 error，仍然需要显式赋值或返回。
- 如果普通返回值未命名而 error 命名，FGO 会为普通返回值生成空白名，例如：
  ```fgo
  returns (string) throws ex
  ```
  生成：
  ```go
  (_ string, ex error)
  ```
  空白名的普通返回值不能直接访问；需要显式 `return value, ex`。如果需要可读的名称，写成：
  ```go
  returns (value string) throws ex
  ```
  生成：
  ```go
  (value string, ex error)
  ```
- 普通返回值已命名而 error 未命名时，FGO 会追加 `_ error`，保证 Go 结果列表的命名规则一致：
  ```go
  returns (value string) throws
  ```
  生成：
  ```go
  (value string, _ error)
  ```
- 注意：Go 里的 `(string, ex error)` **不是**“string 结果 + 命名 error”。它会被解析为两个命名 error（`string` 和 `ex` 都是名字，类型是 `error`）。因此 FGO 的命名 error 语法生成的是 `(_ string, ex error)` 或 `(value string, ex error)`。
- 函数类型、方法、函数字面量都支持命名 error。

### 5.4 类型断言、`if using` 与 `predict`

类型断言使用 `is`：

```fgo
if value is string {
    Format.PrintLine(value)
}
```

`is` 生成一个布尔类型检查（内部使用逗号-ok 断言），而不是直接返回值。类型可以是后缀数组/切片：

```fgo
if value is int[] {
}
if value is int/[] {
}
if value is int[4] {
}
```

`if using` 用于初始化加条件判断：

```fgo
if using (value, ok = <- ch) {
    Format.PrintLine(value, ok)
}

if using (value, ok = mapping[key]) {
    Format.PrintLine(value, ok)
}

if using (recovered = recover()) {
    Format.PrintLine(recovered)
}
```

生成：

```fgo
if value, ok := <-ch; ok {
    Format.PrintLine(value, ok)
}

if value, ok := mapping[key]; ok {
    Format.PrintLine(value, ok)
}

if recovered := recover(); recovered != nil {
    Format.PrintLine(recovered)
}
```

规则：

- 两个变量：第二个变量作为条件；`ok` 只是常用名字，不要求必须叫 `ok`。
- 一个变量：生成 Go 的 `变量 != nil`，适用于 `recover()`、返回 error 的调用等。
- 右侧可以是通道接收、map 查找、逗号-ok 表达式或其他表达式。
- 没有 `ok` 的普通 `if init; cond` 仍然直接写 Go 形式。

`predict` 是延迟匿名函数块的简写：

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

限制：

- `predict` 块没有参数和返回值。
- `is` 是布尔检查，不绑定断言后的值；需要断言值时使用普通 Go 断言。
- `is` 的类型目前支持标识符、选择器、指针和后缀数组/切片；map、struct 等复杂类型断言暂未支持。

## 6. 标准库限定符与成员名

FGO 通过 `itsmygo` 对照表生成标准库 wrapper 包。源码可以混用 Go 原名和 FGO 新名：

```fgo
import (
    "fmt"
    "strconv"
    "strings"
)

function main() {
    Format.PrintLine("hello")
    fmt.Println("hello")

    let upper = String.ToUpper("fgo")
    let lower = strings.ToLower("FGO")
    let number, err = Text.ToInteger("42")
    let wide, wideErr = strconv.ParseInt("2a", 16, 64)
    _ = upper
    _ = lower
    _ = number
    _ = err
    _ = wide
    _ = wideErr
}
```

转译器接受：

- FGO 包名（如 `Format`、`String`、`Text`）；
- 原始 Go 包名（如 `fmt`、`strings`、`strconv`）——仅在 import 没有显式 alias 时；
- 显式 import alias；
- 包级成员的 Go 原名或 FGO 新名。

生成代码中的包 import 会统一改为内部别名（如 `fgo_fmt`），避免与用户标识符冲突。

### 6.1 import 规则

支持 FGO 包名导入列表：

```fgo
import {
    Format,
    String,
    @"strconv",
}
```

- `Format`、`String` 是 FGO 包名，通过 itsmygo 解析。
- `@"strconv"` 是原生 Go import path，直接使用，不经过名称解析。
- 两种形式可以混在同一个块里。

解析时通过 itsmygo 的当前有效表把 `Format` 解析为 `fmt`、`String` 解析为 `strings`，再生成普通 Go import。最终 import path 仍然是原始路径：

```go
import ("fmt"; "strings")
```

规则：

- 列表里写 FGO 包名，不写路径。
- 通过当前 itsmygo registry 反向解析；项目覆盖表也会生效。
- 未知 FGO 包名报错。
- 两个包拥有相同 FGO 包名时报歧义。
- 去重后每个真实 import path 只生成一次。
- raw block 仍然可以使用原版包名；生成文件会按需保留原版 import。

- 源码 import 路径使用原始 Go import path。
- `import . "fmt"` 和 `import _ "fmt"` 保持原样，不做改名；点导入下的未限定名字不会应用对照表。
- 不要直接 import `.gengo/fgo_std/...` 路径。
- 同一个文件里两个包不能拥有相同的接受限定符。

### 6.2 命名原则

1. 先理解原 API 语义。
2. 已符合 formal 要求（完整单词、PascalCase、无奇怪缩写）的名字保持不动。
3. 只给缩写、怪大小写或语义不清的名字换短而清晰的新名。
4. 新名与现有正式名冲突时，改新名，绝不重命名原本合格的 API。

因此：

- `strconv.Atoi` -> `Text.ToInteger`，而不是 `Text.ParseInt`，因为 `ParseInt` 已存在且正式。
- `strconv.Itoa` -> `Text.ToString`，而不是 `FormatInt`。
- `fmt.Sprintf` -> `Format.FormatText`，而不是 `Format.FormatString`，因为 Go 1.27 已有 `fmt.FormatString`。
- `strconv.ParseInt`、`strconv.FormatInt`、`fmt.FormatString`、`os.RemoveAll` 等保持原名。

## 7. 构建模型

`fgo build` / `fgo run` / `fgo test` / `fgo transpile` 都会重新生成项目根 `.gengo/`：

1. 复制项目树；`.fgo` 文件不直接复制。
2. 跳过 `.gengo`、`.git`、隐藏目录、下划线开头目录、嵌套模块。
3. 复制并修正 `go.mod`、`go.sum`：相对路径 `replace` 改为绝对路径。
4. 为每个 `.fgo` 生成 Go 文件：
   - 普通文件：`foo.fgo` -> `foo_fgo.go`；
   - 测试文件：`foo_test.fgo` -> `foo_fgo_test.go`（保持 `_test.go` 语义）。
5. 为用到的标准库包生成 wrapper：
   - `.gengo/fgo_std/<import path>/wrap.go`。
6. 写入 `.fgo_shadow` 标记，替换旧 `.gengo`。
7. 在 `.gengo` 镜像的调用目录中执行 `go build` / `go test`；`fgo run` 先 build 到临时二进制，再在用户调用目录执行。

生成的 Go 文件不经过 gofmt，以免改变原样块内容。wrapper 文件会 gofmt。

### 7.1 用 `.gengo` 的原因

- 用户自己的 import 路径保持不变，影子模块内自然解析。
- `.fgo` 可以与已有 `.go`、资源、汇编、cgo、`//go:embed` 文件混排。
- 不污染源目录。
- 可以整体删除、重建。

### 7.2 import 路径

影子模块的模块路径与原项目一致。wrapper 路径为：

```text
<module>/fgo_std/<original import path>
```

例如：

```text
example.com/app/fgo_std/fmt
example.com/app/fgo_std/net/http
```

`fgo_std` 是保留的顶层目录名；源项目不能有同名顶层包。

### 7.3 构建约束

`.fgo` 文件名级构建约束（例如 `foo_linux.fgo`）不会保留。请使用原样块：

```fgo
@`
//go:build linux

`@
package main
```

已确认生成文件头部的 `// Code generated` 与 `//line` 不影响构建约束识别。

## 8. 错误

- 表错误：`表文件:行号: 信息`。
- FGO 语法错误：`文件:行:列: 信息`。
- `:=` 错误会提示使用 `let`。
- `let` 格式错误会指出 token 位置。
- 未知的包级成员会给出 `package X has no FGO member "Y"`。
- 生成失败不会留下半成品 `.gengo`。
- 只会删除带 `.fgo_shadow` 标记的 `.gengo`。

## 9. 当前限制

- `catch` 只支持紧随单变量 `let` 的形式，不支持初始化语句中的 let。
- 接口方法签名中的 `returns` 暂不支持。
- `returns` 的类型列表中，带命名返回值与 `throws` 混用会由 Go 编译器报错。
- 单返回值不写括号时，`void`/`throws` 作为普通类型名需要加括号。
- 只重命名包级函数、类型、常量、变量；类型方法名保持 Go 原名。
- 泛型函数支持；泛型类型别名暂不支持。
- 只对标准库生成 wrapper；用户自定义包表暂不支持。
- 点导入不做改名。
- `go.work` 在影子构建中关闭。
- 可变包级变量在 wrapper 中是快照。
- 不支持嵌套模块；遇到会跳过并警告。
- 原样块内容由用户保证为合法 Go。
- linter、语法高亮、LSP、formatter 暂不实现。
