# FGO（formal Go）

FGO 是一套可读性更高的 Go 语言方言与工具链，当前版本聚焦两件事：

1. 用 `itsmygo` 对照表把标准库 API 拉直成 formal 命名，例如 `fmt.Println` -> `Format.PrintLine`、`strconv.Atoi` -> `Text.ToInteger`。
2. 用源码转译提供 Go 方言语法：`function` 长写关键字、`let` 短变量声明、`@` 反引号原样块。

FGO 源文件使用 `.fgo` 扩展名。构建时，FGO 会在项目根生成 `.gengo/` 影子模块：其中包含转译后的 Go 文件、标准库 wrapper 包，以及项目自身文件的镜像。最终由 Go 工具链编译运行。

fgo 工具链当前不实现 linter、LSP、formatter 和编辑器插件；文档站提供独立的语法高亮与 Playground。

## 环境

- Go 1.24+，当前验证环境为 Go 1.27.4。
- 只依赖 Go 标准库；所有命令都要求 `go` 在 `PATH` 中，包括 `init`、`version` 和任务列表。

## 构建与安装

从本仓库构建：

```bash
go build -ldflags "-X 'github.com/fr1g/fgo/internal/cli.BuildTimestamp=$(date -u +%Y-%m-%dT%H:%M:%SZ)'" -o fgo ./cmd/fgo
./fgo version
```

`version` 输出会把编译时间戳作为辅助信息放在括号中，例如 `fgo 0.1.0-dev (build 2026-12-14T20:35:00Z, ...)`。没有通过 `-ldflags` 注入时，会回退使用可执行文件的修改时间（通常即构建时间）。

也可以安装到 `GOBIN`：

```bash
go install ./cmd/fgo
```

推荐直接安装并自动配置 PATH：

```bash
go run ./cmd/fgo install
```

`fgo install` 会把当前可执行文件保存到用户目录下的 `~/.fgo/fgo`（Windows 为 `%USERPROFILE%\.fgo\fgo.exe`），不再写入 `GOBIN` / `GOPATH/bin`；安装前若目标已存在，会读取旧二进制的版本号，输出旧版本、新版本以及 `upgrade` / `downgrade` / `same version` 对比后再覆盖。如果 `~/.fgo` 不在 PATH 中，会向 zsh/bash/fish/sh 的用户配置文件写入带标记的 PATH 片段（Windows 更新用户级 PATH），新开终端后即可在任意 FGO 项目直接运行 `fgo run`。支持 `--dir <dir>` 指定安装目录，或 `--no-path` 只安装不修改 PATH。

已发布的模块可以从任意目录引导：

```bash
go run github.com/fr1g/fgo/cmd/fgo@latest install
```

`go install` 本身不会修改 PATH；通过其他方式拿到 fgo 二进制后，直接执行 `fgo install` 即可安装到 `~/.fgo` 并完成 PATH 配置。

卸载已安装的 fgo：

```bash
fgo uninstall
```

`fgo uninstall` 会删除 `~/.fgo/fgo`，仅在 `~/.fgo` 为空时删除该目录，并从 shell 配置（Windows 为用户级 PATH）中移除带标记的 PATH 片段；手工写入的 PATH 行不会被改动。支持 `--dir <dir>` 指定目录，或 `--no-path` 跳过 PATH 清理。

## 快速开始

```bash
fgo init hello
cd hello
fgo run .
```

仓库里还有一套与[实践教程](docs/guide/tutorial/index.md)逐章对应的项目，位于 [example/doc-startup](example/doc-startup/README.md)，同样已经配置好 `go tool`：

```bash
cd example/doc-startup/01-hello-world
go tool fgo run .

cd ../08-final-server
go tool fgo run .
```

这些项目不需要全局安装 fgo。第 7、8 章的样式通过 Tailwind CSS Play CDN 加载，预览时需要网络。

教程第二部分的完整项目位于 [example/chat-room](example/chat-room/README.md)，是一个支持邀请码和 UTF-8 的内网命令行聊天室：

```bash
cd example/chat-room
go tool fgo run . -- serve 9000 secret
```

另开一个终端运行 `go tool fgo run . -- join 127.0.0.1:9000 secret alice` 即可加入。

教程第 15 章的 Web 应用位于 [example/chat-web](example/chat-web/README.md)，包含 REST API + WebSocket 后端和静态 Web 服务器。安装全局 `fgo` 后可以直接在 `example/chat-web` 启动：

```bash
# 终端 1：后端
cd example/chat-web
fgo run ./backend -- 9000 secret

# 终端 2：Web 服务器
cd example/chat-web
fgo run ./web -- 8080
```

浏览器打开 `http://localhost:8080/`，使用邀请码 `secret` 登录并加入房间。

`fgo init` 会创建：

```text
hello/
├── go.mod
├── .gitignore
├── fgo.json
└── main.fgo
```

`fgo init` 默认使用 `minimal` 模板，也支持内置项目模板：

```bash
fgo init --list-templates
fgo init hello --template library --module example.com/hello
```

`library` 模板生成可复用的 FGO 包和测试文件，`fgo.json` 提供 `build` 与 `test` 任务，可用 `fgo run test` 运行测试。

`fgo init` 生成的 `.gitignore` 会忽略构建产物 `.gengo/`、`/app`（`minimal`）以及 `.fgo/*`，并保留用户自定义的 `.fgo/itsmygo/`；位于项目根目录的 `fgo.json` 不受影响。

