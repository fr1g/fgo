# 导入与构建

## 普通 import

```go
import "fmt"
import "net/http"
```

真实 Go import path 继续可用。

## FGO 包名 import

```fgo
import {
    Format,
    String,
    @"strconv",
}
```

- 裸名字通过 itsmygo 解析为真实路径。
- `@"path"` 是原生导入路径，直接使用。
- 两种形式可以混用。
- 未知 FGO 名、同名歧义会报错。
- 最终 import 路径仍是 `fmt`、`strings`、`strconv`。

## .gengo 影子模块

`fgo run/build/test/transpile` 会：

1. 复制项目到 `.gengo/`。
2. 把 `.fgo` 生成 Go 文件。
3. 为用到的标准库包生成 `fgo_std/...` wrapper。
4. 在影子模块中调用 Go 工具链。

`.gengo/` 是临时生成物，可删除；默认忽略。

## go tool

Go 1.24+ 可以声明项目工具：

```text
require github.com/fr1g/fgo v0.0.0
replace github.com/fr1g/fgo => /path/to/fgo
tool github.com/fr1g/fgo/cmd/fgo
```

```bash
go tool fgo run .
```

工具二进制在 Go 构建缓存中，不写进项目。

## 全局安装

```bash
cd /path/to/fgo
go install ./cmd/fgo
export PATH="$(go env GOPATH)/bin:$PATH"
```

之后：

```bash
fgo run .
```

::: warning
`.gengo` 是临时影子模块；不要手改生成文件，也不要提交它。
:::

## 任务脚本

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

```bash
fgo task
fgo task dev
fgo dev
fgo task build
```

- 数组任务作为 FGO 子命令执行。
- 字符串任务通过 shell 执行。
- 以 `fgo.json` 所在目录为工作目录。
- 当前没有 watch/HMR；`dev` 是一次性运行。
