# 导入与构建

## 普通 import

```go
import "fmt"
import "net/http"
```

真实 Go import path 继续可用。没有 itsmygo 表的包会保持原生 import，不生成 wrapper。

## FGO 包名 import

```fgo
import {
    Format as F,
    BufferIO as Buffer,
    @"strconv",
}
```

- 裸名字通过 itsmygo 当前有效表解析为真实路径。
- `Package as Alias` 指定 FGO 别名，别名必须是合法标识符；原生路径也可以写成 `@"path" as Alias`。别名和原 FGO 包名都可用于限定符。
- `@"path"` 是显式原生路径；直接写 `"path"` 也可以。
- 正式导入项之间必须用逗号分隔；最后一项后可带或不带逗号，单个导入项不需要逗号。换行、空格和显式分号不能作为分隔符。
- 两种形式可以混用，重复路径会去重；同一路径使用不同别名重复导入会报错。
- FGO 包名必须在所有表中全局唯一；重复时连 import 别名也无法解决，只能修改对照表。
- 原始 Go 包名冲突（例如 `math/rand` 与 `crypto/rand`）可以用别名或 FGO 包名区分；含原样块的文件必须至少给一个 import 加显式别名。
- 未知 FGO 名会报错。裸名字解析会检查全部已加载的表，因此一个损坏或重名的表会影响所有 FGO 包名导入。

## 生成代码中的 import

源码里的 `Format`、`"strconv"` 等先解析成 `fmt`、`strconv`，随后转译器把它们改写成生成的 wrapper：

```go
import (
    fgo_fmt     "example.com/app/fgo_std/fmt"
    fgo_strconv "example.com/app/fgo_std/strconv"
)
```

原始路径只出现在源码和解析阶段。含 `@` 原样块的文件还会保留原始 import，供原样块里的 Go 代码使用。不要手动 import `<module>/fgo_std/...`。

## .gengo 影子模块

`fgo build` / `run` / `test` / `transpile` 都会重新生成项目根 `.gengo/`：

1. 复制项目树；`.fgo` 文件不直接复制。
2. 跳过硬编码目录：`.gengo` 等隐藏目录、下划线开头目录、嵌套模块。
3. 复制 `go.mod`、`go.sum`，把本地 `replace` 的相对路径改成绝对路径。
4. 为每个 `.fgo` 生成 Go 文件：`foo.fgo` → `foo_fgo.go`，`foo_test.fgo` → `foo_fgo_test.go`。
5. 为带有 itsmygo 表的包生成 wrapper：`.gengo/fgo_std/<import path>/wrap.go`。
6. 写入 `.fgo_shadow` 标记，用临时目录原子替换旧 `.gengo`。
7. `build` / `run` / `test` 在影子模块中调用 Go 工具链；`transpile` 只生成，不构建。

补充：

- 影子模块路径与原项目一致，构建时使用 `GOWORK=off`。
- 源项目根目录不能有任何名为 `fgo_std` 的条目（大小写不敏感）。
- 构建会跳过 `.gengo/`；`fgo init` 会把它加入 `.gitignore`，手工项目需要自行添加。
- `fgo clean` 只删除带 `.fgo_shadow` 标记的 `.gengo`，不会删除手工创建的目录。
- wrapper 中的包级变量是快照；泛型类型别名会跳过并给出警告。

## 用户模式与配置

项目行为由根目录 `.fgo/fgoflags`（JSON）控制：`{"mode":"pure"}`、`{"mode":"learner"}` 或 `{"mode":"wild"}`（默认；也接受 `level` 别名）。

- `wild`：保持现状，可混用 FGO 与 Go 特性。
- `pure`：只允许 FGO 形式导入和 FGO 正式名称；拒绝原生 Go 导入、`func`/`chan`、Go 原版包名/成员名；包装包只生成带明确 FGO 命名规则的符号；Go `@`...`` 原样块仅在翻译期产生警告。
- `learner`：行为不变，但翻译期对 FGO 兜底/语法糖输出 Go 注意事项警告；警告不阻止构建。

