# 实践：用「纯」模式写出第一个站点与聊天室

教程分为两个项目。第一部分从打印一行问候开始，每章在上一章的代码上增加一点内容，最后得到一个能托管 HTML、JavaScript，并用 Tailwind Play CDN 呈现样式的静态文件服务器。你会亲手写一个 `web` 目录，用浏览器访问它，并且知道每个文件是在服务器上执行还是在浏览器里执行。

第二部分切换到一个独立项目 `fgo-chat`：从错误处理、panic 防护、class/type、async/dispatch/callback 和流处理开始，最终实现一个支持 UTF-8 的内网命令行聊天室，并把它扩展成由后端和 Web 服务器组成的浏览器聊天室。第二部分继续使用 **「纯」** 模式，命令行项目位于 `example/chat-room/`，Web 应用位于 `example/chat-web/`。

## 开始之前

你需要准备：

1. Go 1.24 或更高版本。
2. 按[快速开始](/guide/getting-started)安装好的 `fgo` 命令。
3. 一个现代浏览器（第二部分只需要终端）。

教程里的所有命令都在项目根目录执行。每个代码清单都会给出完整的最终文件，并标出相对上一章的变化，不需要自己拼接片段。如果你在某一步卡住，先对照本章的文件清单，确认没有保留上一版已经不需要的行。

## 为什么整组教程都用「纯」模式

项目使用 `pure` 模式。它会拒绝 Go 原生导入、`func` 关键字，以及没有 FGO 正式名称的包名和成员名，因此代码必须从头到尾按 FGO 的写法来写。

这里不选 `wild`，是因为教程希望让你看清哪些名字是 FGO 的正式名称。这里也不选 `learner`，因为整组教程的重点不是逐步对照 Go 写法，而是先独立写出一个 FGO 项目。想了解 `learner` 的警告如何对应 Go 代码，可以看[用户模式](/spec/index)和[与 Go 的差异](/guide/differences)。

**「纯」** 模式有一个需要提前知道的规则：标准库包只有在其对照表里明确命名的成员才会被包装导出。`net/http` 在 FGO 的内置表里只有包名 `HTTP`，没有 `ListenAndServe`、`FileServer` 这些成员。因此第 6 章会在项目里新增一份很小的对照表，给教程用到的三个成员起 FGO 名字。这仍然是 **「纯」** 模式，没有退回 `wild`，也没有在源码里夹写 Go。

## 第一部分：静态站点

| 章节 | 这一章完成后你可以 | 程序的样子 |
|---|---|---|
| [第 1 章 第一个程序](/guide/tutorial/01-hello-world) | 创建项目、切换到 **「纯」** 模式并运行 FGO 程序 | 打印一句问候 |
| [第 2 章 读取标准输入](/guide/tutorial/02-standard-input) | 用 FGO 的输入助手读取一行文字并处理读取失败 | 先询问名字再打印问候 |
| [第 3 章 把问候交给函数](/guide/tutorial/03-functions) | 定义带参数和返回值的函数 | 用函数把名字变成问候 |
| [第 4 章 描述站点配置](/guide/tutorial/04-site-config) | 用结构体保存地址和目录 | 打印站点配置 |
| [第 5 章 启动前先判断](/guide/tutorial/05-check-config) | 用条件分支决定程序能否继续 | 判断目录是否已设置 |
| [第 6 章 接入 HTTP](/guide/tutorial/06-http-server) | 用项目对照表启动静态文件服务 | 浏览器能访问页面 |
| [第 7 章 让页面有样式和交互](/guide/tutorial/07-web-page) | 用 Tailwind Play CDN 写样式，用 JavaScript 绑定点击 | 页面有样式，按钮能响应点击 |
| [第 8 章 阶段性成果：HTTP服务器](/guide/tutorial/08-final-server) | 用切片和循环整理启动信息 | 完整站点服务器 |

## 第二部分：命令行聊天室

第二部分从 `example/chat-room/` 的命令行聊天室走向 `example/chat-web/` 的 Web 应用：先是 TCP 服务端加客户端，用邀请码加入，支持多客户端广播和 UTF-8 文本；最后在第 15 章增加 REST API、WebSocket 和浏览器页面。