`main.fgo` 默认内容：

```go
package main

import {
    Format
}

function main() {
    let message = "Hello, FGO!"
    Format.PrintLine(message)
}
```

运行 `fgo run .`、`fgo run dev` 或简写 `fgo dev` 输出：

```text
Hello, FGO!
```

`fgo.json` 默认提供 `dev`、`build`、`test` 三个任务，详见 [docs/spec/tasks.md](docs/spec/tasks.md)。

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
- `fgo init` 会生成默认 `fgo.json`（`{"mode":"wild","userLanguage":"chs"}`）。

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
- class 方法内只允许用 `this` 指代当前对象，普通代码和模板字符串中的 `self` 都会被拒绝；`wild`/`learner` 两者都可用，`learner` 使用 `self` 会警告。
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
- `throws` 自动补命名 error 结果（未命名 error 时补 `nil`）、自动补裸 `return`、单变量赋值静默捕获 error 等兜底行为。

所有模式警告格式为 `文件:行:列: learner mode: ...`（或 `pure mode: ...`），由 fgo CLI 以 `fgo: warning:` 输出到 stderr。

## FGO 语法

### 长写关键字

`func` 与 `function`、`chan` 与 `channel` 都可用：

```go
function main() {
    var pipe: channel int = make(channel int, 1)
    _ = pipe
}
```

### `let` 代替 `:=`

FGO 不支持 `:=`，统一使用 `let`：

```go
function main() {
    let name = "fgo"
    let value, err = Text.ToInteger("42")
    if err != null {
        panic(err)
    }
    if let parsed, parseErr = Text.ToInteger("7"); parseErr == null {
        Format.PrintLine(parsed)
    }
    Format.PrintLine(name, value)
}
```

`let` 等价于 Go 的短变量声明，支持多变量、空白标识符，以及 `if`、`for`、`switch`、`select` 的初始化语句。不支持 `let x int = 1`，需要显式类型时使用 `var`。

原样块内部是原始 Go，可以继续使用 `:=`。如果文件包含原样块，转译时会同时保留 FGO wrapper import 和原版 import；因此原样块里可以继续使用 `fmt.Println` 这类原版名称。

### `catch` 错误处理语法

常见的 `(value, error)` 模式可以写成：

```go
let number = Text.ToInteger("40")
catch number as numberErr {
    panic(numberErr)
}
```

会转译为：

```go
number, numberErr := fgo_strconv.ToInteger("40")
if numberErr != nil {
    panic(numberErr)
}
```

返回值可以有多个，只要最后一个返回值是 `error`，就可以在 `let` 或赋值语句后写 `catch`；`catch` 的绑定名可以匹配左侧任意一个变量，错误变量会追加到左侧末尾：

```fgo
let score, name = readPair()
catch score as pairErr {
    panic(pairErr)
}
```

会转译为：

```go
score, name, pairErr := readPair()
if pairErr != nil {
    panic(pairErr)
}
```

也可以省略 `let`，直接对表达式写 `catch`。表达式返回多少个值都可以，只要最后一个返回值是 `error`；前面的普通返回值会被丢弃：

```fgo
catch useFunction() as err {
    panic(err)
}

catch readPair() as pairErr {
    panic(pairErr)
}
```

会转译为：

```go
if err := useFunction(); err != nil {
    panic(err)
}

if _, _, pairErr := readPair(); pairErr != nil {
    panic(pairErr)
}
```

规则：

- `catch` 有两种形式：
  - `let a, b = f()` 或已有变量重新赋值 `a, b = f()` 后紧跟 `catch a as err { ... }`：`catch` 必须紧跟在声明或重新赋值一个或多个变量的 `let`/赋值语句之后，绑定名必须与左侧某个变量名一致，右侧表达式返回列表的最后一项必须是 `error`。`let` 形式把错误变量追加到短声明末尾生成 `a, b, err := f()`；赋值形式使用隐藏临时变量 `___temp_err`（多处时依次 `___temp_err_2` 等）追加到左侧末尾生成 `var ___temp_err error; a, b, ___temp_err = f()` 与 `if err := ___temp_err; err != nil { ... }`，错误变量 `err` 只作用域于 catch 块，不会占用或遮蔽外层同名变量。
  - `catch <表达式> as <错误名> { ... }`：只要方法或函数调用的返回列表最后一项是 `error`，不需要前面的 `let` 也能捕获。只有一个 `error` 结果时生成 `if <错误名> := <表达式>; <错误名> != nil { ... }`；有多个结果时为普通返回值补 `_`，例如 `if _, _, <错误名> := <表达式>; <错误名> != nil { ... }`；错误变量只在该 catch 块内可见。
- catch 头必须在同一行，`{` 不能换行。
- 错误变量不能是 `_`，也不能与前一语句左侧的任一变量同名；表达式形式还必须提供非空表达式。
- `let` 绑定形式的错误变量在当前作用域可见，catch 之后仍可使用；重新赋值绑定形式和表达式形式的错误变量作用域限于 catch 块，catch 之后不可见，因此外层可以自由声明和使用同名变量。隐藏临时变量按文件内顺序命名，避免冲突。
- catch 块只在错误非 nil 时执行；若它正常结束，执行继续，绑定形式的 value 可能是零值。
- 不支持 `if`/`for`/`switch` 初始化语句中的 `let` 或赋值后接 catch。

