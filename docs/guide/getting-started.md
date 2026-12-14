# 快速开始

## 安装

### 全局安装

从 FGO 仓库构建：

```bash
cd /path/to/fgo
go install ./cmd/fgo
```

`go install` 写入 `$(go env GOBIN)`；没有设置 `GOBIN` 时写入 `$(go env GOPATH)/bin`。把对应目录加入 `PATH`（未设置 `GOBIN` 时）：

```bash
export PATH="$(go env GOPATH)/bin:$PATH"
```

如果设置了 `GOBIN`，把上面的路径换成 `$(go env GOBIN)`。

### go tool（项目内）

Go 1.24+ 可以在项目里声明工具依赖：

```bash
go mod edit -require=github.com/fr1g/fgo@v0.0.0
go mod edit -replace=github.com/fr1g/fgo=/path/to/fgo
go get -tool github.com/fr1g/fgo/cmd/fgo
```

之后用 `go tool fgo` 代替 `fgo`：

```bash
go tool fgo run .
```

工具二进制在 Go 构建缓存中，不写进项目。注意：`fgo init` 生成的 `go.mod` 不会自动添加 `require` / `replace` / `tool`，需要按上面的命令补充。

## 创建项目

### 用 fgo init

```bash
fgo init hello
cd hello
fgo run .
```

`fgo init` 创建：

```text
hello/
├── go.mod
├── fgo.json
├── .gitignore
└── main.fgo
```

`main.fgo` 使用 FGO 写法：

```fgo
package main

import "fmt"

function main() {
    let message = "Hello, FGO!"
    Format.PrintLine(message)
}
```

`go.mod` 只包含模块声明：

```text
module hello

go 1.24
```

`.gitignore` 包含 `.gengo/` 和 `/app`。`fgo.json` 提供 `dev`、`build`、`test` 三个默认任务。

`fgo run .` 会生成 `.gengo/` 影子模块，构建并运行程序，输出：

```text
Hello, FGO!
```

运行目录是调用 `fgo` 的目录。`fgo run` 只接受一个包参数，程序参数放在 `--` 之后：

```bash
fgo run . -- one two
```

### 手工创建

不用 `fgo init` 时，至少需要：

```text
hello/
├── go.mod
├── fgo.json
├── .gitignore
└── main.fgo
```

`fgo.json`：

```json
{
  "scripts": {
    "dev": ["run", "."],
    "build": ["build", "-o", "./app", "."],
    "test": ["test", "./..."]
  }
}
```

`.gitignore`：

```text
.gengo/
/app
```

使用全局安装时直接运行：

```bash
cd hello
fgo run .
```

使用 `go tool` 时，在 `go.mod` 中补充：

```text
require github.com/fr1g/fgo v0.0.0

replace github.com/fr1g/fgo => /path/to/fgo

tool github.com/fr1g/fgo/cmd/fgo
```

然后运行：

```bash
go tool fgo run .
```

## 任务脚本

以下命令假定 `fgo` 已全局安装；使用 `go tool` 时请把 `fgo` 换成 `go tool fgo`。`fgo task` 会从当前目录向上查找 `fgo.json`，并以它所在目录为工作目录：

```bash
fgo task          # 列出任务
fgo task dev      # 运行 dev
fgo task build    # 运行 build，默认生成 ./app
fgo task test     # 运行 test
```

`fgo dev` 是简写，但只在没有额外参数时生效：

```bash
fgo dev
```

`build` 和 `test` 是内置命令，内置命令优先于同名任务：

```bash
fgo build -o ./app .   # 内置 build，产物写到调用目录的 ./app
fgo test ./...         # 内置 test，直接调用 go test
fgo task build         # 执行 fgo.json 里的 build 任务
```

内置 `fgo build` 不带 `-o` 时，产物会落在 `.gengo` 中调用目录的镜像目录里；日常构建二进制建议用 `fgo task build` 或显式 `-o`。

当前不提供 watch/HMR；`dev` 和 `test` 都是一次性执行。任务格式、环境变量和退出码见 [任务脚本规范](/spec/tasks)。
