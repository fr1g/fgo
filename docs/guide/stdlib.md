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
import {
    Format,
    String,
}

Format.PrintLine(String.ToUpper("fgo"))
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

可选传入一个提示字符串；它不是 Go `fmt` 的成员，在三种用户模式下都可用。完整可运行示例见[实践教程第 2 章](/guide/tutorial/02-standard-input)。

## 模式与导入

源码里能写哪种导入、能用哪些名字，取决于项目的用户模式：

| 模式 | 导入形式 | 可用的包名和成员名 |
|---|---|---|
| `wild` | Go 原生 `import "fmt"` 与 FGO `import { Format }` 均可 | Go 原名和 FGO 正式名均可识别 |
| `learner` | 与 `wild` 相同，保留兜底能力 | 与 `wild` 相同；使用 FGO 语法糖时会提示 Go 中的对应写法 |
| `pure` | 只允许 `import { Format }` 这类 FGO 导入，支持 `Package as Alias`；不接受原生路径 | 只允许有明确 FGO 命名规则的名称，包装包也只导出这些成员 |

**「纯」** 模式下，前面几节的示例应使用 FGO 包名导入：

```fgo
import {
    Format,
    String,
}

Format.PrintLine(String.ToUpper("fgo"))
```

不能把 `import "fmt"`、`@"strconv"` 或字符串路径放进 **「纯」** 模式项目的导入列表，也不能在 **「纯」** 模式里使用 `fmt.Println`。`learner` 模式虽然接受 Go 风格的回退写法，但会输出警告，把 FGO 语法糖和 Go 写法的差异列出来。三种模式的完整规则见[方言规范的用户模式](/spec/index)。

## 内置表里没有的 API

内置表覆盖的是常用名字，不是每个标准库包的全部成员。例如 `net/http` 的内置表只有包名规则 `http = HTTP`，没有给 `ListenAndServe`、`FileServer` 这些成员命名。 **「纯」** 模式的包装包只导出有明确规则的成员，因此直接写 `HTTP.ListenAndServe` 会被拒绝。

这时在项目的 `.fgo/itsmygo/` 下增加对应导入路径的对照表，为用到的成员指定 FGO 名称即可，不需要切回 `wild`。例如 `.fgo/itsmygo/net/http.itsmygo`：

```text
ListenAndServe = Listen
FileServer = ServeFiles
Dir = Directory
```

之后源码使用右侧的 FGO 名：

```fgo
HTTP.Listen("localhost:8080", HTTP.ServeFiles(HTTP.Directory("web")))
```

右侧名称由项目自己确定，不是标准库或内置表预定义的，所以必须和对照表保持一致。同一包内新名字不能和已有成员冲突，例如这里使用 `Listen` 而不是 `Serve`，因为 `net/http` 本身已经有 `Serve`。项目表的格式和加载规则见[ itsmygo 对照表规范](/spec/itsmygo)，完整可运行示例见[实践教程第 6 章](/guide/tutorial/06-http-server)。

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