`catch` 是上下文关键字；只有在 catch 头部形式中才被识别，普通变量名 `catch` 仍可用。

### `Format.ReadLine` 读取一行输入

`Format.ReadLine` 是 FGO 内置的提示输入助手，行为类似 JS 的 `prompt()`：

```fgo
let input = Format.ReadLine("Please input your Code: ")
catch input as inputError {
    Format.PrintLine("input error:", inputError)
}
Format.PrintLine($`You typed: ${input}`)
```

- 可选传入一个字符串参数作为提示，提示会输出到标准输出（不自动换行）。
- 从标准输入读取一整行，去掉行尾的 `\n` 和 `\r`。
- 返回 `(输入值, error)`，可直接用 `let` + `catch` 接收；也可配合单变量赋值静默失败。
- 在 EOF 且没有读到任何字符时返回空字符串和 `error`（如 `io.EOF`）；如果 EOF 前有部分内容，则返回该内容并视为成功。
- 内部使用持久的缓冲 Reader，多次调用不会丢失后续输入。
- 在 `wild`、`learner`、`pure` 三种模式下都可用；它由生成的 `fmt` wrapper 提供，不是 Go `fmt` 的成员。

### 静默失败（单变量赋值自动捕获 error）

当单变量赋值或 `let` 声明右侧是已知返回 `(T, error)` 的函数调用时，FGO 允许把结果赋给一个变量，并把 error 捕获到内部临时变量并输出到标准输出后忽略：

```fgo
function read() returns (value: string) throws err {
    return "ok"
}

function main() {
    var string value
    value = read()
}
```

转译结果（保持单行）：

```go
var ___temp_wild_error_1 error; value, ___temp_wild_error_1 = read(); if ___temp_wild_error_1 != nil { fgo_fmt.PrintLine(___temp_wild_error_1) }
```

- 临时变量名固定为 `___temp_wild_error_1`、`___temp_wild_error_2`…，按文件内出现顺序编号。
- error 非 nil 时用 fmt 的标准输出（wrapper 的 `PrintLine`）打印 error 信息，然后继续执行，不中断。
- 只自动处理“单变量赋值/`let` 声明 + 单调用表达式”，且调用必须能确认返回 `(T, error)`（同文件函数或已知标准库 wrapper 函数）；普通单返回值调用、方法调用、表达式语句和多变量赋值不受影响。
- 第一个返回值仍必须能赋给目标变量；例如 `Format.CollectTextParsed` 返回 `(int, error)` 而不是 `(string, error)`，赋给 string 变量依然会产生 Go 类型错误，需要改用正确的输入 API。
- 这种静默失败是显式语法糖行为；不接受静默失败的代码应使用 `catch` 或显式处理 error。

### `out` 地址传参

在函数调用中把变量地址作为参数传入时，使用 `out` 关键字：

```fgo
var int n
var string text
let count, err = Format.CollectTextParsed("42 hello", out n, out text)
```

转译为：

```go
count, err := fgo_fmt.CollectTextParsed("42 hello", &n, &text)
```

- `out` 只能出现在函数调用参数位置，等价于 Go 的 `&`；`out n` → `&n`，也支持 `out box.Value`、`out values[0]` 这类地址表达式。
- 不能写成 `let p = out n` 或在非调用参数位置使用，否则转译期报错 `out is only allowed as a function call argument...`。
- `out` 后必须紧跟以标识符开头的目标表达式；是否可取地址由 Go 编译器校验。
- 目标变量仍需事先声明；`Format.CollectTextParsed` 这类扫描函数仍返回 `(成功项数, error)`，不会因为 `out` 改变返回值。
- `out` 在所有模式下可用；`learner` 模式会提示 Go 中需要显式写 `&address`。

### `??` 空值合并

`??` 只支持独立的 `let` 声明或简单的变量赋值语句：

```fgo
let value = first() ?? fallback()
```

生成（保持单行）：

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
- 左侧必须是可空类型（指针、interface、map、slice、channel、func 等），由 Go 编译器检查 `nil` 比较是否合法；类型由左侧推断。
- 只支持 `let name = a ?? b` 和 `name = a ?? b`（包括变量已用 `var`/`let` 提前声明后的再次赋值）。不支持 `var`/`const` 声明（即使 `const` 写了显式类型）、函数参数、`return`、`if` 条件或嵌套表达式中的 `??`；Go 常量本身也不能是可空类型。
- 单条语句只能有一个 `??`，两侧表达式都不能为空，语句必须独立占一行。
- 底层生成语句级 `if`，因此不支持把 `??` 用在需要单个表达式的上下文中。

### 三元表达式

FGO 的三元表达式用于单变量赋值：声明时必须写显式类型，提前声明变量后的再次赋值直接写变量名即可：

```fgo
var string a = isN ? "b" : "c"
var count: int = flag ? compute() : 0

var string label
label = isN ? "b" : "c"

let box = Box{}
box.Value = isN ? "b" : "c"
```

生成（保持单行）：

```go
var a string; if isN { a = "b" } else { a = "c" }
var count int; if flag { count = compute() } else { count = 0 }
if isN { label = "b" } else { label = "c" }
___temp_variable_pick_teritary_1 := box.Value; if isN { ___temp_variable_pick_teritary_1 = "b" } else { ___temp_variable_pick_teritary_1 = "c" }; box.Value = ___temp_variable_pick_teritary_1
```

