# 示例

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
function identity<T: any>(value: T) returns (out: T) {
    out = value
    return
}

function main() {
    let value = from identity<int>(42)
    var nested: from Box<(Box<int>)> = from Box<(Box<int>)>{}
    _ = value
    _ = nested
}
```

## 错误处理

```fgo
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
examples/hello/     基础 Hello World
examples/formal/    类型、解构、结构体、using
demo/               最小 go tool 示例
```

运行：

```bash
cd examples/formal
go tool fgo run .
```
