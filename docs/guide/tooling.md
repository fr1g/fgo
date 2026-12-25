# 导入与构建

## Go 原生 import（wild 或 learner）

```go
import "fmt"
import "net/http"
```

真实 Go import path 继续可用。没有 itsmygo 表的包会保持原生 import，不生成 wrapper。

这一节的形式只在 `wild` 和 `learner` 中可用。`pure` 只接受 FGO 形式的 `import { ... }`，也不能在导入列表里写原生路径；具体规则见下文“用户模式与配置”，完整项目示例见[实践教程](/guide/tutorial/)。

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
- `@"path"` 是显式原生路径；直接写 `"path"` 也可以。这两种原生路径写法只在 `wild` 和 `learner` 中可用，`pure` 只能写裸 FGO 包名和 `Package as Alias`。
- 正式导入项之间必须用逗号分隔；最后一项后可带或不带逗号，单个导入项不需要逗号。换行、空格和显式分号不能作为分隔符。
- 在 `wild` 和 `learner` 中，原生 import 与 FGO 导入可以混用；重复路径会去重，同一路径使用不同别名重复导入会报错。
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
- 构建会跳过 `.gengo/`；`fgo init` 会把它加入 `.gitignore`，同时用 `.fgo/*` 忽略 `.fgo` 下的生成物（例如 `.fgo/docs/`），但通过 `!.fgo/itsmygo/` 保留自定义对照表；根目录 `fgo.json` 不受影响，手工项目需要自行添加这些规则。
- `fgo clean` 只删除带 `.fgo_shadow` 标记的 `.gengo`，不会删除手工创建的目录。
- wrapper 中的包级变量是快照；泛型类型别名会跳过并给出警告。

## 用户模式与配置

项目行为由根目录 `fgo.json`（JSON）控制：`{"mode":"pure"}`、`{"mode":"learner"}` 或 `{"mode":"wild"}`（默认；也接受 `level` 别名）。`userLanguage` 控制界面语言：`chs`（默认，简体中文）或 `en`（英文），当前用于生成的 apidoc 界面和提示文字，Go 文档内容本身不翻译。

`fgo` 还可以读取用户目录下的 `~/.fgo/fgo.json` 作为全局默认配置，只需填写 `mode` / `level`、`userLanguage` 等字段（其中的 `scripts` 不会被当作任务）。优先级为：项目根 `fgo.json` > `~/.fgo/fgo.json` > 内置默认值（`wild` / `chs`）；项目文件中未写的字段会继承全局配置。`fgo init` 会先把全局默认解析出来，再把结果写入新项目的 `fgo.json`。


- `wild`：保持现状，可混用 FGO 与 Go 特性。
- `pure`：只允许 FGO 形式导入和 FGO 正式名称；拒绝原生 Go 导入、`func`/`chan`、Go 原版包名/成员名；class 方法内只接受 `this`；包装包只生成带明确 FGO 命名规则的符号；Go `@`...`` 原样块仅在翻译期产生警告。
- `learner`：行为不变，但翻译期对 FGO 兜底/语法糖输出 Go 注意事项警告（包括 class 中使用 `self`）；警告不阻止构建。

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
| `fgo apidoc [.] [--host [addr]]` | 为当前项目的有效 itsmygo 包生成 `.fgo/docs/` HTML API 文档，并可启动预览服务 |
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
- `build` / `run` / `test` 开始前会扫描项目 `.fgo` 和 `.go` 源文件中模块路径首段带点的外部导入；如果 `go.mod` 中既没有对应 `require`，也没有本地 `replace`，会列出全部缺失依赖并询问 `[y/N]` 是否执行 `go get <path>@latest`。回答 `y` 时安装后继续构建，回答 `n` 或非交互 stdin 为空时终止；安装结果写入 `go.mod` / `go.sum`，之后再次运行不会重复询问。标准库、当前模块内部导入和 `replace` 到本地的依赖不会提示。`transpile` 不检查也不安装依赖。

## 生成 API 文档

在独立 FGO 项目根执行：

```bash
fgo apidoc .
```

命令使用项目的有效 itsmygo 表（内置表加项目 `.fgo/itsmygo/` 覆盖表），在 `.fgo/docs/` 下生成 `index.html`、`style.css` 和每个包一个页面 `packages/<Go 导入路径>.html`。路径以 Go 导入路径为准，因此修改 FGO 包名不会改变页面位置。