规则：

- 声明形式在转译期捕获四个部分：布尔条件、显式值类型、true 分支值、false 分支值；赋值形式复用变量已声明的类型，生成 `if 条件 { 变量 = true值 } else { 变量 = false值 }`。
- 支持 `var <类型> <变量> = <条件> ? <true值> : <false值>`、`var <变量>: <类型> = ...`，以及 `变量 = <条件> ? <true值> : <false值>`。
- 赋值左侧支持单个已声明的变量名，或形如 `obj.field`（根为变量名的简单选择器链）。选择器目标会生成临时变量 `___temp_variable_pick_teritary_1`、`___temp_variable_pick_teritary_2`… 作为分支结果的中间载体，再用它写回 `obj.field`；临时变量从目标字段当前值获取类型。
- 不支持索引、函数调用返回值接收者、空白标识符、解构等复杂左值。
- 必须在独立的单行 `var` 声明或赋值中使用；不支持 `let`/`const` 声明形式（即使 `const` 写了显式类型也不支持，Go 常量不能通过 if/else 赋值或作为条件分支结果）、嵌套三元表达式，也不支持放进函数参数、`return` 或 `if` 条件等表达式位置。
- 条件先求值，只执行命中的分支并赋值，保持短路语义；`?` 前、`?` 与 `:` 之间、`:` 后都必须非空。
- 括号、方括号、花括号内部可以包含普通表达式和其中的冒号（例如 map/结构体字面量、切片），但不能包含嵌套 `?`。
- 声明形式生成的名字和类型会继续经过后续 FGO 预处理（例如 `T[]` 类型语法和 `null` 转换）。

#### 为什么 `const` 声明不能使用 `??` 和三元表达式

即使写成带显式类型的 `const`，这两种语法也不能用于 `const` 声明，原因不是“没写类型”，而是 Go 常量本身的语义限制：

1. `??` 需要判断左侧是否为 `nil` 并据此选择右侧值。Go 常量只能是布尔、数值、字符串以及由它们派生的常量类型，不能是指针、slice、map、interface、channel 或 func，也不能取 `nil`；对常量做空值合并没有合法语义。并且 `??` 会转成 `x := a; if x == nil { x = b }` 这样的语句级赋值，而 `const` 声明必须是代码编译期就能求值的常量表达式，声明后也不能再次赋值。
2. 三元表达式在 Go 中没有对应表达式，FGO 会把它降级为 `if 条件 { 目标 = true值 } else { 目标 = false值 }` 的语句赋值。`const` 不能在 `if/else` 中被赋值，其初始化器也只能是常量表达式；即使条件是编译期常量，当前转译流程也不做常量求值，只会按语法降级成控制流语句，因此无法放进 `const` 声明。
3. 显式类型在 `var` 三元声明中的作用是告诉转译器临时变量的类型并生成可赋值的 `var`；`const` 即使写了显式类型，仍然是只读的编译期常量，不会因此获得存储位置或赋值能力。

需要 `??` 或三元时请使用 `var` / `let` 变量；需要编译期常量时，请直接使用 Go 支持的常量表达式或显式分支前的 `var` 计算后再使用。

### 返回值声明：`returns`、`throws`、`void`

`throws` 与 `throwable` 等价；推荐使用 `throws`，更符合英语语法。

FGO 的返回值可以写得更明确：

```go
function parse(text: string) returns int throws {
    return from Text.ToInteger(text)
}

func pair() returns (int, string) {
    return 1, "one"
}

func notify() void {
}
```

- `returns int` 或 `returns (int)`：单个普通返回值，括号可省略。
- `returns (int, string)`：多个返回值必须加括号。
- `returns ... throws`：自动在最后追加 `error`。
- `throws` 单独使用表示只返回 error，例如 `func f() throws`。
- `void throws` 等价于只返回 error。
- `returns throws`、`returns void throws` 也等价于只返回 error。
- `returns` 后面不写、`returns void`、单独的 `void` 都表示无返回值。
- 支持普通函数、方法、函数字面量、函数类型和泛型函数。
- 原生 Go 签名仍然可用，例如 `(int, error)`、`int`、`error`。
- 函数体仍使用 Go 的 `return` 语句；FGO 对 `return` 做以下规范化：
  - `return value`：`throws` 函数省略 error 占位值时，若 error 有名字则补该命名结果（例如 `throws err`：`return value` -> `return value, err`），未命名 error 时补 `, nil`；转译期只改写该 `return` 语句。命名 error 未赋值时值自然为 `nil`。
  - `return value, err` / `return value, null`：显式返回 error，转译期不改写。
  - `return from <表达式>`：用于透传另一个调用的全部返回值（包括 error），如 `return from Text.ToInteger(text)`；转译期去掉 `from`，不补 `, nil`。**所有多返回值透传都必须使用 `return from`**，不能依赖普通 `return` 隐式透传。
  - 裸 `return`、只返回 error 的函数和函数签名保持不变；普通 `return` 的表达式数量不合法时会给出诊断并提示使用 `return from`。
