# 标准库映射

FGO 通过 itsmygo 表把标准库（以及项目自定义包）的 API 拉直成 formal 命名。内置表覆盖 25 个常见标准库包，完整映射见 [itsmygo 对照表规范 §4](/spec/itsmygo)。

## 包名

下面是常用示例，不是完整列表：

| Go | FGO |
|---|---|
| `fmt` | `Format` |
| `strings` | `String` |
| `strconv` | `Text` |
| `os` | `OS` |

示例：

```fgo
import "fmt"
import "strconv"
import "strings"

Format.PrintLine(String.ToUpper("fgo"))
Text.ToInteger("42")
```

## 成员名

只改缩写、怪大小写或语义不清的名字；已符合 formal 要求的名字保留。`core.itsmygo` 还定义了跨包的全局规则，例如 `*.Println = *.PrintLine`、`*.Printf = *.PrintFormat`，所以 `log.PrintLine`、`log.FatalFormat` 也可用。规则也可以用 `+=` 创建别名（保留原名并生成别名包装，所有模式下原名和别名都可用）。

```fgo
fmt.Println      -> Format.PrintLine
fmt.Sprintf      -> Format.FormatText
fmt.FormatString -> Format.FormatString
strconv.Atoi     -> Text.ToInteger
strconv.Itoa     -> Text.ToString
strconv.ParseInt -> Text.ParseInt
strings.ToUpper  -> String.ToUpper
os.RemoveAll     -> OS.RemoveAll
```

## 标准输入助手

`Format.ReadLine` 是 FGO 内置的提示输入助手，读取标准输入一整行并返回 `(string, error)`：

```fgo
let input = Format.ReadLine("Please input your Code: ")
catch input as inputError {
    Format.PrintLine(inputError)
}
```

可选传入一个提示字符串；它不是 Go `fmt` 的成员，在三种用户模式下都可用。

## 两种写法

在 FGO 源码中：

```fgo
Format.PrintLine("hello")
fmt.Println("hello")
```

都能被识别，但推荐 FGO 名称。导入仍使用真实路径：

```go
import "fmt"
```

也可以使用 FGO 包名导入：

```fgo
import {
    Format,
    String,
    @"strconv",
}
```

## 直接 import wrapper

::: warning
生成的 wrapper 位于 `.gengo/fgo_std/...`，其 import path 是 `<module>/fgo_std/...`；不要在源码中直接 import。
:::

不要写：

```go
import "example.com/app/fgo_std/fmt"
```

注意这是生成的 wrapper import path；`.gengo` 只是磁盘上的影子目录，不是 import path 的一部分。wrapper 应该由工具生成。

## 命名冲突

新名称与现有正式名称冲突时，改新名称，不重命名原本合格的 API。例如 `Atoi` 改用 `ToInteger`，保留 `ParseInt`；`Sprintf` 改用 `FormatText`，保留 `FormatString`。

FGO 包名必须在所有表中全局唯一；同一个包可以用显式 import 别名区分原始 Go 包名冲突，但别名不能解决 FGO 包名重复。项目表可以覆盖内置规则，也可以为自定义包新增表，详见 [itsmygo 对照表规范](/spec/itsmygo)。
