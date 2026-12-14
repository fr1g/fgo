# 标准库映射

FGO 通过 itsmygo 表把标准库 API 拉直成 formal 命名。

## 包名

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

只改缩写、怪大小写或语义不清的名字；已符合 formal 要求的名字保留。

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
`.gengo/fgo_std/...` 是生成物，不应在源码中直接 import。
:::

不要写：

```go
import "example.com/app/fgo_std/fmt"
```

wrapper 是 `.gengo` 生成物，应该由工具生成。

## 命名冲突

新名称与现有正式名称冲突时，改新名称，不重命名原本合格的 API。例如 `Atoi` 改用 `ToInteger`，保留 `ParseInt`；`Sprintf` 改用 `FormatText`，保留 `FormatString`。