- 使用 `throws err` / `throwable err`（error 命名，因而所有结果都已命名）的函数，如果函数体末尾可能执行到右花括号而没有 `return`，转译期会在右花括号前自动补一个裸 `return`（返回当前命名结果；例如只给命名 error 赋值后直接结束函数）。已有末尾 `return` 不会重复补；`throws` 未命名 error 时不自动补。
- `throws err` 会把 error 命名为 Go 命名结果，例如 `returns (value int) throws parseErr` 生成 `(value int, parseErr error)`。命名 error 不会自动透传内部调用的 error，仍需要显式赋值或返回。
- 未命名 error 默认没有变量，也不会自动传播；`error` 是类型名，不是默认变量名。
- 普通返回值未命名而 `throws` 命名了 error 时，普通返回值会按顺序占用 `___anonymous_return_value_1`、`___anonymous_return_value_2` 等命名结果，而不是生成 `_` 空白名。
- `void`、`throws`、`returns` 在返回值位置是上下文关键字；如果要用作类型名，写成 `(void)`、`(throws)`、`(returns)`。
- 接口方法签名里的 `returns` 暂不支持。

示例：

```go
func f() returns (int) throws { ... }  // -> func f() (int, error)
func f() returns int throws { ... }    // -> func f() (int, error)
func f() throws { ... }                // -> func f() error
func f() void throws { ... }           // -> func f() error
func f() returns (int, string) { ... }    // -> func f() (int, string)
func f() returns (int) throws ex { ... } // -> func f() (___anonymous_return_value_1 int, ex error)
func f() void { ... }                     // -> func f()
```

### 模板字符串 `` $`...` ``

在 Go 原生字符串（反引号）前加 `$` 构成 FGO 模板字符串：

```fgo
let name = "fgo"
let count = 42
Format.PrintLine($`Hello ${name}, count=${count}`)
```

- 正常情况下 `$` 会被去掉，等价于 Go 的原始字符串 `` `...` ``。
- 模板中的 `${变量}` 会在转译期替换为变量的字符串形式：内部使用 `fmt.Sprint`（FGO wrapper 的 `FormatValue`）做转换，避免字符串拼接的类型问题，适用于 int、bool、error、实现 `fmt.Stringer` 的类型等。
- `${}` 内是已声明的简单变量时直接替换；函数参数、receiver、命名返回值、局部 `let`/`var`/`const`、循环/条件初始化变量、`catch`/`using` 引入的变量，以及包级变量/常量都参与词法作用域判断。
- `${}` 内也可以写方法调用或其他简单表达式，例如 `${err.Error()}`；表达式引用的变量必须全部在当前作用域已声明。方法调用/复杂表达式会先存入临时变量 `___temp_string_insert_placement_1`、`___temp_string_insert_placement_2`…（按文件内出现顺序编号），再插入字符串并经过 fmt 转换。
- `${}` 为空、变量或表达式引用的变量在当前块及其外层作用域未声明、或内容不是合法简单标识符/API 兼容表达式（例如 `${ name }`、`${a + b}` 含未声明变量、`${1}` 无变量）时，原样保留 `${...}` 文本。
- 模板内容中的反引号不能转义；`$` 后不是反引号会报错。包含插值时自动生成所需的 fmt 依赖，未包含插值时生成普通原始字符串。
- `@` 原样块、普通字符串和注释中的 `$` 不会被处理；多行模板保留原有换行和行号映射。

### 正式导入列表与别名

```fgo
import {
    Format as F,
    BufferIO as Buffer,
    String,
}
```

- `Package as Alias` 为 FGO 包名指定别名；别名必须是合法标识符，原 FGO 包名仍可同时使用。
- `@"path" as Alias` 或 `"path" as Alias` 也可以为原生路径指定别名。
- 正式导入列表的每一项之间必须用逗号分隔；最后一项后可以带逗号也可以省略，但换行或空格本身不再作为分隔符；显式分号会被拒绝。
- 单导入可以不写逗号：`import { Format }` 或 `import { Format as F }`。
- 重复导入同一路径且别名不同会在转译期报错。

### `@` 反引号原样块

```go
@`
// 这段内容会逐字节进入生成的 Go。
func rawHelper() int {
    value := 40
    return value + 2
}
`@
```

定界符是开头的 ``@` `` 和结尾的 `` `@ ``；定界符之间的内容不参与关键字替换、`let` 改写或名称拉直。它可以放在注释允许的位置，常见用途是顶层声明、函数体语句、构建约束等。

### 两种标准库写法都接受

FGO 源码里可以写：

```go
Format.PrintLine("hello")
fmt.Println("hello")
String.ToUpper("fgo")
strings.ToUpper("fgo")
Text.ToInteger("42")
strconv.Atoi("42")
```

它们都会被转译到对应的 wrapper：

- `Format.PrintLine` / `fmt.Println` -> `.gengo/fgo_std/fmt` 的 `PrintLine`
- `String.ToUpper` / `strings.ToUpper` -> `.gengo/fgo_std/strings` 的 `ToUpper`
- `Text.ToInteger` / `strconv.Atoi` -> `.gengo/fgo_std/strconv` 的 `ToInteger`

标准库包名和部分成员名使用首版映射；没有规则的包保持 Go 原名。

## 命令

