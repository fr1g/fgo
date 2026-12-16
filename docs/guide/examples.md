# 示例

下面的片段都是完整的 `main` 包，可以放进 `.fgo` 文件直接运行（需要先在项目中准备好 `go.mod` 和 `fgo.json`）。

::: warning 关于模式
这些示例沿用 `wild` 的写法：有的用 Go 原生 `import`，却调用 FGO 正式成员名。它们不能原样放进 `pure` 项目。 **「纯」** 模式需要 FGO 导入和明确的成员规则，见[标准库映射](/guide/stdlib)与[实践教程](/guide/tutorial/)。
:::

## Hello

```fgo
package main

import "fmt"

function main() {
    let message = "Hello, FGO!"
    Format.PrintLine(message)
}
```

## 类型与解构

```fgo
package main

import "fmt"

type Item struct {
    Name:  string
    Count: int
}

const [prefix, suffix]: string = ["[", "]"]

function build() returns (items: Item/[]) {
    return Item/[]{
        Item{Name: "alpha", Count: 2},
    }
}

function main() {
    let [index, limit] = [0, 2]
    let items = build()
    let fixed = int[2]{1, 2}
    let values = int/[]{index, limit}
    Format.PrintLine(prefix+items[index].Name+suffix, fixed, values)
}
```

## 泛型

```fgo
package main

import "fmt"

type Box<T: any> struct {
    Value: T
}

function identity<T: any>(value: T) returns (out: T) {
    out = value
    return
}

function main() {
    let box = from Box<int>{Value: 42}
    let same = from identity<int>(box.Value)
    var nested: from Box<(Box<int>)> = from Box<(Box<int>)>{Value: box}
    _ = nested
    Format.PrintLine(box.Value, same)
}
```

嵌套泛型参数需要一层圆括号，写成 `Box<(Box<int>)>`；无括号的 `Box<Box<int>>` 会被当作 `>>` 报错。

## 错误处理

```fgo
package main

import (
    "fmt"
    "strconv"
)

function parse(text: string) returns (value: int) throws err {
    let parsed, parseErr = Text.ToInteger(text)
    value = parsed
    err = parseErr
    return
}

function main() {
    let value = parse("42")
    catch value as numberErr {
        panic(numberErr)
    }
    Format.PrintLine(value)
}
```

## 仓库内示例

与[实践教程](/guide/tutorial/)逐章对应的独立项目位于 `example/doc-startup/`：

```text
example/doc-startup/01-hello-world/
example/doc-startup/02-standard-input/
example/doc-startup/02-standard-input-scan/
example/doc-startup/02-standard-input-scan-go/
example/doc-startup/03-functions/
example/doc-startup/04-site-config/
example/doc-startup/05-check-config/
example/doc-startup/06-http-server/
example/doc-startup/07-web-page/
example/doc-startup/08-final-server/
```

第 1 到第 8 章各是一个独立 FGO 项目，已经配置好 `go tool`，在仓库根运行：

```bash
cd example/doc-startup/01-hello-world
go tool fgo run .

cd ../08-final-server
go tool fgo run .
```

也可以使用全局安装的 `fgo run .`。第 7、8 章的样式由 Tailwind CSS Play CDN 提供，预览样式需要网络。

`02-standard-input-scan/` 是第 2 章的 `Format.Scan` + `out` 扩展 FGO 项目；`02-standard-input-scan-go/` 是同一过程的普通 Go 对照程序，使用 `go run .` 运行。

第二部分（第 9 到第 14 章）的完整项目位于 `example/chat-room/`，是一个使用邀请码加入、支持多客户端广播和 UTF-8 文本的内网命令行聊天室：

```bash
cd example/chat-room
go tool fgo run . -- serve 9000 secret
```

另开一个终端加入：

```bash
go tool fgo run . -- join 127.0.0.1:9000 secret alice
```

项目使用 **「纯」** 模式，所需标准库成员通过 `.fgo/itsmygo/` 声明；完整说明见[第 14 章](/guide/tutorial/14-chat-room)。

第 15 章把聊天室扩展成由后端和 Web 服务器组成的 Web 应用，项目位于 `example/chat-web/`。安装全局 `fgo` 后可以直接在该目录启动两个子项目：

```bash
# 终端 1：REST + WebSocket 后端
cd example/chat-web
fgo run ./backend -- 9000 secret

# 终端 2：静态 Web 服务器
cd example/chat-web
fgo run ./web -- 8080
```

`fgo run ./backend` 和 `fgo run ./web` 会自动识别各自的 `go.mod` / `fgo.json` 项目根并切换到该目录运行；也可以分别进入子目录使用 `go tool fgo run . -- ...`。

浏览器打开 `http://localhost:8080/`，在页面上填写后端地址（如 `127.0.0.1:9000`）、邀请码 `secret`、名字和房间名后登录并加入聊天室。后端在另一台机器时填写该机器的 IP 和端口，也可以打开 `http://localhost:8080/?server=192.168.1.20:9000` 自动填入；成功登录后会记住该地址。完整说明见[第 15 章](/guide/tutorial/15-web-chat)。

每个示例项目都带有对应的 `.gitignore`：忽略 `.gengo/`、`/app` 以及 `.fgo/*`，并保留 `.fgo/itsmygo/`；根目录 `fgo.json` 不受影响。
