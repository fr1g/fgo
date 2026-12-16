# 快速开始

## 安装

### 一键安装并配置 PATH（推荐）

在 FGO 仓库中执行：

```bash
go run ./cmd/fgo install
```

`fgo install` 会把当前可执行文件保存到 `~/.fgo/fgo`（Windows 为 `%USERPROFILE%\.fgo\fgo.exe`），不会写入 `GOBIN` / `GOPATH/bin`；安装前若目标已存在，会读取旧二进制版本并输出旧版本、新版本以及 `upgrade` / `downgrade` / `same version` 对比。随后检测 `~/.fgo` 是否在 PATH 中，不在 PATH 时会自动写入 shell 配置：

- zsh：`~/.zshrc`
- fish：`~/.config/fish/config.fish`
- bash：存在 `~/.bashrc` 时写入它，否则写入 `~/.bash_profile`，都不存在时写入 `~/.profile`
- sh / 空 `SHELL`：`~/.profile`
- Windows：更新用户级 PATH

写入内容带固定标记且幂等，重复执行不会产生重复行。安装完成后新开终端，或按提示 `source` 对应配置文件。

也可以从已发布模块或已有二进制引导：

```bash
go run github.com/fr1g/fgo/cmd/fgo@latest install
# 任意已有 fgo 二进制
fgo install
```

选项：

```bash
fgo install --dir /path/to/bin   # 指定安装目录（不在 PATH 时同样自动配置）
fgo install --no-path            # 只安装，不修改任何 shell 配置，打印手工配置命令
```

`go install` 本身不会修改 PATH；使用下面的手动方式时，需要自行配置 PATH，或在安装后运行该二进制一次 `fgo install`（会安装到 `~/.fgo`）。

### 卸载

```bash
fgo uninstall
fgo uninstall --dir /path/to/bin
fgo uninstall --no-path
```

`fgo uninstall` 会删除 `~/.fgo/fgo`（`--dir` 可指定其他目录），仅在安装目录为空时删除该目录，并从 `~/.zshrc`、`~/.bashrc`、`~/.bash_profile`、`~/.profile`、fish 配置或 Windows 用户级 PATH 中移除由 fgo 写入的带标记 PATH 片段。手工写入的 PATH 行不会自动删除；`--no-path` 可跳过 PATH 清理。

### 全局安装（手动配置 PATH）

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

`fgo init` 默认使用 `minimal` 模板。查看与选择内置模板：

```bash
fgo init --list-templates
fgo init hello --template library --module example.com/hello
```

- `minimal`：默认模板，生成 `main.fgo`、`go.mod`、`fgo.json` 和 `.gitignore`。
- `library`：生成可复用 FGO 包（`lib.fgo`）、测试（`lib_test.fgo`）和只包含 `build`、`test` 任务的 `fgo.json`，使用 `fgo run test` 运行测试。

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

import {
    Format
}

function main() {
    let message = "Hello, FGO!"
    Format.PrintLine(message)
}
```

`fgo.json` 顶层默认包含 `"mode": "wild"`、`"userLanguage": "chs"` 以及默认任务。用户模式通过该 JSON 文件配置为 `pure`、`learner` 或 `wild`；`userLanguage` 配置界面语言，默认 `chs`（简体中文），可选 `en`（英文），当前用于生成的 apidoc 界面和提示文字，详见 [方言规范](/spec/index)。

`go.mod` 只包含模块声明：

```text
module hello

