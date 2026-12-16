# itsmygo 对照表规范

`itsmygo` 是 FGO 的库名称对照表系统。名字来自 “index tool of semantic yarn of GO”，也向同名作品致意。

它解决两个问题：

1. 给包和成员指定 FGO 限定符/成员名。
2. 用一个可模块化、可覆盖、可校验的目录结构维护这些规则。

## 1. 方向

规则方向：

```text
Go 原名 = FGO 新名
Go 原名 += FGO 别名
```

例如：

```text
*.Println = *.PrintLine
strings = String
strconv = Text
Atoi = ToInteger
ToUpper += Uppercase
Atoi += ParseNumber
```

- `=` 表示重命名：`Println` 是 Go 原名，`PrintLine` 是 FGO 名；`Atoi` 是 `strconv.Atoi` 的原名，`ToInteger` 是 FGO 名。
- `+=` 表示创建别名：保留 Go 原名，同时生成右侧别名包装；任何用户模式（`wild`、`learner`、`pure`）下原名和别名都可用。
- 生成 wrapper 时，`=` 右侧成为主导出名；`+=` 同时暴露原名和别名。
- 转译 FGO 源码时，`=` 的原名在 `wild` 下改写为主名，在 `pure` 下仅允许正式主名；`+=` 的原名和别名在三种模式下都可用。

## 2. 语法

### 2.1 基本形式

```text
左 = 右
左 += 右
```

- `=` 是重命名规则；`+=` 是别名规则（保留左侧原名并生成右侧别名包装）。
- 一行一条规则。
- 左右两侧是点号分隔的标识符。
- `*` 只能作为完整限定段，且左右两侧 `*` 数量必须相同。
- 成员段（最后一段）不能是 `*`。
- 首版最多一个包限定段；类型方法规则（两段以上，如 `Time.Time.Format`）暂不支持。
- `//` 开始行内注释，直到行尾。
- 空行忽略。
- 支持 CRLF。
- 换行敏感：不支持续行；一行出现多个规则是错误。
- 同一文件内重复左侧且映射不同会报错；相同映射不会重复生效。

### 2.2 包重命名

包重命名写成裸规则：

```text
fmt = Format
strings = String
strconv = Text
```

判断方式：裸规则的左侧等于该包真实 Go 包名（来自 `go/types`）时，它是一条包重命名规则。

规则按真实 Go 包名匹配，因此也能处理 import 路径与包名不一致的包；例如若为 `math/rand/v2` 建表，包规则应写 `rand = ...`。

### 2.3 成员重命名

包文件中的其他规则是成员规则：

```text
Atoi = ToInteger
Println = PrintLine
```

也可以带限定符，限定符用于阅读校验：

```text
strconv.Atoi = Text.ToInteger
fmt.Println = Format.PrintLine
```

成员规则会同时应用到：

- wrapper 生成：将 `strconv.Atoi` 暴露为 `Text.ToInteger`；
- 源码转译：`Atoi` 和 `ToInteger` 都可用，最终都指向 wrapper 的 `ToInteger`。

### 2.4 全局规则

只有表目录顶层的 `core.itsmygo` 是全局规则文件，只能写 `*.Member = *.Member` 或 `*.Member += *.Member`。嵌套的 `net/core.itsmygo` 是普通包表。

```text
*.Println = *.PrintLine
*.Printf = *.PrintFormat
*.Errorf = *.ErrorFormat
```

这些规则对所有被 wrapper 覆盖的包生效；包内没有对应符号时跳过。包表里也可以写 `*.Member = *.Member`，但它只作用于该表对应的包。

### 2.5 别名规则（`+=`）

```text
ToUpper += Uppercase
Atoi += ParseNumber
```

- `+=` 保留左侧 Go 原名并生成右侧别名包装；任何模式下原名与别名都能在 FGO 源码中使用。
- 例如 `strings.ToUpper += Uppercase` 会让 wrapper 同时导出 `ToUpper` 和 `Uppercase`，`String.ToUpper` 与 `String.Uppercase` 都可用。
- 可以对同一原名叠加多条 `+=` 生成多个别名。
- `+=` 也可以与同名的 `=` 规则并存：`=` 决定主名，`+=` 额外保留原名并追加别名，例如 builtin 的 `Atoi = ToInteger` 加上项目规则 `Atoi += ParseNumber` 后，wrapper 导出 `ToInteger`、`Atoi`、`ParseNumber`。
- 全局规则也支持别名：`*.Old += *.New`。
- 别名、主名和保留原名必须都是合法导出标识符；别名与同包其他导出、原始 Go 符号或已有 FGO 名称冲突时会报错。
- `+=` 不支持包重命名规则；包级别名请在 FGO 源码中使用 `import { Package as Alias }`。

## 3. 目录对应

表文件路径镜像 Go import path：