```text
fgo init [dir] [--module path] [--template name]   初始化项目
fgo init --list-templates                         列出内置项目模板
fgo build [args]                                  生成 .gengo 并构建
fgo run [包|任务] [-- 程序参数]                   生成 .gengo 并运行程序，或执行 fgo.json 任务
fgo run --list                                    列出 fgo.json 任务
fgo test [args]                                   生成 .gengo 并测试
fgo transpile                                     只生成 .gengo
fgo explain <Qualifier.Member>                    查询对照表规则
fgo apidoc [.] [--host [addr]]                    生成 .fgo/docs API 文档并可选启动预览服务
fgo clean                                         删除带标记的 .gengo
fgo install [--dir dir] [--no-path]               安装 fgo 到 ~/.fgo 并配置 PATH
fgo uninstall [--dir dir] [--no-path]             卸载 fgo 并清理 PATH
fgo version                                       版本信息（含编译时间戳）
```

全局参数：

```text
--root <dir>      指定项目根
--itsmygo <dir>   指定项目覆盖表目录（默认 .fgo/itsmygo）
--gengo <dir>     指定 .gengo 位置
-v, --verbose     输出额外信息
```

构建 flags 首版建议通过 `GOFLAGS` 传入，例如：

```bash
GOFLAGS=-race fgo run .
```

`fgo build -o path` 中的 `path` 会相对调用者目录解析。未指定 `-o` 时，`go build` 的默认产物落在 `.gengo` 中调用目录的镜像目录；日常产出二进制建议用 `fgo run build` 或显式 `-o`。

构建摘要与 warning 输出到 stderr；`fgo -v run` 会在 stdout 额外打印 `prepared ...` 信息。

`fgo build` / `fgo run` / `fgo test` 会在构建前检查项目 `.fgo`、`.go` 源文件中的外部 URL 依赖：若 `go.mod` 缺少对应 `require` 且没有本地 `replace`，会先列出全部缺失依赖并询问 `[y/N]` 是否执行 `go get <path>@latest`。安装成功后依赖写入 `go.mod` / `go.sum`，后续运行不会再次询问；`fgo transpile` 不做依赖检查。

## 原生任务脚本（不依赖 npm）

`fgo.json` 可以定义任务；`fgo run <任务名>` 会从当前目录向上查找 `fgo.json`，通常放在项目根：

```json
{
  "scripts": {
    "dev": ["run", "."],
    "build": ["build", "-o", "./app", "."],
    "test": ["test", "./..."],
    "vet": "go vet ./..."
  }
}
```

```bash
fgo run --list    # 列出任务
fgo run dev       # 执行 dev 任务
fgo dev           # 无额外参数且未与内置命令重名时可以直接执行
fgo run build     # 执行 build 任务
```

内置命令优先。例如 `build` 和 `test` 已存在，`fgo build` / `fgo test` 永远走内置命令；JSON 中与内置命令同名的顶层简写会被忽略（冲突只认内置）。要显式执行同名任务，使用 `fgo run build` / `fgo run test`。`fgo run` 不带参数时仍运行当前包 `.`，任务执行不接受额外参数。

- 数组任务直接作为 FGO 子命令参数执行，不需要 `fgo` 在 `PATH` 中；但会切换到 `fgo.json` 目录，因此该目录或祖先目录需要有 `go.mod`。
- 字符串任务通过平台 shell 执行，适合外部命令。
- 任务以 `fgo.json` 所在目录为工作目录；`fgo run <任务名>` 只接受一个任务名，不能从命令行追加参数。
- `fgo init` 会自动生成 `dev`、`build`、`test` 任务，并把 `.gengo/`、`/app` 和 `.fgo/*` 加入 `.gitignore`（保留 `.fgo/itsmygo/`；根目录 `fgo.json` 不受影响）。
- 当前 `dev` 只是一次性运行，不做 watch，也不做 HMR。

需要 npm 的项目可以转发：

```json
{
  "scripts": {
    "fgo:dev": "fgo run dev",
    "fgo:build": "fgo run build"
  }
}
```

详见 [docs/spec/tasks.md](docs/spec/tasks.md)。如果想在项目里直接运行 `fgo`，可参考其中的“在项目里运行 fgo”：全局 `fgo install` / `go install`，或使用 Go 1.24+ 的 `go tool` + `tool` 指令。

## 类型语法

类型声明使用 type-first 或 colon：

```go
var count: int
var string first
var string last
var (first, last): string
const [left, right]: string = ["a", "b"]
```

数组/切片使用后缀：

```go
let values = int/[]{1, 2, 3}
let fixed = int[3]{1, 2, 3}
```

`let` 解构：

```go
let [first, second] = [10, "ten"]
let [count, label: string] = [20, "twenty"]
```

也可以直接用 FGO 包名导入：

```go
import {
    Format,
    String,
    @"strconv",
}
```

itsmygo 会把 `Format` 解析为 `fmt`、`String` 解析为 `strings`；`@"path"` 是原生 Go import path，两者可以混用，最终仍是普通 Go import。

泛型实例化使用 `from`：

```go
let same = from identity<int>(value)
```

嵌套泛型用括号断开 `>>`：

```go
let nested = from Box<(Box<int>)>{Value: inner}
```

FGO 使用 `null`，生成 Go 时转译为 `nil`。

函数参数必须逐项显式类型：

```go
function parse(text: string, base: int) returns (value: int) throws err
```

完整规则见 [docs/spec/types.md](docs/spec/types.md)。假 class 语法见 [docs/guide/classes.md](docs/guide/classes.md)。

```fgo
class Saber servantof Go realize Greeter {
    Rank: int
    function Greet() returns (string) {
        return base.Greet() + "!"
    }
}
```

