# FGO 方言规范

本文描述当前 FGO（formal Go）方言的语法与构建行为。FGO 的目标是成为 Go 的可读性更高的表层方言，不改变 Go 的运行时、类型系统和工具链语义。

类型与变量声明的完整规则见 [类型与变量声明](/spec/types)。假 class 语法见 [假 class 语法](/guide/classes)。

## 用户模式（`fgo.json`）

项目根目录的 `fgo.json` 使用 JSON 配置用户行为级别：

```json
{
  "mode": "pure",
  "userLanguage": "chs"
}
```

- 字段名为 `mode`，也兼容别名 `level`；两者同时出现时必须一致。
- 文件不存在、内容为空或未指定值时默认 `wild`。
- `userLanguage` 是界面语言：`chs` 为简体中文（默认），`en` 为英文；当前用于生成的 apidoc 界面和 apidoc 提示文字，Go 文档内容本身不翻译。
- 非法 JSON、未知模式、非法语言值或冲突配置会在转译时直接报错。
- `fgo init` 会生成 `fgo.json`；没有全局默认时顶层包含 `"mode": "wild"` 和 `"userLanguage": "chs"`，并带有默认任务。

`fgo` 还可以读取用户目录下的 `~/.fgo/fgo.json` 作为全局默认配置，只需填写 `mode` / `level`、`userLanguage` 等字段（其中的 `scripts` 不会被当作任务）。优先级为：项目根 `fgo.json` > `~/.fgo/fgo.json` > 内置默认值（`wild` / `chs`）；项目文件中未写的字段会继承全局配置。`fgo init` 会先把全局默认解析出来，再把结果写入新项目的 `fgo.json`。


| 模式 | 行为 |
|---|---|
| `wild` | 野路子模式（默认，现状）：FGO 与 Go 写法可混用；Go 原版包名/成员名、原生导入、raw block 等都按原行为处理，不产生模式警告。 |
| `pure` | **「纯」** 模式：严格要求使用 FGO 语法，不允许 Go 原生导入、原版 Go 命名等 Go 特性；itsmygo 只生成带明确 FGO 命名规则的包装导出。 |
| `learner` | Go 学习者过渡模式：保留 FGO 兜底行为，但把使用 Go 时需要注意/会遇到的问题在翻译期作为警告列出，不影响构建和运行。 |

### `pure` 模式限制

- 只允许 FGO 形式导入，如 `import { Format, Text }`；拒绝原生 `import "fmt"`、原生 Go 导入别名、分组原生导入，以及 import 列表中的原生路径 `@"path"` 或字符串路径。支持 FGO 形式别名 `import { Format as F }`，正式导入项之间必须用逗号分隔。
- 要求 FGO 长关键字 `function` / `channel`；出现 Go 的 `func` / `chan` 会报错。
- 拒绝 Go 原版包名限定符（如 `fmt`，必须使用 FGO 包名 `Format` 或显式 FGO 别名）和 Go 原版成员名（如 `Format.Println`、`fmt.Println`，必须使用 `Format.PrintLine` 等 FGO 正式名）。
- class 方法内只允许用 `this` 指代当前对象，不能写 `self`；方法普通代码和模板字符串插值中的 `self` 都会被拒绝。`wild`/`learner` 同时接受 `this` 与 `self`，其中 `learner` 使用 `self` 会警告。
- 包装包只导出有明确 itsmygo FGO 命名规则的符号；没有 FGO 命名规则的原版 Go 名包装导出（如 `Format.Print`、`Format.Stringer` 等）不会生成，也不能在 **「纯」** 模式的 FGO 代码中使用。
- 遇到 `@`...`` Go 原生块时**仅在翻译期产生警告**，不会被拒绝；原样块仍会被保留并参与编译，警告通过 `fgo: warning:` 输出。
- 其余 FGO 语法（`let`、`catch`、`throws`、模板字符串、`??`、三元表达式等）仍可用。

### `learner` 模式警告

`learner` 模式不会改变生成结果，但会在翻译期对使用的 FGO 兜底/语法糖给出警告，说明实际 Go 中需要处理的问题，例如：