```text
internal/itsmygo/builtin/core.itsmygo
internal/itsmygo/builtin/fmt.itsmygo
internal/itsmygo/builtin/strings.itsmygo
internal/itsmygo/builtin/strconv.itsmygo
internal/itsmygo/builtin/net/http.itsmygo
internal/itsmygo/builtin/path/filepath.itsmygo
```

项目覆盖表统一放在项目根的 `.fgo/itsmygo/` 下，加载时会递归扫描该目录中的所有 `.itsmygo` 文件：

```text
<项目根>/.fgo/itsmygo/core.itsmygo
<项目根>/.fgo/itsmygo/fmt.itsmygo
<项目根>/.fgo/itsmygo/strconv.itsmygo
<项目根>/.fgo/itsmygo/net/http.itsmygo
```

源码中的内置预设仍位于 `internal/itsmygo/builtin/` 并通过编译内嵌加载，不随项目表目录变化，也不会因为项目表存在而改变。项目表只会在内置预设之上追加或覆盖规则。

加载顺序：

1. 内置表（priority 0）。
2. 项目表（priority 1）。

同名 import path 的表会合并，优先级从低到高是：

1. 内置 `core.itsmygo` 全局规则。
2. 项目 `core.itsmygo` 全局规则。
3. 内置包表规则。
4. 项目包表规则。

包表规则总是优先于全局规则；要覆盖某个包的成员，写在该包自己的表里，而不是只改 `core.itsmygo`。同一左侧的冲突按优先级选择；不同左侧映射到同一最终名字时不会被优先级解决，而是直接报唯一性错误。

`--itsmygo <dir>` 可以把项目覆盖表目录指到别处；未指定时默认使用 `.fgo/itsmygo/`。

### 3.1 覆盖示例

只想把 `strconv.Atoi` 改成 `AsInteger`：

```text
// <项目根>/.fgo/itsmygo/strconv.itsmygo
strconv = Text
Atoi = AsInteger
```

如果要保留内置的 `Itoa = ToString`，不需要重复写；项目表与内置表合并。

如果项目规则制造冲突，例如：

```text
Atoi = ParseInt
```

会报错，因为 `strconv.ParseInt` 已存在且正式；最终名字 `ParseInt` 会同时属于两个符号。

### 3.2 自定义包表

表路径同样镜像 import path。项目内包也可以建表：

```text
<项目根>/.fgo/itsmygo/example.com/app/lib.itsmygo
```

```text
mylib = MyLib
Greet = SayHello
```

前提是 `go list` 能解析该 import path。构建时会生成 `.gengo/fgo_std/example.com/app/lib/wrap.go`，`MyLib.SayHello` 即可在 FGO 源码中使用。

## 4. 当前内置覆盖

内置表覆盖 25 个高频标准库包。`strings -> String`、`strconv -> Text` 是临时映射，后续只改表即可调整。

| Go import path | FGO 限定符 |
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

### 4.1 `core.itsmygo`

```text
*.Println = *.PrintLine
*.Printf = *.PrintFormat
*.Errorf = *.ErrorFormat
*.Fatalln = *.FatalLine
*.Fatalf = *.FatalFormat
*.Panicln = *.PanicLine
*.Panicf = *.PanicFormat
```

### 4.2 `fmt.itsmygo`

```text
fmt = Format
Printf = PrintFormatted
Println = PrintLine
Errorf = ErrorFormatted
Sprintf = FormatText
Sprint = FormatValue
Sprintln = FormatLine
Fprintf = WriteFormatted
Fprint = Write
Fprintln = WriteLine
Scanf = ScanFormatted
Scanln = ScanLine
Scan = Scan
Sscan = CollectTextParsed
Sscanf = CollectTextFormattedParsed
Sscanln = CollectTextLineParsed
Fscan = ReaderScan
Fscanf = ReaderScanFormatted
Fscanln = ReaderScanLine
Appendf = AppendFormatted
Appendln = AppendLine
```

保留：`fmt.Print`、`fmt.Append`、`fmt.FormatString` 等正式名。`fmt.Scan` 的原名本身也符合 formal 要求，并在表中以 `Scan = Scan` 显式登记，因此 **「纯」** 模式可以直接使用 `Format.Scan`。

注意：`Format.ReadLine` 是 FGO 内置的提示输入助手（由 wrapper 生成，不是 Go `fmt` 的成员），在三种用户模式下都可用，详见[方言规范](/spec/index)。

### 4.3 `strings.itsmygo`

```text
strings = String
```

`ToUpper`、`ToLower`、`Fields`、`Split` 等已符合 formal 要求，不改。

### 4.4 `strconv.itsmygo`

```text
strconv = Text
Atoi = ToInteger
Itoa = ToString
```

