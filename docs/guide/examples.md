# 示例

下面的片段都是完整的 `main` 包，可以放进 `.fgo` 文件直接运行（需要先在项目中准备好 `go.mod` 和 `fgo.json`）。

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

```text
examples/hello/      raw block、catch/predict、标准库映射
examples/formal/     类型、解构、结构体、using
examples/predict/    predict 捕获 panic
demo/                最小 go tool 示例
```

运行：

```bash
cd examples/formal
go tool fgo run .

cd examples/predict
go tool fgo run .

cd demo
go tool fgo run .
```

`examples/hello` 没有声明 `tool` 指令，使用全局安装的 `fgo` 运行：

```bash
cd examples/hello
fgo run .
```