- `let` 隐藏 Go `:=` 的“左侧至少一个新变量”规则；
- `catch` / `returns` / `throws` 隐藏 Go 的显式结果列表和 `if err != nil` 检查；
- `while` 在 Go 中没有对应语句；
- `predict` 隐藏 `defer func() { ... }()` 与 `recover`；
- `using` / `is` 隐藏初始化语句、类型断言 comma-ok 等写法；
- `out` 等价于 Go 的显式 `&address` 传参；
- `null` 对应 Go `nil`，只适用于可空类型；
- `from` / `class` 等 FGO 语法糖与 Go 泛型/结构体/接口写法的差异；
- class 方法内用 `self` 指代当前对象（`pure` 只接受 `this`）；
- 模板字符串插值需要显式转换（FGO 使用 fmt 转换）；
- `??` 与三元表达式会被降级为 if 语句；
- `throws` 自动补命名 error（未命名 error 时补 `nil`）、自动补裸 `return`、单变量赋值静默捕获 error 等兜底行为。

所有模式警告格式为 `文件:行:列: learner mode: ...`（或 `pure mode: ...`），由 fgo CLI 以 `fgo: warning:` 输出到 stderr。


## 0. 命名

请尽可能遵守 [C# 命名约定](https://learn.microsoft.com/zh-cn/dotnet/csharp/fundamentals/coding-style/identifier-names#naming-conventions)，除非你整个FGO都在使用原生Go块。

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
- `while true` 和 `while (true)` 会生成无条件的 `for {}`，保留 Go 的终止语句语义。
- `for (...)` 的外层括号会移除，因此 `for (init; cond; post)` 这种 C 风格写法也可用。
- `if (...)`、`switch (...)` 的括号由 Go 语法直接接受，不需要额外转换。
- `while` 是上下文关键字：出现在语句开头时按循环关键字处理。变量名、具体方法名和选择器名可以使用 `while`；结构体字段和接口方法不要用 `while` 命名，它们当前会被当作循环关键字重写。

类型 switch 支持 `oftype` 和 `typeof` 头部简写：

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

- `switch oftype name { ... }` 生成 `switch name := name.(type) { ... }`，绑定名与判断对象同名。
- `switch typeof name { ... }` 生成 `switch name.(type) { ... }`，不绑定新变量。
- 两者只在 `switch` 头部作为上下文关键字识别，也接受 `switch (oftype name) { ... }` 与 `switch (typeof name) { ... }`。
- `name.(type)` 在 Go 中只能用于类型 switch 头部，不能作为普通表达式单独返回类型；需要运行时类型值时应使用 `reflect.TypeOf`。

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
- 右侧是顶层元组列表时：`let` 生成短变量声明，`var` 生成 `var` 声明，`const` 生成常量声明。
- 右侧是单个多返回值表达式时：`let` / `var` 支持，`const` 不支持；带类型的模式会先声明有类型的名字，再完成绑定。`var` 在未给全部名字显式类型时会生成短变量声明 `a, b := f()`。
- 模式必须在一行内。
- rest 和默认值只支持右侧是顶层元组列表的情况；rest 必须是最后一项，不能和共享类型同时使用，`const` rest 不支持。
- 暂不支持真实数组/切片变量解构、嵌套模式和对象解构。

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

返回值可以有多个，只要最后一个返回值是 `error`，就可以在 `let` 或赋值语句后接 `catch`。`catch` 绑定的名字可以是左侧任意一个变量，错误变量会自动追加到左侧末尾：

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

也可以直接对表达式写 `catch`，不需要 `let`。表达式返回多少个值都可以，只要最后一个返回值是 `error`；前面的普通返回值会被丢弃：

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

语义：

- 绑定形式 `let a, b = f(); catch a as err { ... }` 或重新赋值 `a, b = f(); catch a as err { ... }` 中，`catch` 的绑定名必须与前一个语句左侧的某个变量名一致；`let` 形式把错误变量追加到短声明末尾生成 `a, b, err := f()`，错误变量在当前作用域可见；重新赋值形式使用隐藏临时变量 `___temp_err`（多处时依次 `___temp_err_2` 等）生成 `var ___temp_err error; a, b, ___temp_err = f()` 和 `if err := ___temp_err; err != nil { ... }`，错误变量 `err` 仅在 catch 块内可见。
- 表达式形式 `catch <表达式> as <错误名> { ... }` 中，不绑定普通返回值；只要表达式返回列表的最后一项是 `error` 就可以捕获。只有一个 `error` 结果时生成 `if <错误名> := <表达式>; <错误名> != nil { ... }`；有多个结果时为普通返回值补 `_`，例如 `if _, _, <错误名> := <表达式>; <错误名> != nil { ... }`。错误变量仅在该 catch 块内可见，catch 之后不可见。
- 只有错误非 nil 时执行 catch 块。
- 若 catch 块正常结束，执行继续；绑定形式的值变量可能是零值或不完整值，使用前需自行判断。
- catch 块内可以继续使用 `let` 和嵌套 `catch`。

限制：

- 绑定形式必须紧跟在声明或重新赋值一个或多个变量的语句之后，中间不能有其他语句；`catch <binding> as <error> {` 的绑定名必须与前一语句左侧的某个变量名一致，右侧表达式的返回列表最后一项必须是 `error`。
- 表达式形式可用于任何返回列表以 `error` 结尾的方法或函数调用，表达式不能为空；前面的普通返回值会被丢弃为 `_`，错误变量的类型必须是 `error`。
- 两种形式的 catch 头都必须在一行内，`{` 不能换行。
- 错误变量不能是 `_`，也不能与前一语句左侧的任一变量同名；错误变量也不能使用 FGO 保留字 `let`、`catch`。
- 不支持 `if`/`for`/`switch` 初始化语句中的 `let` 或赋值后接 catch。
- 重新赋值形式不会在外层声明用户命名的错误变量；它使用隐藏临时变量 `___temp_err`、`___temp_err_2`…（按文件内顺序避开已有标识符），并通过 `if <error> := ___temp_err; <error> != nil { ... }` 让错误变量仅在 catch 块内生效。因此同一作用域可以多次使用相同错误名，也可以在外层自由声明同名变量。
- `catch` 是上下文关键字；其他位置仍可作为普通标识符。`as` 也只在 catch 头部有特殊含义。

#### 内置 `Format.ReadLine` 提示输入

FGO 在 `fmt` wrapper 中内置了类似 JS `prompt()` 的输入助手：

```fgo
let input = Format.ReadLine("Please input your Code: ")
catch input as inputError {
    Format.PrintLine("input error:", inputError)
}
```

规则：

- 参数可选且最多一个字符串：传入时把该提示写到标准输出（不自动追加换行）。
- 从标准输入读取一行，去掉行尾 `\n`、`\r` 后返回 `(string, error)`。
- EOF 且没有读到字符时返回空字符串和 `error`；EOF 前已有部分内容时返回该内容并视为成功。
- 使用持久的 `bufio.Reader`，连续多次调用不会丢失缓冲输入。
- 三种用户模式都可用；它不是 Go `fmt` 包的成员，而是 FGO wrapper 生成的虚拟成员。

#### 静默失败：单变量赋值自动捕获 error

当单变量赋值或 `let` 声明右侧是已知返回 `(T, error)` 的函数调用时，转译器会自动把 error 捕获到 `___temp_wild_error_1`、`___temp_wild_error_2`… 临时变量（按文件内顺序编号），通过 fmt 标准输出（wrapper 的 `PrintLine`）打印 error 后忽略：

```fgo
function read() returns (value: string) throws err {
    return "ok"
}

function main() {
    var string value
    value = read()
}
```

生成（保持单行）：

```go
var ___temp_wild_error_1 error; value, ___temp_wild_error_1 = read(); if ___temp_wild_error_1 != nil { fgo_fmt.PrintLine(___temp_wild_error_1) }
```

规则：

- 仅适用于语句列表中单变量赋值（`x = call()`）或单变量短声明（`let x = call()` 生成 `x := call()`），且调用必须能确认返回 `(T, error)`：同文件函数签名或已知标准库 wrapper 函数。
- 第一返回值仍按普通赋值处理，类型不匹配由 Go 编译器报错；例如 `Format.CollectTextParsed` 返回 `(int, error)`，不能赋给 string 变量。
- error 非 nil 时打印其信息到标准输出并继续执行；不会中断程序。只有返回 error 的单个结果函数、多变量赋值、表达式语句和其他调用不自动套用此规则。
- 该行为是显式规范化语法糖；需要真正处理错误时仍应使用 `catch` 或显式检查 error。

### 3.7 `??` 空值合并

`??` 只允许出现在独立的 `let` 声明或简单的变量赋值语句中：

```fgo
let value = first() ?? fallback()
```

生成：

```go
value := first(); if value == nil { value = fallback() }
```

```fgo
value = third() ?? fourth()
```

生成：

```go
value = third(); if value == nil { value = fourth() }
```

规则：

- 左侧只求值一次；只有左侧为 `null`（生成 `nil`）时才求值右侧，保持短路语义。
- 左侧必须是可空类型（指针、interface、map、slice、channel、func 等）；类型由左侧推断，Go 编译器检查 `nil` 比较和右侧赋值是否合法。
- 只支持 `let name = a ?? b` 和 `name = a ?? b`；后者可以用于已提前用 `var`/`let` 声明的变量再次赋值，左侧必须为可空类型且类型由变量声明决定。`var`/`const` 声明（`const` 即使带显式类型也不支持；Go 常量也不能是可空类型）、函数参数、`return`、条件表达式、嵌套表达式中的 `??` 均不支持。
- 每条语句只能有一个 `??`，两侧表达式不能为空；声明/赋值语句必须独立占一行，且同一行不能有其他语句。
- 生成结果仍占原行，不改变行号；`null` 会继续由后续 pass 转成 `nil`。

### 3.8 三元表达式

FGO 的三元表达式用于单变量赋值：声明时必须带显式类型；对已声明的变量再次赋值时可以直接使用变量名：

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

规则：

- 声明形式在转译期捕获四个部分：布尔条件、值类型、true 分支值、false 分支值；支持 `var <类型> <变量> = <条件> ? <true值> : <false值>` 和 `var <变量>: <类型> = <条件> ? <true值> : <false值>`，必须显式写类型且只支持一个变量。
- 赋值形式为 `变量 = <条件> ? <true值> : <false值>` 或 `obj.field = <条件> ? <true值> : <false值>`；变量形式沿用之前的变量声明类型，选择器形式要求选择器链根为变量名。选择器赋值生成 `___temp_variable_pick_teritary_序号` 临时变量（按文件内出现顺序编号）：先从目标字段读取当前值并获得类型，if/else 赋值给临时变量，最后写回目标字段；保持单行和原行号。
- 只支持独立的单行 `var` 声明或赋值；不支持 `let`/`const` 声明形式（`const` 即使带显式类型也不支持，Go 常量不能使用 if/else 赋值或作为条件分支结果）、索引/函数调用返回值接收者/空白标识符左值、嵌套三元表达式，或作为函数参数、`return`、`if` 条件等普通表达式的一部分。
- 条件和两个分支都必须非空；条件先求值，只计算命中的分支并赋值，保持短路语义。
- 条件或分支的括号、方括号、花括号内部可以包含普通表达式和冒号（如切片、map/结构体字面量），但不能包含嵌套 `?`。
- 生成结果仍占原行，不改变行号；声明形式的类型会继续经过 FGO 后续类型预处理。

#### 为什么 `const` 声明不能使用 `??` 和三元表达式

即使写成带显式类型的 `const`，这两种语法也不能用于 `const` 声明，原因不是“没写类型”，而是 Go 常量本身的语义限制：

1. `??` 需要判断左侧是否为 `nil` 并据此选择右侧值。Go 常量只能是布尔、数值、字符串以及由它们派生的常量类型，不能是指针、slice、map、interface、channel 或 func，也不能取 `nil`；对常量做空值合并没有合法语义。并且 `??` 会转成 `x := a; if x == nil { x = b }` 这样的语句级赋值，而 `const` 声明必须是代码编译期就能求值的常量表达式，声明后也不能再次赋值。
2. 三元表达式在 Go 中没有对应表达式，FGO 会把它降级为 `if 条件 { 目标 = true值 } else { 目标 = false值 }` 的语句赋值。`const` 不能在 `if/else` 中被赋值，其初始化器也只能是常量表达式；即使条件是编译期常量，当前转译流程也不做常量求值，只会按语法降级成控制流语句，因此无法放进 `const` 声明。
3. 显式类型在 `var` 三元声明中的作用是告诉转译器临时变量的类型并生成可赋值的 `var`；`const` 即使写了显式类型，仍然是只读的编译期常量，不会因此获得存储位置或赋值能力。

需要 `??` 或三元时请使用 `var` / `let` 变量；需要编译期常量时，请直接使用 Go 支持的常量表达式或显式分支前的 `var` 计算后再使用。

### 3.10 `out` 地址传参

`out` 只允许出现在函数调用参数的开头，用于把目标地址传入函数：

```fgo
var int n
var string text
let count, err = Format.CollectTextParsed("42 hello", out n, out text)
```

等价生成：

```go
count, err := fgo_fmt.CollectTextParsed("42 hello", &n, &text)
```

规则：

- `out` 仅作为函数调用参数时合法，位于调用括号后的第一个参数或逗号后的参数位置；出现在其他位置（例如 `let p = out n`、赋值右侧、非调用括号内或单独使用）在转译期报错。
- `out` 后必须紧跟以标识符开头的目标表达式，支持变量、字段选择器和索引表达式（`out n`、`out box.Value`、`out values[0]`）；是否可取地址由 Go 编译器检查。
- 转译时仅把 `out` 替换为 `&` 并保持原行号与列位置，不改变函数参数个数和返回值；`Format.CollectTextParsed` 仍返回 `(成功项数, error)`。
- 三种用户模式均支持 `out`；`learner` 模式会给出 Go 中需要显式写 `&address` 的警告。
- `out` 只在调用参数中后接目标表达式时作为关键字生效；字段选择器 `x.out` 按普通字段访问处理。

### 3.9 模板字符串 `` $`...` ``

`$` 后紧跟反引号构成模板字符串。没有有效插值时，它等价于 Go 的原始字符串 `` `...` ``；存在有效插值时，`${变量}` 会在转译期被替换为经过 `fmt.Sprint`（最终由 FGO wrapper 的 `FormatValue` 提供）转换后的字符串并拼接：

```fgo
let name = "fgo"
let count = 42
Format.PrintLine($`Hello ${name}, count=${count}`)
```

生成语义等价于：

```go
Format.PrintLine(`Hello ` + fmt.Sprint(name) + `, count=` + fmt.Sprint(count))
```

规则：

- 支持函数参数、receiver、命名返回值、局部 `let`/`var`/`const` 及解构变量、`if`/`for`/`switch`/`range` 初始化变量、`catch`/`using` 引入的变量，以及包级变量和常量参与词法作用域判断。
- 简单变量直接替换；方法调用或其他简单表达式（例如 `${err.Error()}`、`${a + b}`）要求表达式中引用的所有变量在当前可见作用域中已声明。复杂表达式会先写入 `___temp_string_insert_placement_1`、`___temp_string_insert_placement_2`… 临时变量（按文件内出现顺序编号）；多个插值按从左到右顺序赋值，再生成最终的字符串拼接。
- 只引用当前块和外层作用域中在模板位置已经可见的变量；同块后续才声明的变量、其他块或兄弟作用域的变量视为未声明。
- `${}` 内为空、内容含首尾空白（如 `${ name }`）、引用的变量未声明、或不是合法的简单变量/表达式时，完整保留 `${...}` 原文；不替换纯字面量表达式（如 `${1}`），也不支持表达式中的函数字面量。
- 有效插值通过 fmt 的 `Sprint` 转换，支持任意可打印类型（int、bool、error、`fmt.Stringer` 等）；只有发生插值时才会自动注入 fmt 依赖，普通 `$`...`` 生成的仍是普通原始字符串。
- 模板内部不能含反引号（与 Go 原始字符串一致）；`$` 后不是反引号会在转译期报错。`@` 原样块、普通字符串和注释中的 `$` 不参与处理；表达式内不支持 FGO 方言语法预处理，按 Go 表达式解析。
- 多行模板保留原有换行数和行号映射；生成表达式使用原始字符串片段保留内容中的换行。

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

- 为被 wrapper 覆盖的包保留原版 import；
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
    return from Text.ToInteger(text)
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
- 函数体仍然使用 Go 的 `return`；`throws` 只改变签名，`return` 的自动补 error 与 `return from` 透传规范见 5.3。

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
| `returns (int) throws err` | `(___anonymous_return_value_1 int, err error)` |
| `returns (int, string) throws err` | `(___anonymous_return_value_1 int, ___anonymous_return_value_2 string, err error)` |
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
- 返回值全部命名时会自动补 `_ error` 或命名 error；部分命名、部分未命名会生成混合列表，FGO 预处理阶段会报错。`throws` 场景要么全部命名，要么全部写类型。
- `void`、`throws`、`returns` 在返回值位置是上下文关键字。若要在返回值位置使用同名类型，请加括号，例如 `returns (void)`。
- `catch` 适用于返回列表以 `error` 结尾的函数或方法：绑定形式可以声明多个普通返回值，表达式形式会丢弃普通返回值；只有 `error` 结果时可以直接写 `catch <表达式> as <错误名>`。

### 5.3 返回语句规范化：自动补 error 与 `return from`

FGO 对 FGO 返回值声明函数中的 `return` 做统一规范化：

- **省略 error**：在 `throws` / `throwable` 函数中，`return` 只给出普通返回值时会自动补末尾 error。若 error 有名字（如 `throws err`），补该命名结果：`return value` 生成 `return value, err`，`return a, b` 生成 `return a, b, err`；若 error 未命名，则补 `nil`。命名 error 若从未赋值，其值自然是 `nil`。转译期只改写该 `return` 语句，不改变其它语句和签名。
- **显式 error**：返回 error 时写出完整值列表，例如 `return value, err` 或 `return value, null`；转译期不改写。
- **多返回值透传**：所有多返回值透传统一必须使用 `return from <表达式>`，例如 `return from Text.ToInteger(text)`。转译期去掉 `from`，生成 `return Text.ToInteger(text)`，不会补 `, nil`，返回值数量和类型由 Go 编译器检查。

示例：

```fgo
function parse(text: string) returns (value: int) throws err {
    let parsed, parseErr = Text.ToInteger(text)
    if parseErr != null {
        return 0, parseErr
    }
    return parsed
}

function passthrough(text: string) returns int throws {
    return from Text.ToInteger(text)
}
```

生成：

```go
func parse(text string) (value int, err error) {
    parsed, parseErr := fgo_strconv.ToInteger(text)
    if parseErr != nil {
        return 0, parseErr
    }
    return parsed, err
}

func passthrough(text string) (int, error) {
    return fgo_strconv.ToInteger(text)
}
```

规则：

- `return from` 适用于所有 FGO 函数，不限于 `throws` 函数；`return from` 后必须有表达式，空表达式会报错。
- `throws` 函数的普通 `return` 只能给出普通返回值（数量为 N，自动补命名 error 或 `nil`），或显式给出 N+1 个值（最后一个为 error）；其他数量会在转译期报错并提示使用 `return from`。只返回 error 的函数（N=0）只能给出一个 error 表达式、裸 `return` 或 `return from`。
- 非 `throws` 的 FGO 多返回值函数不允许用单个表达式隐式透传多个结果；这种写法会在转译期报错并要求使用 `return from`。显式列出普通返回值仍然允许。
- 裸 `return`、只返回 error 的函数（`throws` 且没有普通返回值）和普通 Go 函数的 `return` 保持不变。
- 嵌套函数/函数字面量按各自声明独立处理；转译保持原行号不变。

### 5.4 命名 error 结果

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
- 如果普通返回值未命名而 error 命名，FGO 会按顺序为普通返回值占用 `___anonymous_return_value_` 加数字序号（从 1 开始）的命名结果，例如：
  ```fgo
  returns (string) throws ex
  ```
  生成：
  ```go
  (___anonymous_return_value_1 string, ex error)
  ```
  普通返回值未命名而 error 命名时，多个普通返回值依次得到 `___anonymous_return_value_1`、`___anonymous_return_value_2` 等名称；例如 `returns (int, string) throws ex` 生成 `(___anonymous_return_value_1 int, ___anonymous_return_value_2 string, ex error)`。如果命名 error 恰好占用了某个候选名，序号会继续递增避让。这些生成名是普通命名返回值，可显式 `return value, ex`，也可以裸 `return`；需要可读名称时写成：
  ```fgo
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
- 注意：Go 里的 `(string, ex error)` **不是**“string 结果 + 命名 error”。它会被解析为两个命名 error（`string` 和 `ex` 都是名字，类型是 `error`）。因此 FGO 的命名 error 语法生成的是 `(___anonymous_return_value_1 string, ex error)` 或 `(value string, ex error)`。
- 函数类型、方法、函数字面量都支持命名 error。

### 5.5 类型断言、`if using` 与 `predict`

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

FGO 通过 `itsmygo` 对照表生成 wrapper 包。源码可以混用 Go 原名和 FGO 新名：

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
    Format as F,
    BufferIO as Buffer,
    @"strconv",
}
```

- `Format`、`String` 是 FGO 包名，通过 itsmygo 解析；`BufferIO as Buffer` 使用 `as` 指定 FGO 别名。
- `@"strconv"` 是原生 Go import path，直接使用，不经过名称解析；也可以直接写 `"strconv"`，`@` 只是显式标记。
- 两种形式可以混在同一个块里。
- 正式导入项之间必须用逗号分隔；最后一项后可带或不带逗号，单独一个导入项不需要逗号。换行、空格或显式分号不能充当分隔符，否则报错。
- `as` 后的别名必须是合法 Go 标识符且不能是关键字、`_` 或 `.`；别名和原 FGO 包名都可用于限定符；同一路径用不同别名重复导入会报错。
- 原生路径也可以带别名：`@"path" as Alias`。

解析时通过 itsmygo 的当前有效表把 `Format` 解析为 `fmt`、`String` 解析为 `strings`；转译阶段再把源码 import 改写成生成的 wrapper 路径，例如：

```go
import (
    fgo_fmt     "example.com/app/fgo_std/fmt"
    fgo_strings "example.com/app/fgo_std/strings"
)
```

原始路径只出现在源码和解析结果中，生成代码使用 wrapper 路径。

规则：

- 裸名字写 FGO 包名；原生路径写成字符串。
- 通过当前 itsmygo registry 反向解析；项目覆盖表也会生效。
- 未知 FGO 包名报错。
- FGO 包名必须在所有表中全局唯一；重复时连别名也无法解决，只能修改对照表。
- 去重后每个真实 import path 只生成一次。
- 原始 Go 包名冲突（例如 `math/rand` 与 `crypto/rand`）可以用显式别名或 FGO 包名区分；含原样块的文件必须至少给一个 import 加显式别名。
- 源码 import 路径使用原始 Go import path。
- `import . "fmt"` 和 `import _ "fmt"` 保持原样，不做改名；点导入下的未限定名字不会应用对照表。
- 不要直接 import `<module>/fgo_std/...` 路径。

### 6.2 命名原则

1. 先理解原 API 语义。
2. 已符合 formal 要求（完整单词、PascalCase、无奇怪缩写）的名字保持不动。
3. 只给缩写、怪大小写或语义不清的名字换短而清晰的新名。
4. 新名与现有正式名冲突时，改新名，绝不重命名原本合格的 API。

因此：

- `strconv.Atoi` -> `Text.ToInteger`，而不是 `Text.ParseInt`，因为 `ParseInt` 已存在且正式。
- `strconv.Itoa` -> `Text.ToString`，而不是 `FormatInt`。
- `fmt.Sprintf` -> `Format.FormatText`，而不是 `Format.FormatString`，因为较新的 Go 已经提供 `fmt.FormatString`。
- `strconv.ParseInt`、`strconv.FormatInt`、`fmt.FormatString`、`os.RemoveAll` 等保持原名。

## 7. 构建模型

`fgo build` / `fgo run` / `fgo test` / `fgo transpile` 都会重新生成项目根 `.gengo/`：

1. 复制项目树；`.fgo` 文件不直接复制。
2. 跳过 `.gengo`、`.git` 等隐藏目录、下划线开头目录和嵌套模块。
3. 复制并修正 `go.mod`、`go.sum`：相对路径 `replace` 改为绝对路径。
4. 为每个 `.fgo` 生成 Go 文件：
   - 普通文件：`foo.fgo` -> `foo_fgo.go`；
   - 测试文件：`foo_test.fgo` -> `foo_fgo_test.go`（保持 `_test.go` 语义）。
5. 为带有 itsmygo 表的包生成 wrapper（内置表覆盖常见标准库，项目表可覆盖或新增）：
   - `.gengo/fgo_std/<import path>/wrap.go`。
6. 写入 `.fgo_shadow` 标记，替换旧 `.gengo`。
7. 在 `.gengo` 镜像的调用目录中执行 `go build` / `go test`；`fgo run` 先 build 到临时二进制，再在用户调用目录执行。

`fgo build` / `fgo run` / `fgo test` 在执行上述构建前，还会扫描项目 `.fgo` / `.go` 源文件中的外部导入：若某个模块路径首段带点的依赖既没有对应 `require`，也没有本地 `replace`，会列出缺失依赖并询问 `[y/N]` 是否执行 `go get <path>@latest`；安装结果写回项目 `go.mod` / `go.sum`，后续运行不再提示。`fgo transpile` 不执行依赖检查。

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

`fgo_std` 是保留的顶层目录名；源项目根目录不能有任何名为 `fgo_std` 的条目（大小写不敏感，文件和目录都算）。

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

- 转译期错误会在 `文件:行:列: 信息`（或 `文件:行: 信息`）之后额外输出出错行的完整源码文本，便于直接定位。
- 表错误：`表文件:行号: 信息`。
- FGO 语法错误：`文件:行:列: 信息`。
- `:=` 错误会提示使用 `let`。
- `let` 格式错误会指出 token 位置。
- 未知的包级成员会给出 `package X has no FGO member "Y"`。
- 普通错误输出到 stderr 并以 1 退出；用法错误和未知命令以 2 退出；`fgo run` 透传程序退出码，信号退出映射为 130。
- 生成失败不会留下半成品 `.gengo`。
- 只会删除带 `.fgo_shadow` 标记的 `.gengo`。

## 9. 当前限制

- `catch` 支持紧随一个或多个变量的 `let` 或重新赋值的绑定形式（不支持初始化语句中的 let/赋值），也支持直接写 `catch <表达式> as <错误名> { ... }`，只要表达式返回列表的最后一项是 `error`（普通返回值会丢弃为 `_`）。
- `??` 只支持独立单行的 `let name = a ?? b` 或简单赋值 `name = a ?? b`；不支持嵌套表达式、`var` 声明和条件/参数/返回值位置。
- 三元表达式只支持独立单行的单变量或简单选择器赋值：带显式类型的 `var` 声明（`var string a = cond ? b : c` / `var a: string = cond ? b : c`），或已声明变量赋值（`a = cond ? b : c` / `obj.field = cond ? b : c`，后者使用 `___temp_variable_pick_teritary_序号` 临时变量）；不支持 `const`、嵌套三元、索引/调用接收者等其他左值和其他表达式位置。
- 接口方法签名中的 `returns` 暂不支持。
- `returns` 的类型列表中，部分命名、部分未命名会由 FGO 预处理报错；全部命名的列表会自动补 `_ error`。
- 所有多返回值 `return` 透传统一要求 `return from <表达式>`；普通 `return` 只用于普通返回值（`throws` 自动补命名 error 或 `nil`）或显式 error 返回。
- 静默失败只覆盖可确认返回 `(T, error)` 的单变量赋值/`let` 声明；不能修正第一返回值与目标变量的类型不匹配，也不处理多变量赋值或表达式语句。
- 模板字符串支持 `${变量}` 和引用的变量全部已声明的简单表达式；复杂表达式使用 `___temp_string_insert_placement_序号` 临时变量。空 `${}`、未声明变量、带空格的 `${ name }`、纯字面量（如 `${1}`）和函数字面量会原样保留；不支持模板内反斜杠转义反引号。
- 单返回值不写括号时，`void`/`throws` 作为普通类型名需要加括号。
- 只重命名包级函数、类型、常量、变量；类型方法名保持 Go 原名。
- 泛型函数支持；泛型类型别名暂不支持。
- 内置 itsmygo 表只覆盖标准库；项目表可以覆盖内置规则，也可以为能被 `go list` 解析的自定义包新增表。
- `from` 是保留前缀，不能作为变量名、字段名或选择器；结构体字段和接口方法也不要用 `while` 命名。
- 点导入不做改名。
- `go.work` 在影子构建中关闭。
- 可变包级变量在 wrapper 中是快照。
- 不支持嵌套模块；遇到会跳过并警告。
- 原样块内容由用户保证为合法 Go。
- fgo 工具链暂不提供 linter、LSP、formatter；文档站的高亮和 Playground 是独立的前端功能。