模式警告由 fgo CLI 以 `fgo: warning:` 输出到 stderr；配置损坏或模式未知会使转译失败。转译期出错时，错误位置之后会附带出错行的完整源码文本。

## 命令

全局参数必须写在子命令之前：

```bash
fgo [--root dir] [--itsmygo dir] [--gengo dir] [-v] <command> [args]
```

| 命令 | 行为 |
|---|---|
| `fgo init [dir] [--module path] [--template name]` | 按内置模板创建项目；默认 `minimal` |
| `fgo init --list-templates` | 列出内置项目模板 |
| `fgo build [go build args]` | 生成 `.gengo` 并执行 `go build` |
| `fgo run [pkg\|task] [-- program args]` | 生成、构建并运行一个包；参数匹配 `fgo.json` 任务名时执行任务 |
| `fgo run --list` | 列出 `fgo.json` 任务 |
| `fgo test [go test args]` | 生成 `.gengo` 并执行 `go test` |
| `fgo transpile` | 只生成 `.gengo`，不接受参数 |
| `<task>` | 无额外参数时，非内置任务名的简写 |
| `fgo explain <Qualifier.Member>` | 查询 itsmygo 规则 |
| `fgo clean` | 删除带标记的 `.gengo` |
| `fgo install [--dir dir] [--no-path]` | 安装当前 fgo 到 `~/.fgo`，覆盖前输出版本对比并配置用户 PATH |
| `fgo uninstall [--dir dir] [--no-path]` | 删除 fgo 二进制、清理空安装目录和带标记的 PATH 配置 |
| `fgo version` | 打印版本、编译时间戳和表数量 |

构建与运行细节：

- `fgo build -o path` 的 `-o` 相对调用目录解析；默认产物在 `.gengo` 中调用目录的镜像目录里，因此日常产出二进制建议用 `fgo run build` 或显式 `-o`。
- `fgo run` 在调用目录执行程序，程序参数放在 `--` 之后；程序退出码会透传（信号退出映射为 130）。
- `fgo test` 的参数直接传给 `go test`。
- `--root` 要求该目录直接包含 `go.mod`，不会向上查找；`build` / `run` / `test` 仍要求当前目录位于项目根内。
- 所有命令都要求 `go` 在 `PATH` 中，包括 `init`、`version` 和任务列表。

## 内置项目模板

`fgo init --template <name>` 从内嵌模板生成项目，`fgo init --list-templates` 列出模板：

| 模板 | 内容 |
|---|---|
| `minimal` | 默认模板：`go.mod`、`main.fgo`、`fgo.json`、`.gitignore` |
| `library` | `go.mod`、`lib.fgo`、`lib_test.fgo`、`fgo.json`、`.gitignore` |

模板文件已存在时保留不覆盖；`--module` 用于替换模块路径，`library` 的包名由模块路径最后一段清洗得到。

## go tool 与全局安装

安装方式见 [快速开始](/guide/getting-started)。`fgo install` 会自动把安装目录写入用户 PATH，`fgo uninstall` 会移除二进制并清理它写入的 PATH 片段；`go install` 本身不会修改 PATH，需手动配置或再运行一次 `fgo install`。使用 `go tool` 时，命令统一写成 `go tool fgo ...`；使用全局安装时写 `fgo ...`。

## 任务脚本

任务定义在 `fgo.json`，从当前目录向上查找。数组任务作为 FGO 子命令执行，字符串任务通过平台 shell 执行，工作目录是 `fgo.json` 所在目录。

```bash
fgo run --list   # 列出任务
fgo run dev      # 执行 dev 任务
fgo dev          # 仅无额外参数且不与内置命令重名时可用
fgo run build    # 显式执行同名的 build 任务；直接 fgo build 仍是内置命令
```

任务不接受额外的命令行参数透传；参数请写进数组或字符串任务定义。JSON 中与内置命令冲突的顶层简写会被忽略，只认内置命令；完整格式、环境变量和退出码见 [任务脚本规范](/spec/tasks)。
