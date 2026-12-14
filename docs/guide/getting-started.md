# 快速开始

## 安装

从 FGO 仓库构建：

```bash
cd /path/to/fgo
go install ./cmd/fgo
```

确保 `$(go env GOPATH)/bin` 在 `PATH` 中：

```bash
export PATH="$(go env GOPATH)/bin:$PATH"
```

或者在项目里用 Go 1.24+ 的 tool 指令：

```bash
go mod edit -require=github.com/fr1g/fgo@v0.0.0
go mod edit -replace=github.com/fr1g/fgo=/path/to/fgo
go get -tool github.com/fr1g/fgo/cmd/fgo
go tool fgo run .
```

## 最小项目

```text
hello/
├── go.mod
├── fgo.json
├── .gitignore
└── main.fgo
```

`main.fgo`：

```fgo
package main

import "fmt"

function main() {
    let message = "Hello, FGO!"
    Format.PrintLine(message)
}
```

`go.mod`：

```text
module example.com/hello

go 1.24

require github.com/fr1g/fgo v0.0.0

replace github.com/fr1g/fgo => /path/to/fgo

tool github.com/fr1g/fgo/cmd/fgo
```

运行：

```bash
go tool fgo run .
```

输出：

```text
Hello, FGO!
```

## 任务脚本

项目根目录的 `fgo.json`：

```json
{
  "scripts": {
    "dev": ["run", "."],
    "build": ["build", "-o", "./app", "."],
    "test": ["test", "./..."]
  }
}
```

```bash
fgo task dev
fgo build
fgo test ./...
```

`fgo dev` 也可以简写，但 `build` 是内置命令，执行自定义构建任务要写 `fgo task build`。

当前不提供 watch/HMR；`dev` 是一次性运行。
