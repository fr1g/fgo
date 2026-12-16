# fgo-chat-web

一个由两个 FGO 程序组成的 Web 应用：

- `backend/`：聊天室 Web 后端，提供 REST API 和基于手写 WebSocket 帧的聊天通道，默认监听 TCP `9000`。
- `web/`：静态 Web 服务器，托管 `site/` 下的 HTML、JavaScript 和 CSS，默认监听 TCP `8080`。

## 运行

在 `example/chat-web` 目录中直接启动两个子项目（需要已全局安装 `fgo`）：

```bash
# 终端 1：后端（参数为端口和邀请码）
cd example/chat-web
fgo run ./backend -- 9000 secret

# 终端 2：Web 服务器
cd example/chat-web
fgo run ./web -- 8080
```

如果尚未全局安装 `fgo`，也可以在两个子目录里分别用 `go tool fgo run .`；`fgo run ./backend` / `fgo run ./web` 会自动切换到各自的项目根目录，后端和 Web 服务器互不影响。

浏览器打开 `http://localhost:8080/`，输入邀请码 `secret`、名字和房间名，即可通过页面加入聊天室。

页面上的 **Server address** 输入框用来指定聊天后端的 IP 和端口：

- 页面不再内置固定后端端口，首次打开时 Server address 为空，必须填写后端地址才能登录；
- 可以填写 `192.168.1.20:9000` 或 `http://192.168.1.20:9000`；
- 也可以在页面 URL 后加 `?server=192.168.1.20:9000` 自动填入；
- 成功登录后地址会保存在浏览器 `localStorage`（键名 `fgo-chat-server`），下次打开自动填入，可随时修改。

修改后请确保后端监听在对应网卡/端口（示例后端绑定 `0.0.0.0`），并且防火墙允许 Web 页面的 `8080` 端口和后端的 `9000` 端口。

## REST API

- `POST /api/login`：请求体 `{"invite":"secret","name":"alice"}`，成功返回 `{"token":"...","name":"alice"}`；错误返回 `{"error":"..."}`。
- `POST /api/join`：请求头 `Authorization: Bearer <token>`，请求体 `{"room":"lobby"}`，成功返回 `{"name":"alice","room":"lobby"}`。
- `GET /ws?token=<token>&room=<room>`：WebSocket 升级入口，必须在调用 `/api/join` 之后连接。

WebSocket 连接成功后，服务端先发送 `OK <name> joined <room>`，随后广播 `[<name>] joined` 和 `[<name>] <message>`。WebSocket 实现只用 Go 标准库完成握手和文本帧读写，支持 2048 字节以内的单条 UTF-8 文本消息。

## 说明

`backend/.fgo/itsmygo/` 和 `web/.fgo/itsmygo/` 保存纯模式下用到的标准库成员对照表。这个示例仅用于内网学习和演示，使用明文 HTTP/WebSocket，认证也只是简单的邀请码兑换 token，不应直接暴露到公网。
