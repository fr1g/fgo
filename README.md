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

仓库里还有已经配置好 `go tool` 的示例：

```bash
cd demo
go tool fgo run .

cd examples/formal
go tool fgo run .
```

它们不需要全局安装 fgo，也不需要 `../../fgo`，详见 [demo/README.md](demo/README.md) 和 [examples/formal/README.md](examples/formal/README.md)。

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

`main.fgo` 默认内容：

```go
package main

import "fmt"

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

如果函数只返回 `error`，没有额外的普通返回值，可以省略 `let`：

```fgo
catch useFunction() as err {
    panic(err)
}
```

会转译为：

```go
if err := useFunction(); err != nil {
    panic(err)
}
```

规则：

- `catch` 有两种形式：
  - `let value = f()` 后紧跟 `catch value as err { ... }`：要求 `catch` 紧跟在只声明一个变量的 `let` 之后，绑定名与 `let` 变量名一致，表达式假定返回 `(value, error)`。
  - `catch <表达式> as <错误名> { ... }`：用于只返回 `error` 的方法或函数调用，不需要前面的 `let`，生成 `if <错误名> := <表达式>; <错误名> != nil { ... }`；错误变量只在该 catch 块内可见。
- catch 头必须在同一行，`{` 不能换行。
- 错误变量不能是 `_`，也不能与绑定变量同名；表达式形式还必须提供非空表达式。
- 错误变量与 let 变量在绑定形式中一样在当前作用域可见，catch 之后仍可使用；表达式形式的错误变量作用域限于 catch 块。
- catch 块只在错误非 nil 时执行；若它正常结束，执行继续，绑定形式的 value 可能是零值。
- 不支持 `if`/`for`/`switch` 初始化语句中的 `let` 接 catch。

`catch` 是上下文关键字；只有在 catch 头部形式中才被识别，普通变量名 `catch` 仍可用。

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
- 只支持 `let name = a ?? b` 和 `name = a ?? b`。不支持 `var` 声明、函数参数、`return`、`if` 条件或嵌套表达式中的 `??`。
- 单条语句只能有一个 `??`，两侧表达式都不能为空，语句必须独立占一行。
- 底层生成语句级 `if`，因此不支持把 `??` 用在需要单个表达式的上下文中。

### 三元表达式

FGO 的三元表达式只支持带显式类型的单变量 `var` 声明的初始化器：

```fgo
var string a = isN ? "b" : "c"
var count: int = flag ? compute() : 0
```

生成（保持单行）：

```go
var a string; if isN { a = "b" } else { a = "c" }
var count int; if flag { count = compute() } else { count = 0 }
```

规则：

- 转译期捕获四个部分：布尔条件、显式值类型、true 分支值、false 分支值。
- 支持 `var <类型> <变量> = <条件> ? <true值> : <false值>` 和 `var <变量>: <类型> = ...` 两种声明写法；只支持单个变量和显式类型。
- 必须在独立的单行 `var` 声明中作为完整初始化器使用；不支持 `let`/`const`、对已有变量的赋值、嵌套三元表达式，也不支持放进函数参数、`return` 或 `if` 条件等表达式位置。
- 条件先求值，只执行命中的分支并赋值，保持短路语义；`?` 前、`?` 与 `:` 之间、`:` 后都必须非空。
- 括号、方括号、花括号内部可以包含普通表达式和其中的冒号（例如 map/结构体字面量、切片），但不能包含嵌套 `?`。
- 生成的名字和类型会继续经过后续 FGO 预处理（例如 `T[]` 类型语法和 `null` 转换）。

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
  - `return value`：`throws` 函数省略 error 占位值时，转译期只改写该 `return` 语句并补 `, nil`（`return value` -> `return value, nil`；多普通返回值 `return a, b` -> `return a, b, nil`）。
  - `return value, err` / `return value, null`：显式返回 error，转译期不改写。
  - `return from <表达式>`：用于透传另一个调用的全部返回值（包括 error），如 `return from Text.ToInteger(text)`；转译期去掉 `from`，不补 `, nil`。**所有多返回值透传都必须使用 `return from`**，不能依赖普通 `return` 隐式透传。
  - 裸 `return`、只返回 error 的函数和函数签名保持不变；普通 `return` 的表达式数量不合法时会给出诊断并提示使用 `return from`。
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
fgo clean                                         删除带标记的 .gengo
fgo install [--dir dir] [--no-path]               安装 fgo 到 ~/.fgo 并配置 PATH
fgo uninstall [--dir dir] [--no-path]             卸载 fgo 并清理 PATH
fgo version                                       版本信息（含编译时间戳）
```

全局参数：

```text
--root <dir>      指定项目根
--itsmygo <dir>   指定项目覆盖表目录
--gengo <dir>     指定 .gengo 位置
-v, --verbose     输出额外信息
```

构建 flags 首版建议通过 `GOFLAGS` 传入，例如：

```bash
GOFLAGS=-race fgo run .
```

`fgo build -o path` 中的 `path` 会相对调用者目录解析。未指定 `-o` 时，`go build` 的默认产物落在 `.gengo` 中调用目录的镜像目录；日常产出二进制建议用 `fgo run build` 或显式 `-o`。

构建摘要与 warning 输出到 stderr；`fgo -v run` 会在 stdout 额外打印 `prepared ...` 信息。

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
- `fgo init` 会自动生成 `dev`、`build`、`test` 任务，并忽略 `.gengo/` 与 `/app`。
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
        return commandspell.Greet() + "!"
    }
}
```

## itsmygo 对照表

对照表方向是 `Go 原名 = FGO 新名`：

```text
*.Println = *.PrintLine
strings = String
strconv = Text
Atoi = ToInteger
Itoa = ToString
```

- 一行一条规则，换行敏感。
- 支持 `//` 行内注释、空行、CRLF。
- `*` 可作为包限定符通配。
- 表文件路径镜像 Go import path：`net/http.itsmygo`、`path/filepath.itsmygo`。
- 内置表位于 `internal/itsmygo/builtin/`。
- 项目覆盖表位于项目根 `itsmygo/`，同路径文件会合并，项目规则优先。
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
| bufio | BufferedIO |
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