- `class` 生成 `___Constructor<ClassName>(...)` 构造函数；FGO 源码使用 `new ClassName(...)` 调用，例如 `new Saber("Artoria", 1)`；也可以用 `new Type{Field: value}` 生成 `&Type{Field: value}` 做部分字段初始化。

## itsmygo 对照表

对照表方向是 `Go 原名 = FGO 新名` 或 `Go 原名 += FGO 别名`：

```text
*.Println = *.PrintLine
strings = String
strconv = Text
Atoi = ToInteger
Itoa = ToString
ToUpper += Uppercase
Atoi += ParseNumber
```

- `=` 重命名；`+=` 创建别名：保留原名并生成别名包装，任何用户模式下原名和别名都可用。
- `+=` 可与同名 `=` 规则并存：`=` 决定主名，`+=` 额外保留原名并追加别名；全局规则也支持 `*.Old += *.New`。
- 别名与同包其他导出、原始 Go 符号或已有 FGO 名称冲突会报错；包级别名使用 `import { Package as Alias }`。
- 一行一条规则，换行敏感。
- 支持 `//` 行内注释、空行、CRLF。
- `*` 可作为包限定符通配。
- 表文件路径镜像 Go import path：`net/http.itsmygo`、`path/filepath.itsmygo`。
- 内置表位于 `internal/itsmygo/builtin/`。
- 项目覆盖表位于项目根 `.fgo/itsmygo/`，会递归加载其中所有 `.itsmygo` 文件；同路径文件会合并，项目规则优先。源码内置预设仍位于 `internal/itsmygo/builtin/`，不受项目目录变化影响。
- 包重命名规则是“左侧等于该包真实 Go 包名”的裸规则。
- 只有包级函数、类型、常量、变量会被 wrapper 拉直；类型方法名当前保持 Go 原名。

命名冲突按语义处理：已符合 formal 要求的名字不重命名。例如 `strconv.ParseInt`、`strconv.FormatInt`、`fmt.FormatString`、`os.RemoveAll` 都保留原名；`Atoi` 改用 `ToInteger`，`Itoa` 改用 `ToString`。

详细规则见 [docs/spec/itsmygo.md](docs/spec/itsmygo.md)。

## 命名映射（首版摘要）

| Go 包 | FGO 限定符 |
|---|---|
| fmt | Format |
| strings | String |
| strconv | Text |
| os | OS |
| io | IO |
| errors | Errors |
| sort | Sort |
| time | Time |
| math | Math |
| bytes | Bytes |
| bufio | BufferIO |
| path | Path |
| path/filepath | FilePath |
| net/http | HTTP |
| net/url | URL |
| encoding/json | JSON |
| log | Log |
| flag | Flag |
| context | Context |
| sync | Sync |
| unicode | Unicode |
| unicode/utf8 | UTF8 |
| math/rand | Random |
| crypto/rand | SecureRandom |
| os/exec | Process |

`strings -> String`、`strconv -> Text` 是首版临时映射，后续只改表即可调整。命名冲突按语义处理：例如 `Atoi` 使用 `ToInteger` 而不是 `ParseInt`，因为 `strconv.ParseInt` 是已存在的正式 API，必须保留。

`fmt`、`strconv`、`os` 还有成员级改名，完整内容见内置表或 [docs/spec/itsmygo.md](docs/spec/itsmygo.md)。

## 查询规则

```bash
fgo explain Text.ToInteger
```

输出示例：

```text
Text.ToInteger
  Go: strconv.Atoi
  Package: strconv = Text (builtin/strconv.itsmygo:3)
  Rule: Atoi = ToInteger (builtin/strconv.itsmygo:4)
```

```bash
fgo explain Text.ParseInt
```

输出会说明该正式名没有改名。

## 生成 API 文档

在独立 FGO 项目根执行：

```bash
fgo apidoc .
```

会读取项目的有效 itsmygo 表（内置表加上项目 `.fgo/itsmygo/` 覆盖表），为每个包生成一个页面，并写入：

```text
.fgo/docs/index.html
.fgo/docs/style.css
.fgo/docs/packages/<Go 导入路径>.html
```

包页面按当前有效映射显示 FGO 包名、成员主名和别名，并与 Go 原名、Go 导入路径、映射规则和来源对照；函数和方法列出 Go 声明、拆分后的参数与返回值、同名声明（重载）区，以及来自 Go `go/doc` 的文档注释和官方示例。页面明确区分 FGO 生成的映射/结构化信息和来自 Go 工具链的文档内容：标准库标为 Go 官方文档，项目或第三方包标为 Go 源码文档。

生成的页面使用 Tailwind CSS 工具类，`style.css` 是 fgo 内嵌的预编译 Tailwind 构建，生成文档时直接复制，不依赖 CDN。顶部导航栏固定在页面顶部，包含返回索引的链接、所属项目和打开 `fgo.vot.moe` 的 FGO 写法文档链接。

Go 声明、签名、示例以及 Go 文档注释中的代码块会在生成阶段使用 `go/scanner` 做语法高亮，高亮样式同样包含在内嵌的 Tailwind CSS 中，不依赖前端脚本、CDN 或第三方 Go 依赖。

文档内容由当前调用的 Go 工具链源码生成，并在页面记录 Go 版本；不依赖网络或静态快照。Go 没有函数重载，重载区会列出同一包内同名多声明的情况并用接收者区分。类型方法名不由 itsmygo 映射，保持 Go 原名并会在页面说明。输出目录 `.fgo/docs/` 会在每次生成时整体替换；任一包加载失败时保留旧文档并返回错误。

