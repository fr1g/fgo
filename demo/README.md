# 最小 FGO Hello World

这是一个最小可运行的 FGO 项目，演示从零写一个 Hello World 并运行。

## 文件

```text
demo/
├── go.mod
├── fgo.json
├── .gitignore
└── main.fgo
```

`go.mod` 通过 `tool` 指令把 FGO 工具声明为项目工具，并用相对 `replace` 指向仓库根目录的 FGO 源码。这样不需要把 `fgo` 二进制放进项目，也不需要 `../../fgo`。

## main.fgo

```go
package main

import (
	"fmt"
	"strconv"
)

@`
// Raw Go is preserved exactly and can use the original fmt import.
func shout(text string) string {
	fmt.Println("raw:", text)
	suffix := " again!"
	return text + suffix
}
`@

function parseInteger(text string) returns (value int) throws parseErr {
	return from Text.ToInteger(text)
}

function main() {
	let message = "Hello, FGO!"
	Format.PrintLine(shout(message))

	let number = parseInteger("40")
	catch number as numberErr {
		panic(numberErr)
	}
	Format.PrintLine(number)
}
```

说明：

- `function` 是 FGO 的 `func` 长写形式。
- `let` 代替 `:=`。
- `Format.PrintLine` 对应 `fmt.Println`，由 FGO 的 wrapper 包提供。
- `returns (value int) throws parseErr` 会把错误结果命名为 `parseErr`，生成 `(value int, parseErr error)`；函数体可以直接使用这两个命名结果，也可以写裸 `return`。如果 `return` 只写了普通返回值，转译期会自动补 `, nil`；显式返回 error 时写完整的 `return value, err`。所有多返回值透传统一使用 `return from <表达式>`，例如 `return from Text.ToInteger(text)`，不会被补 `nil`。
- `throws` 是 FGO 签名语法，不能写进 raw block；raw block 里是原始 Go。
- `@` 原样块里的 Go 代码逐字节保留；它不参与 FGO 的名称拉直，但可以继续使用原始 import，例如 `fmt.Println`。
- 生成文件会同时保留 wrapper import 和原版 import；FGO 代码走 wrapper，原样块里的 Go 代码走原版包。
- 源文件必须是 `.fgo`，不是 `.go`。

## 运行

在 `demo` 目录执行：

```bash
go tool fgo run .
```

预期输出：

```text
raw: Hello, FGO!
Hello, FGO! again!
40
```

构建摘要会输出到 stderr，例如：

```text
generated 1 file(s), 2 wrapper package(s) in .../demo/.gengo
```

也可以使用任务脚本：

```bash
go tool fgo dev
```

构建可执行文件：

```bash
go tool fgo run build
./app
```

`build` 是内置命令，要执行 `fgo.json` 中定义的 build 任务需使用 `fgo run build`。

## 不用 go tool 的替代方式

如果本项目没有 `tool` 指令，或者你希望全局使用：

```bash
cd /Users/fr1g_ik/Documents/_private/fgo
go install ./cmd/fgo
export PATH="$(go env GOPATH)/bin:$PATH"
```

然后：

```bash
cd demo
fgo run .
```

## 生成物

`.gengo/` 是构建产物，可随时删除，已加入 `.gitignore`。项目本身不包含 fgo 工具二进制。