生成的页面使用 Tailwind CSS 工具类；`style.css` 是 fgo 内嵌的预编译 Tailwind 构建，生成时直接复制，不依赖 CDN。顶部导航栏固定在页面顶部，提供返回索引的链接、所属项目和打开 `fgo.vot.moe` 的 FGO 写法文档链接。

Go 声明、签名、示例以及 Go 文档注释中的代码块会在生成阶段用 `go/scanner` 做语法高亮，样式包含在内嵌 Tailwind CSS 中，不依赖前端脚本、CDN 或第三方 Go 依赖。

每个包页面包含：

- FGO 包名、Go 包名和导入路径，以及包名映射规则；
- 每个导出函数、方法、类型、常量和变量的 Go 原名、FGO 主名与别名、所属包、映射规则及来源；
- Go 声明代码、展开后的参数和返回值列表（含命名结果、可变参数、泛型类型参数）；
- 同名声明（重载）区。Go 不支持函数重载，该区按显示名称汇总同名声明并按接收者区分；
- 来自当前 Go 工具链 `go/doc` 的文档注释和示例，标注为“Go 官方文档”（标准库）或“Go 源码文档（非标准库官方文档）”；FGO 生成的映射和参数/返回值整理与这些内容分开标注。

项目 `.fgo/itsmygo/` 中的规则会覆盖内置表并反映到文档中；标准的 itsmygo 加载机制和内置预设本身不受影响。文档由当前调用的 `go` 工具链源码生成，并显示实际 Go 版本；类型方法名不由 itsmygo 映射，页面会保持 Go 原名并明确标注。生成失败时不会替换已有的 `.fgo/docs/`。

生成时终端会提示 `.fgo/docs/` 包含当前 Go 工具链中标准库源码与示例的版权内容，请勿直接分发文档成品；如需分享，请保留相关版权声明并注明 The Go Authors 与 BSD-3-Clause 许可。

生成的 `.fgo/docs/LICENSE` 随文档一起输出，汇总 Go 标准库文档、TDesign Icons（新标签页打开图标）和 Tailwind CSS 的许可文本。顶部导航栏的“FGO 写法文档”链接带下划线和外部打开图标；中文项目打开 `https://fgo.vot.moe/`，英文项目（`language: en`）打开 `https://fgo.vot.moe/en/`。

加上 `--host` 会在生成并覆盖 `.fgo/docs/` 后，用 Go 标准库 `net/http` 的静态文件服务启动预览，不需要 Node.js 或 Express：

```bash
fgo apidoc . --host
fgo apidoc . --host=127.0.0.1:9000
```

默认地址是 `127.0.0.1:3080`，启动后打印可直接点击的访问链接，按 `Ctrl+C` 停止；端口被占用时会自动依次尝试后续端口。生成的界面语言由项目 `fgo.json` 的 `userLanguage` 决定（`chs` 默认或 `en`）。`--host=:0` 由系统分配空闲端口。也可以把地址写在 `--host` 后面（`--host 127.0.0.1:9000`）。页面 `<title>` 和顶部导航栏都显示项目根目录名（`.fgo/` 所在文件夹的名称），便于多个项目同时预览时区分标签页。每次运行先重新生成文档再启动服务。

## 内置项目模板

`fgo init --template <name>` 从内嵌模板生成项目，`fgo init --list-templates` 列出模板：

| 模板 | 内容 |
|---|---|
| `minimal` | 默认模板：`go.mod`、`main.fgo`、`fgo.json`、`.gitignore` |
| `library` | `go.mod`、`lib.fgo`、`lib_test.fgo`、`fgo.json`、`.gitignore` |

模板文件已存在时保留不覆盖；`--module` 用于替换模块路径，`library` 的包名由模块路径最后一段清洗得到。

两个模板都会生成或补齐 `.gitignore`：默认忽略 `.gengo/` 和 `.fgo/*`（`minimal` 还忽略 `/app`），并保留 `.fgo/itsmygo/`；根目录 `fgo.json` 不受影响。因此 `.fgo/docs/` 等生成产物不会进入版本库。`fgo init` 写入的 `fgo.json` 会使用 `~/.fgo/fgo.json` 中的全局默认值（若存在），否则使用 `wild` / `chs`。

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