生成时终端会提示：`.fgo/docs/` 包含当前 Go 工具链中标准库源码与示例的版权内容，请勿直接分发文档成品；如需分享，请保留相关版权声明并注明 The Go Authors 与 BSD-3-Clause 许可。

生成的 `.fgo/docs/LICENSE` 随文档一起输出，汇总了 Go 标准库文档、TDesign Icons（新标签页打开图标）和 Tailwind CSS 的许可文本。顶部导航栏的“FGO 写法文档”链接带下划线和外部打开图标；中文项目打开 `https://fgo.vot.moe/`，英文项目（`language: en`）打开 `https://fgo.vot.moe/en/`。

加上 `--host` 会在生成并覆盖 `.fgo/docs/` 后启动一个内置的 Go 标准库 `net/http` 静态文件服务器，不需要 Node.js 或 Express：

```bash
fgo apidoc . --host
fgo apidoc . --host=127.0.0.1:9000
```

默认监听 `127.0.0.1:3080`，端口被占用时会自动依次尝试后续端口，并打印可直接点击的实际访问链接；按 `Ctrl+C` 停止。`--host=:0` 会由系统分配空闲端口。页面 `<title>` 和顶部导航栏都显示项目根目录名（`.fgo/` 所在文件夹的名称），便于多个项目同时预览时区分标签页。服务只提供刚生成的 `.fgo/docs/` 文件。

## `.gengo` 工作方式

每次构建会：

1. 把项目树复制到临时影子目录。
2. 复制并修正 `go.mod`、`go.sum`；相对 `replace` 路径改为绝对路径。
3. 为每个 `.fgo` 生成 Go 文件，注入 `//line` 指回源文件。
4. 为带有 itsmygo 表的包生成 wrapper 包到 `fgo_std/<import path>/wrap.go`；没有表的包保持原生 import。
5. 在 `.gengo` 内执行 `go build` / `go test`；`fgo run` 使用 build + exec，保证程序工作目录正确。
6. 用 `.fgo_shadow` 标记该目录可安全删除。

`.gengo` 是构建产物，不要手改，也不要提交。`.fgo/docs/` 等 `.fgo` 下的生成物也不应提交；`fgo init` 的默认 `.gitignore` 会忽略 `.gengo/` 和 `.fgo/*`，但显式保留用户定义的 `.fgo/itsmygo/`；位于项目根目录的 `fgo.json` 不受影响。

`fgo_std` 是 `.gengo` 的保留顶层目录；源项目根目录不能有任何名为 `fgo_std` 的条目（大小写不敏感）。

## 当前限制

- 类型方法名不重命名；包级符号可以。
- 泛型函数通过转发 wrapper 支持；泛型类型别名暂不支持。
- 内置表只覆盖标准库；项目表可以覆盖内置规则，也可以为能被 `go list` 解析的自定义包新增表。
- 点导入（`.`）不做成员改名；空导入和点导入保持原 import path。
- `go.work` 在影子构建中被关闭（`GOWORK=off`）。
- `.fgo` 文件名级构建约束不保留；请用 `//go:build` 原样块。
- 可变包级变量（如 `OS.Output` / `OS.Input` / `OS.ErrorOutput`）在 wrapper 中是快照。
- 不支持嵌套模块（会被跳过并警告）。
- 原生任务脚本不提供 watch/自动重启/HMR。
- 原样块内容由用户保证是合法 Go。

## 文档站

`docs/` 内置 VitePress 文档站，包含完整差异说明、语法文档和规范：

```bash
cd docs
npm install
npm run docs:dev
```

构建静态站点：

```bash
npm run docs:build
npm run docs:preview
```

站点入口：`docs/index.md`；配置：`docs/.vitepress/config.mts`。指南位于 `docs/guide/`，规范位于 `docs/spec/`。

## 研究记录

`atlas/` 记录文档代码高亮与补全的选型研究：

- [atlas/README.md](atlas/README.md)
- [atlas/research.md](atlas/research.md)
- Shiki 原型：[atlas/shiki](atlas/shiki)

## 仓库结构

```text
cmd/fgo/                 CLI 入口
internal/cli/            命令实现
internal/dialect/        let、关键字、原样块
internal/itsmygo/        对照表解析、合并、libc 计划
internal/itsmygo/builtin 内置标准库表
internal/wrapgen/        wrapper 包生成
internal/transpile/      import、限定符、成员名转译
internal/goload/         模块感知的 go/types 导入器
internal/shadow/         .gengo 影子模块
internal/gotool/         go 命令与 build+exec
example/doc-startup/     实践教程第一部分分章示例项目
example/chat-room/       实践教程第二部分命令行聊天室项目
example/chat-web/        实践教程 Web 应用（后端 + Web 服务器）
docs/index.md            文档站首页
docs/guide/              指南：入门、语法、示例
docs/spec/               规范：方言、类型、itsmygo、任务脚本
docs/playground.md       Playground 页面
docs/.vitepress/         VitePress 文档站配置
atlas/                   文档高亮与补全研究
```

## 测试

```bash
go test ./...
```

集成测试会创建临时 FGO 项目，实际执行 go build/run/test，并检查 wrapper 与转译结果。