go 1.24
```

`.gitignore` 包含 `.gengo/`、`/app`、`.fgo/*`，并用 `!.fgo/itsmygo/` 保留自定义对照表。也就是说 `.fgo/docs/` 等 `.fgo` 下的生成物会被忽略，而 `.fgo/itsmygo/` 不会被忽略；根目录 `fgo.json` 也不在忽略范围内。`fgo.json` 提供 `dev`、`build`、`test` 三个默认任务。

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
  "mode": "wild",
  "userLanguage": "chs",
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
.fgo/*
!.fgo/itsmygo/
```

其中 `.fgo/*` 忽略 `.fgo/docs/` 等生成物，`!.fgo/itsmygo/` 保留项目级 itsmygo 覆盖表；根目录的 `fgo.json` 不受影响。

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

## 用户模式（`fgo.json`）

在项目根创建 `fgo.json`：

```json
{
  "mode": "pure",
  "userLanguage": "chs"
}
```

- `wild`（默认，缺失文件时也是它）：现状，FGO 与 Go 特性可混用。
- `pure`：严格 FGO 模式；正式导入支持 `Package as Alias` 且项间必须用逗号分隔；拒绝 Go 原生导入、原生导入别名、`func`/`chan`、Go 原版包名/成员名；class 方法内只接受 `this`；包装导出只保留有明确 FGO 命名规则的符号；遇到 Go `@`...`` 原样块仅在翻译期警告并继续保留编译。
- `learner`：保留 FGO 兜底行为，但在翻译期用警告列出使用 Go 时会遇到的问题（`let`/`catch`/`throws`/`while`/`predict`/`using`/`is`/`out`/`null`/`from`/`class`、模板字符串插值转换、class 中的 `self`、`??`/三元降级、自动补 error/`return`、静默捕获 error 等）。

非法 JSON、未知模式或非法语言值会报错。`fgo init` 自动写入默认 `wild` 和 `chs` 配置；兼容 `level` 字段作为 `mode` 的别名。`userLanguage` 可选 `chs`（默认）或 `en`，控制生成的 apidoc 界面及提示文字，Go 文档内容本身不翻译。

`fgo` 还可以读取用户目录下的 `~/.fgo/fgo.json` 作为全局默认配置，只需填写 `mode` / `level`、`userLanguage` 等字段（其中的 `scripts` 不会被当作任务）。优先级为：项目根 `fgo.json` > `~/.fgo/fgo.json` > 内置默认值（`wild` / `chs`）；项目文件中未写的字段会继承全局配置。`fgo init` 会先把全局默认解析出来，再把结果写入新项目的 `fgo.json`。

例如可以在 `~/.fgo/fgo.json` 中写：

```json
{
  "mode": "learner",
  "userLanguage": "en"
}
```


### 初始化后切换模式

`fgo init` 会把初始化时解析到的全局默认值写入新项目；没有全局默认时使用 `wild` 和 `chs`。需要严格 FGO 写法或 Go 对照提示时，直接编辑项目根的 `fgo.json`：把 `mode` 改成 `pure` 或 `learner`，保存后重新执行 `fgo run .` 即可，不需要重新生成项目。

模式只影响转译时的检查和包装导出，不会改写你的 `.fgo` 源码。切换后如果原有代码不满足新模式，`fgo` 会指出文件和位置；改完再运行。想从一个空项目按 **「纯」** 模式完整走一遍，可以看[实践教程](/guide/tutorial/)。

## 任务脚本

以下命令假定 `fgo` 已全局安装；使用 `go tool` 时请把 `fgo` 换成 `go tool fgo`。`fgo run <任务名>` 会从当前目录向上查找 `fgo.json`，并以它所在目录为工作目录：

```bash
fgo run --list    # 列出任务
fgo run dev       # 运行 dev
fgo run build     # 运行 build，默认生成 ./app
fgo run test      # 运行 test
```

`fgo run` 不带参数时仍运行当前包 `.`；当唯一参数匹配 `fgo.json` 中的任务名时，`fgo run <任务名>` 执行该任务。`fgo dev` 是顶层简写，但只在没有额外参数且不与内置命令重名时生效：

```bash
fgo dev
```

`build` 和 `test` 是内置命令，内置命令优先于同名任务：

```bash
fgo build -o ./app .   # 内置 build，产物写到调用目录的 ./app
fgo test ./...         # 内置 test，直接调用 go test
fgo run build          # 执行 fgo.json 里的 build 任务
```

内置 `fgo build` 不带 `-o` 时，产物会落在 `.gengo` 中调用目录的镜像目录里；日常构建二进制建议用 `fgo run build` 或显式 `-o`。

当前不提供 watch/HMR；`dev` 和 `test` 都是一次性执行。任务格式、环境变量和退出码见 [任务脚本规范](/spec/tasks)。
