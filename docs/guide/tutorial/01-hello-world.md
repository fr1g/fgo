# 第 1 章 第一个程序：Hello World

导览里约定，这个项目最后要启动一台静态文件服务器。在关心地址和文件之前，先确认工具链、项目结构和运行方式都能正常工作。

## 本章目标

创建一个名为 `fgo-site` 的**「纯」**模式项目，读懂最小的 FGO 程序，并看到它打印：

```text
Hello, FGO!
```

## 创建项目

在你想放项目的目录执行：

```bash
fgo init fgo-site
cd fgo-site
```

`fgo init` 会生成 `main.fgo`、`go.mod`、`fgo.json` 和 `.gitignore`。`fgo.json` 包含模式、界面语言和默认任务；没有全局 `~/.fgo/fgo.json` 默认值时模式为 `"wild"`、界面语言为 `"chs"`（`fgo init` 会读取全局默认值）；`.gitignore` 会忽略 `.fgo/*` 等生成内容，但保留用户之后创建的 `.fgo/itsmygo/`。打开 `fgo.json`，把 `mode` 改成 `pure`（保留 `userLanguage` 和 `scripts`）：

```json
{
  "mode": "pure",
  "userLanguage": "chs",
  "scripts": {
    "dev": ["run", "."],
    "build": ["build", "-o", "./app", "."],
    "test": ["test", "./..."]
  }
}
```

模式在每次运行项目时读取。之后如果写入了**「纯」**模式不接受的内容，`fgo` 会在翻译阶段指出文件和位置，而不会先构建再让你猜哪里出了问题。

## 写出完整的 main.fgo

确认 `main.fgo` 的内容如下，和生成内容相同的话不用重复修改：

<<< ../../../example/doc-startup/01-hello-world/main.fgo

从上到下看一遍：

1. `package main` 表示这是一个可执行程序，不供其他包导入。
2. `import { Format }` 是 FGO 的正式导入写法。`Format` 是这个项目的标准库对照表中 `fmt` 的 FGO 包名。**「纯」**模式不接受 `import "fmt"` 这样的 Go 原生导入。
3. `function main()` 是程序入口。**「纯」**模式要求写完整的 `function`，不能缩写为 `func`。
4. `let message = "Hello, FGO!"` 声明一个变量，类型由右边的字符串推断出来。这里的 `let` 是 FGO 语法。
5. `Format.PrintLine(message)` 把变量内容打印到终端并换行。它对应 Go 里 `fmt.Println` 的作用，但在源码里只使用 FGO 的包名和成员名。

FGO 不要求行尾写分号。缩进统一用四个空格，后面各章也保持这个格式。

## 运行

在项目根目录执行：

```bash
fgo run .
```

第一次运行会看到构建信息，随后是程序输出：

```text
Hello, FGO!
```

这个程序打印完就结束，所以命令会回到提示符。后面启动服务器的章节会一直等待请求，届时才需要按 `Ctrl+C` 停止。

构建会在项目里生成 `.gengo` 目录，它是 `fgo` 用来调用 Go 工具链的中间产物。不要手动修改里面的文件，也不要把它提交到版本库；`fgo init` 已经把它写进了 `.gitignore`。`.fgo/docs/` 等 `.fgo` 下的生成物同样会被默认忽略，但 `.fgo/itsmygo/` 会保留；根目录的 `fgo.json` 也不在忽略范围内。你只编辑 `.fgo` 源文件，然后重新运行命令。

## 检查点

现在你的项目应当能完成下面三件事：

1. `fgo.json` 里的模式是 `pure`。
2. `fgo run .` 没有报告模式错误或转译错误。
3. 终端最后一行是 `Hello, FGO!`。

问候只是一行固定文字。下一章让程序先问问你的名字，再把它放进问候里。

[下一章：从标准输入读取名字](/guide/tutorial/02-standard-input)