## `.gengo` 工作方式

每次构建会：

1. 把项目树复制到临时影子目录。
2. 复制并修正 `go.mod`、`go.sum`；相对 `replace` 路径改为绝对路径。
3. 为每个 `.fgo` 生成 Go 文件，注入 `//line` 指回源文件。
4. 为带有 itsmygo 表的包生成 wrapper 包到 `fgo_std/<import path>/wrap.go`；没有表的包保持原生 import。
5. 在 `.gengo` 内执行 `go build` / `go test`；`fgo run` 使用 build + exec，保证程序工作目录正确。
6. 用 `.fgo_shadow` 标记该目录可安全删除。

`.gengo` 是构建产物，不要手改，也不要提交。`fgo init` 会自动把 `.gengo/` 加入 `.gitignore`。

`fgo_std` 是 `.gengo` 的保留顶层目录；源项目根目录不能有任何名为 `fgo_std` 的条目（大小写不敏感）。

## 当前限制

- 类型方法名不重命名；包级符号可以。
- 泛型函数通过转发 wrapper 支持；泛型类型别名暂不支持。
- 内置表只覆盖标准库；项目表可以覆盖内置规则，也可以为能被 `go list` 解析的自定义包新增表。
- 点导入（`.`）不做成员改名；空导入和点导入保持原 import path。
- `go.work` 在影子构建中被关闭（`GOWORK=off`）。
- `.fgo` 文件名级构建约束不保留；请用 `//go:build` 原样块。
- 可变包级变量（如 `OS.Stdout`）在 wrapper 中是快照。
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
examples/hello/          示例项目
demo/                    最小 go tool 示例
examples/formal/         类型语法综合示例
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
