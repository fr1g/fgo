# FGO 原生任务脚本

下文命令使用全局安装的 `fgo`；使用 `go tool` 时替换为 `go tool fgo`。FGO 提供一个不依赖 npm 的项目任务入口：

```bash
fgo task          # 列出脚本
fgo task dev      # 显式执行名为 dev 的任务
fgo dev           # 无额外参数且不是内置命令时的简写
```

任务定义在 `fgo.json`。`fgo task` 会从当前目录向上查找 `fgo.json`，脚本以它所在目录为工作目录。数组任务会切换到该目录再调用 fgo，因此该目录或祖先目录必须有 `go.mod`；如果 `fgo.json` 位于 `go.mod` 之上，请改用字符串任务并在脚本里 `cd` 到项目目录。

## 1. 文件格式

```json
{
  "scripts": {
    "dev": ["run", "."],
    "build": ["build", "-o", "./app", "."],
    "test": ["test", "./..."],
    "vet": "go vet ./..."
  }
}
```

- `scripts` 是任务名到任务定义的映射。
- 任务定义有两种形式：
  1. **字符串数组**：视为 FGO 子命令参数，在当前 fgo 进程内执行。
     ```json
     "dev": ["run", "."]
     ```
     等价于在 `fgo.json` 目录执行：
     ```bash
     fgo run .
     ```
  2. **字符串**：通过平台 shell 执行。
     ```json
     "vet": "go vet ./..."
     ```
     - Unix 使用 `sh -c`。
     - Windows 使用 `cmd.exe /C`。
     - 字符串任务会继承 stdin/stdout/stderr，并额外获得：
       - `FGO_TASK`：当前任务名。
       - `FGO_TASK_ROOT`：`fgo.json` 所在目录。
       - `PATH` 会前置 fgo 可执行文件所在目录，便于脚本里继续调用 `fgo`。

任务名区分大小写，不能为空。字符串任务不能为空；数组任务至少包含一个参数。

## 2. 内置初始化脚本

`fgo init` 默认生成：

```json
{
  "scripts": {
    "dev": ["run", "."],
    "build": ["build", "-o", "./app", "."],
    "test": ["test", "./..."]
  }
}
```

同时会把 `.gengo/` 和 `/app` 加入 `.gitignore`。

使用：

```bash
fgo task dev
fgo task build
fgo task test
```

## 3. 执行语义

- 数组任务：
  - 在 `fgo.json` 所在目录执行；
  - 直接调用当前 fgo 命令分发逻辑，不依赖 `fgo` 在 `PATH` 中；
  - 可以直接使用全局参数，例如 `["--verbose", "run", "."]`；
  - 退出码使用内层 fgo 命令的退出码；
  - 不允许直接递归调用 `task`。
- 字符串任务：
  - 在 `fgo.json` 所在目录执行；
  - 退出码原样返回；
  - 跨平台 shell 语法有差异，纯 Go 任务优先使用数组形式。
- `fgo task` 不带参数时列出任务；带参数时只接受一个任务名。
- 非内置命令名只在没有额外参数时尝试作为任务执行，因此 `go tool fgo dev` 等价于 `go tool fgo task dev`；`fgo dev extra` 不会查找任务。
- 内置命令优先；`build` 和 `test` 都是内置命令，如果脚本名与它们冲突，必须用 `fgo task <name>`。
- 未知任务：`fgo task missing` 返回 1 并列出可用任务；简写 `fgo missing` 返回 2 和通用用法提示。
- 任务一次只执行一个，不提供并行编排，也不支持从命令行向任务追加参数；参数请写进数组或字符串任务。

## 4. 与 npm 的关系

npm 不是必需依赖。需要 npm 的项目可以在 `package.json` 中转发：

```json
{
  "private": true,
  "scripts": {
    "fgo:dev": "fgo task dev",
    "fgo:build": "fgo task build",
    "fgo:test": "fgo task test"
  }
}
```

前提是 `fgo` 在 `PATH` 中。

也可以直接使用：

```json
"fgo:dev": "fgo run ."
```

但推荐通过 `fgo task` 统一入口，避免 npm 和 FGO 各自维护一套参数。

## 5. 在项目里运行 fgo

Go 的模块系统不会像 npm 那样自动创建 `node_modules/.bin` 并把工具目录加进 PATH。因此“在项目里直接执行 `fgo`”需要选择一种方式：

### 方式一：全局安装

个人开发最省事：

```bash
cd /path/to/fgo
go install ./cmd/fgo
```

`go install` 写入 `$(go env GOBIN)`；没有设置 `GOBIN` 时写入 `$(go env GOPATH)/bin`。确保对应目录在 PATH 中：

```bash
export PATH="$(go env GOPATH)/bin:$PATH"
```

之后在任意 FGO 项目里：

```bash
fgo task dev
```

项目目录内不产生 fgo 二进制。缺点是多项目共用同一个安装版本。

### 方式二：go tool + tool 指令（Go 1.24+）

在项目 `go.mod` 中声明工具依赖，然后用 `go tool` 运行：

```bash
# 已发布版本
go get -tool github.com/fr1g/fgo/cmd/fgo@latest

# 本地开发版本
go mod edit -require=github.com/fr1g/fgo@v0.0.0
go mod edit -replace=github.com/fr1g/fgo=/path/to/fgo
go get -tool github.com/fr1g/fgo/cmd/fgo

go tool fgo task dev
# 只在没有额外参数时可以简写
go tool fgo dev
```

`go tool` 把二进制构建在 Go 构建缓存中，不写入项目目录。项目仍然干净，版本随 `go.mod` 固定，适合团队协作。

### 想直接敲 `fgo` 而不是 `go tool fgo`

Go 不会为项目自动生成 PATH shim。可以在项目里放一个很小的包装脚本：

```sh
#!/bin/sh
exec go tool fgo "$@"
```

保存为项目根目录的 `fgo`，然后：

```bash
chmod +x fgo
./fgo task dev
```

Windows 对应 `fgo.cmd`：

```bat
@echo off
go tool fgo %*
```

如果希望去掉 `./`，需要项目级 shell 配置（例如 direnv 把项目目录加入 PATH）或 shell alias。Go 本身不提供这种自动行为。

## 6. 当前不做

- 不做 watch；`fgo task dev` 是一次性运行。
- 不做 HMR/热更新。
- 不做任务依赖图、并行执行、增量任务图。
- 不做文件监听或自动重启。

后续如果增加 watch，可以在 `fgo` 内实现 `fgo dev` 或给 task 增加 watch 模式，而不改变 `fgo.json` 的基本结构。