终章（第 15 章）会把第 14 章的命令行聊天室扩展成真正的 Web 应用：一个后端提供 REST API，负责简单的邀请码认证和加入房间，并用后端实现的 WebSocket 文本帧承担实时聊天；一个独立的 Web 服务器托管 HTML、JavaScript 和 CSS 页面。浏览器通过 REST 登录并加入房间后，再用 WebSocket 连接聊天室，最终形成由**后端 + Web 服务器 + 浏览器页面**组成的 Web 应用体系。

| 章节 | 这一章完成后你可以 | 程序的样子 |
|---|---|---|
| [第 9 章 错误处理：邀请码校验](/guide/tutorial/09-errors) | 用 `returns` / `throws` / `catch` 声明和处理错误 | 拒绝错误邀请码 |
| [第 10 章 panic 处理：predict 与 recover](/guide/tutorial/10-panic) | 用 `predict` 保护每个连接处理器 | 单个连接异常不影响服务端 |
| [第 11 章 class 与 type：连接、客户端和房间](/guide/tutorial/11-class-type) | 用 interface、class、struct 和 receiver 方法建模 | 房间保存客户端并广播 |
| [第 12 章 async、dispatch、callback：并发处理连接](/guide/tutorial/12-async) | 用 goroutine 处理并发客户端和后台读流 | 多个客户端同时聊天 |
| [第 13 章 处理流：TCP、行协议与 UTF-8](/guide/tutorial/13-streams) | 按行处理网络流并验证 UTF-8 | 中文、日文消息正常传输 |
| [第 14 章 阶段性成果：网络应用聊天室](/guide/tutorial/14-chat-room) | 组合完整聊天室并运行服务端和客户端 | 可用的内网 CLI 聊天室 |
| [第 15 章 Web 应用：REST API、WebSocket 与前端页面](/guide/tutorial/15-web-chat) | 用 REST 认证和加入房间，用 WebSocket 让 HTML 连接聊天室 | 浏览器页面 + 后端 + Web 服务器的 Web 应用 |
| [结语：然后呢？](/guide/tutorial/final) | 想清楚接下来是继续用 FGO、留在 Wild 模式，还是迈向 Go | 面向下一步的选择 |

## 最终！

在第 15 章，你会得到一个完整的局域网 Web 聊天室：

- 浏览器打开 `http://localhost:8080/`，填写邀请码、名字和房间名，通过 REST 登录并加入房间；
- 后端监听 `9000` 端口，提供 `/api/login`、`/api/join` 和 `/ws`，负责简单认证、房间管理和 WebSocket 广播；
- 页面、JavaScript 和 CSS 由独立的 Web 服务器托管，后端和 Web 服务器都是纯 FGO 项目；
- 同一房间的多个浏览器标签页或其他设备可以实时收发 UTF-8 消息；重名会被拒绝，不同房间互不干扰；
- 最终代码位于 `example/chat-web/`；第 14 章的终端版聊天室仍保留在 `example/chat-room/`。

## 约定

- 第一部分的项目目录叫 `fgo-site`，站点目录叫 `web`；第二部分的项目叫 `fgo-chat`。
- 第一部分的服务器监听 `localhost:8080`；第二部分的聊天室示例监听 TCP 9000 端口。
- 第一部分运行程序用 `fgo run .`，启动后在浏览器打开 `http://localhost:8080/`；第二部分使用 `go tool fgo run . -- serve ...` 和 `join ...`。
- 服务器运行时占据当前终端。按 `Ctrl+C` 停止它；修改 `.fgo` 文件后，需要停止并重新运行。
- 教程中的输出只展示程序自己打印的内容；第一次构建时 `fgo` 还会在终端里报告生成了几个文件，那是构建信息，不是程序输出。第二部分的源码、协议和运行方式见第 14 章。
- 第一部分的配套项目位于 `example/doc-startup/`，每章一个独立目录；第二部分使用独立项目 `example/chat-room/` 和最终的 Web 应用项目 `example/chat-web/`。建议先自己照着写，卡住时再对照仓库示例。
- 从第 2 章开始，改写过的完整文件会用颜色标出相对上一章的变化：绿色是新增行，红色是删除的旧内容。红色行只用于说明改了什么，复制按钮会自动跳过它们，复制得到的是这一章的新文件。

现在从[第 1 章](/guide/tutorial/01-hello-world)开始。
