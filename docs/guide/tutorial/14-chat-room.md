# 第 14 章 阶段性成果：网络应用聊天室

这一章把前面几章的错误处理、panic 防护、class/type、async/dispatch/callback 和流处理组合成一个可以运行的局域网聊天室。完整项目位于 `example/chat-room/`。

## 功能

- 一个可执行程序同时包含服务端和客户端；
- 服务端通过邀请码接受客户端加入，拒绝错误邀请码；
- 支持多个客户端同时在线，消息按行广播；
- 拒绝重名客户端和非法 UTF-8 名字/消息；
- 客户端用 `/quit` 离开，服务端 `Ctrl+C` 停止；
- 纯 FGO 代码实现，使用 `.fgo/itsmygo/` 声明所需标准库成员。

## 项目结构

```text
chat-room/
├── .fgo/
│   └── itsmygo/
│       ├── bufio.itsmygo
│       ├── errors.itsmygo
│       ├── net.itsmygo
│       ├── os.itsmygo
│       ├── strings.itsmygo
│       ├── sync.itsmygo
│       └── unicode/
│           └── utf8.itsmygo
├── .gitignore
├── fgo.json
├── go.mod
├── main.fgo
└── README.md
```

`fgo.json` 使用 `"mode": "pure"`，所有标准库调用都通过 `.fgo/itsmygo/` 的正式名称暴露。

## main.fgo

<<< ../../../example/chat-room/main.fgo

## 最小 itsmygo 对照表

`net.itsmygo`:

<<< ../../../example/chat-room/.fgo/itsmygo/net.itsmygo

`bufio.itsmygo`:

<<< ../../../example/chat-room/.fgo/itsmygo/bufio.itsmygo

`sync.itsmygo`:

<<< ../../../example/chat-room/.fgo/itsmygo/sync.itsmygo

`os.itsmygo`:

<<< ../../../example/chat-room/.fgo/itsmygo/os.itsmygo

`strings.itsmygo`:

<<< ../../../example/chat-room/.fgo/itsmygo/strings.itsmygo

`errors.itsmygo`:

<<< ../../../example/chat-room/.fgo/itsmygo/errors.itsmygo

`utf8.itsmygo`:

<<< ../../../example/chat-room/.fgo/itsmygo/unicode/utf8.itsmygo

## 运行

在仓库根的 `example/chat-room` 目录中先启动服务端：

```bash
cd example/chat-room
go tool fgo run . -- serve 9000 secret
```

服务端输出：

```text
chat server listening on 0.0.0.0:9000
```

再开一个终端，使用同一个邀请码加入：

```bash
cd example/chat-room
go tool fgo run . -- join 127.0.0.1:9000 secret 小明
```

再开一个终端，用另一个名字加入：

```bash
cd example/chat-room
go tool fgo run . -- join 127.0.0.1:9000 secret 小红
```

客户端的输出会包含自己的加入信息和其他人的广播：

```text
OK joined as 小明
[小明] joined
[小红] joined
[小红] 你好，世界！
[小明] こんにちは
```

用错邀请码会看到：

```text
join error: invalid invite code
```

输入 `/quit` 退出客户端；服务端收到断开后广播 `[名字] left`。

## 局域网访问

服务端监听 `0.0.0.0:9000`，同一局域网中的其他设备把服务器地址换成服务端机器的内网 IP：

```bash
go tool fgo run . -- join 192.168.1.20:9000 secret alice
```

如果其他机器无法连接，检查服务端机器的防火墙是否允许 TCP 9000 端口，以及两台机器是否在同一个可路由的局域网中。

## 安全提醒

这是一个**仅供内网学习**的简单聊天室：

- 只使用普通 TCP，没有 TLS，聊天内容在局域网中明文传输；
- 邀请码只是简单的握手口令，不是账号系统或强认证；
- 没有登录、权限、限流、消息持久化或消息大小限制；
- 不要直接暴露到公网；需要公网使用时，至少应放在 TLS 反向代理和认证机制之后。

到这里，第二个项目完成了：你从错误处理、panic 防护、class/type 和异步并发，一路走到一个能运行的内网聊天室。把 `predict` 的保护、`Room.Guard` 的互斥锁和每个连接独立的 scanner 放在一起看，就能理解这个小程序为什么能在多个客户端同时说话时保持行为可预测。