保留：`strconv.ParseInt`、`strconv.FormatInt`、`strconv.ParseFloat`、`strconv.FormatFloat`、`strconv.Quote` 等。

### 4.5 `os.itsmygo`

```text
os = OS
Stdin = Input
Stdout = Output
Stderr = ErrorOutput
Getenv = GetEnvironmentVariable
Setenv = SetEnvironmentVariable
LookupEnv = LookupEnvironmentVariable
Environ = EnvironmentVariables
Mkdir = CreateDirectory
MkdirAll = CreateDirectories
MkdirTemp = CreateTemporaryDirectory
CreateTemp = CreateTemporaryFile
Getwd = GetWorkingDirectory
Chdir = ChangeDirectory
Getpid = GetProcessId
```

保留：`os.RemoveAll`、`os.Remove`、`os.ReadFile`、`os.WriteFile`、`os.Open`、`os.Create`、`os.Rename`、`os.Stat` 等。

其余包首版只做包名拉直；成员规则可以纯数据扩展。

## 5. 命名冲突处理

原则：先看原 API 语义；已符合 formal 要求的名字保持不动；只给非正式名换短而清晰的新名；冲突时改非正式名，绝不重命名正式 API。

| 冲突 | 处理 |
|---|---|
| `Atoi = ParseInt` 与 `strconv.ParseInt` 冲突 | 保留 `ParseInt`；`Atoi = ToInteger`（备选 `ParseInteger`、`AsInteger`） |
| `Itoa = FormatInt` 与 `strconv.FormatInt` 冲突 | 保留 `FormatInt`；`Itoa = ToString` |
| `Sprintf = FormatString` 与 `fmt.FormatString` 冲突 | 保留 `FormatString`；`Sprintf = FormatText` |
| 改名后与同包未改名符号重名 | 最终名字唯一性校验报错；改非正式名 |
| 两条规则映射到同一新名 | 唯一性校验报错 |
| 两个包接受同一 FGO 限定符 | 转译时报错；别名无法解决，必须修改对照表使限定符唯一 |

`fgo explain` 可以查询任意规则：

```text
$ fgo explain Text.ToInteger
Text.ToInteger
  Go: strconv.Atoi
  Package: strconv = Text (builtin/strconv.itsmygo:3)
  Rule: Atoi = ToInteger (builtin/strconv.itsmygo:4)

$ fgo explain Text.ParseInt
Text.ParseInt
  Go: strconv.ParseInt
  Package: strconv = Text (builtin/strconv.itsmygo:3)
  Rule: none (formal name kept)

$ fgo explain Text.Atoi
Text.Atoi was renamed to Text.ToInteger
  Rule: Atoi = ToInteger (builtin/strconv.itsmygo:4)
```

## 6. Wrapper 如何消费表

- 对每个被 import 且带有 itsmygo 表的包，读取合并后的表；没有表的包保持原生 import。
- 读取真实 Go 包导出符号（`go/types`）。
- 对每个导出符号计算最终 FGO 名：有规则用右侧，无规则用原名。
- 生成 `.gengo/fgo_std/<import path>/wrap.go`：
  - 非泛型函数：`var NewName = src.OrigName`。
  - 泛型函数：生成带类型参数的转发函数。
  - 类型：别名；泛型类型目前跳过并给出警告。
  - 常量、变量：重新声明；包级变量是快照，改写 wrapper 变量不会反向影响原变量。
- wrapper 内部 import 原始包，使用 `src` 别名。

转译器再把源码中的 import 路径改为 wrapper 路径，并给 wrapper 一个内部别名（如 `fgo_fmt`），避免与源码标识符冲突。

## 7. 校验

校验分两层：表语法在加载时检查，任何语法错误都会阻止构建；符号存在性和最终名字只在相关包被 plan 时检查。由于 FGO 包名导入会把所有表都 plan 一遍，一个符号错误或重名的表会导致所有裸名字导入失败；只使用原生 import 时，未被 plan 的表不会因符号问题阻止构建。

具体校验项：

- 具名规则左侧必须是包的真实导出成员。
- FGO 成员名必须是导出标识符。
- 包限定符必须是合法 Go 标识符，不能是关键字、`_`、`main`、`init`。
- 每个包的最终 FGO 名唯一。
- 方法规则、非法通配符、空规则、重复 `=` 都会报错。

内置表只覆盖标准库；项目表可以为能被 `go list` 解析的自定义包新增表，生成同样的 wrapper。

## 8. 扩展建议

- 新增成员规则优先写进对应 import path 的表文件。
- 成员名保持 PascalCase，避免缩写。
- 已经清晰的 Go 名不要为了“风格统一”而重命名。
- 如果新名与现有符号冲突，先换新名，不要动正式 API。
- 修改表后跑一次 `go test ./...`，确认符号存在性、最终名字唯一性和 wrapper 编译。
