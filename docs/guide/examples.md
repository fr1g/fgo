# 示例

下面的片段都是完整的 `main` 包，可以放进 `.fgo` 文件直接运行（需要先在项目中准备好 `go.mod` 和 `fgo.json`）。

::: warning 关于模式
这些示例沿用 `wild` 的写法：有的用 Go 原生 `import`，却调用 FGO 正式成员名。它们不能原样放进 `pure` 项目。**「纯」**模式需要 FGO 导入和明确的成员规则，见[标准库映射](/guide/stdlib)与[实践教程](/guide/tutorial/)。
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

每个示例项目都带有对应的 `.gitignore`：忽略 `.gengo/`、`/app` 以及 `.fgo/*`，并保留 `.fgo/itsmygo/`；根目录 `fgo.json` 不受影响。
