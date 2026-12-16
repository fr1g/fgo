# 第 15 章 Web 应用：REST API、WebSocket 与前端页面

第 14 章的聊天室是终端里的 TCP 程序。这一章把聊天室扩展成一个 Web 应用：一个 FGO 后端提供 REST API 和 WebSocket 通道，另一个 FGO Web 服务器托管 HTML、JavaScript 和 CSS 页面。浏览器通过 REST 登录、加入房间，再用 WebSocket 实时聊天。

## 整体结构

```text
浏览器（HTML + JavaScript）
  ├─ GET  /                  -> Web 服务器 :8080 的 site/index.html
  ├─ GET  /app.js, /style.css -> Web 服务器 :8080 的静态文件
  ├─ POST /api/login         -> 后端 :9000，用邀请码换取 token
  ├─ POST /api/join          -> 后端 :9000，携带 Bearer token 加入房间
  └─ GET  /ws?token=&room=   -> 后端 :9000，WebSocket 文本聊天
```

两个程序都是 **「纯」** 模式 FGO 项目：

- `example/chat-web/backend/`：REST + WebSocket 后端，默认监听 TCP 9000。
- `example/chat-web/web/`：静态 Web 服务器，默认监听 TCP 8080，托管 `site/` 下的页面。

后端只负责数据和连接，网页由独立的 Web 服务器提供。这样页面刷新或换样式不会影响后端，后端也可以被别的客户端复用。

## 项目结构

```text
example/chat-web/
├── README.md
├── backend/
│   ├── .fgo/itsmygo/
│   │   ├── crypto/sha1.itsmygo
│   │   ├── encoding/base64.itsmygo
│   │   ├── encoding/json.itsmygo
│   │   ├── errors.itsmygo
│   │   ├── io.itsmygo
│   │   ├── net.itsmygo
│   │   ├── net/http.itsmygo
│   │   ├── os.itsmygo
│   │   ├── strings.itsmygo
│   │   ├── sync.itsmygo
│   │   ├── time.itsmygo
│   │   └── unicode/utf8.itsmygo
│   ├── fgo.json
│   ├── go.mod
│   └── main.fgo
└── web/
    ├── .fgo/itsmygo/
    │   ├── net/http.itsmygo
    │   └── os.itsmygo
    ├── fgo.json
    ├── go.mod
    ├── main.fgo
    └── site/
        ├── index.html
        ├── app.js
        └── style.css
```

## REST API

后端提供三个入口：

| 方法与路径 | 用途 | 请求 | 成功响应 |
|---|---|---|---|
| `POST /api/login` | 用邀请码认证并取得 token | JSON `{"invite":"secret","name":"alice"}` | JSON `{"token":"...","name":"alice"}` |
| `POST /api/join` | 携带 token 加入或创建房间 | 请求头 `Authorization: Bearer <token>`，JSON `{"room":"lobby"}` | JSON `{"name":"alice","room":"lobby"}` |
| `GET /ws?token=<token>&room=<room>` | 升级到 WebSocket 并进入房间 | 查询参数 | `101 Switching Protocols` |

错误使用 JSON `{"error":"..."}`，并返回对应的状态码：`400` 表示请求格式或名字/房间非法，`401` 表示邀请码或 token 无效，`405` 表示方法不允许。响应带有 `Access-Control-Allow-Origin: *`，因此运行在 8080 端口的页面可以跨端口调用 9000 端口的后端；`OPTIONS` 预检请求直接返回 `204`。

认证是简单的邀请码换 token：登录成功后 token 保存在后端内存会话列表中，客户端在 `/api/join` 请求头中带上它；`/api/join` 更新会话的房间并创建房间；WebSocket 连接必须同时提供 token 和已经加入的房间名。token 使用当前时间生成，只适合内网演示。

后端处理器函数签名为 `function handleLogin(writer: HTTP.ResponseWriter, request: *HTTP.Request)`。这里的 `*HTTP.Request` 是 `net/http` 传给处理器的请求指针：一个请求对应一个请求对象，处理器读取 `request.Method`、`request.Header`、`request.URL` 和 `request.Body` 时操作的是这个请求本身，而不是复制整个请求。`writer.Header().Set(...)` 则通过 `HTTP.ResponseWriter` 接口写回响应头；接口的实现由 `net/http` 提供。

## 后端 main.fgo

<<< ../../../example/chat-web/backend/main.fgo

## 后端的 itsmygo 对照表

`crypto/sha1.itsmygo`：

<<< ../../../example/chat-web/backend/.fgo/itsmygo/crypto/sha1.itsmygo

`encoding/base64.itsmygo`：

<<< ../../../example/chat-web/backend/.fgo/itsmygo/encoding/base64.itsmygo

`encoding/json.itsmygo`：

<<< ../../../example/chat-web/backend/.fgo/itsmygo/encoding/json.itsmygo

`errors.itsmygo`：

<<< ../../../example/chat-web/backend/.fgo/itsmygo/errors.itsmygo

`io.itsmygo`：

<<< ../../../example/chat-web/backend/.fgo/itsmygo/io.itsmygo

`net.itsmygo`：

<<< ../../../example/chat-web/backend/.fgo/itsmygo/net.itsmygo

`net/http.itsmygo`：

<<< ../../../example/chat-web/backend/.fgo/itsmygo/net/http.itsmygo

`os.itsmygo`：

<<< ../../../example/chat-web/backend/.fgo/itsmygo/os.itsmygo

`strings.itsmygo`：

<<< ../../../example/chat-web/backend/.fgo/itsmygo/strings.itsmygo

`sync.itsmygo`：

<<< ../../../example/chat-web/backend/.fgo/itsmygo/sync.itsmygo

`time.itsmygo`：

<<< ../../../example/chat-web/backend/.fgo/itsmygo/time.itsmygo

`unicode/utf8.itsmygo`：

<<< ../../../example/chat-web/backend/.fgo/itsmygo/unicode/utf8.itsmygo

## WebSocket 握手与帧

后端只用 Go 标准库实现 WebSocket 服务端，过程分两步。

1. **握手**：`GET /ws` 处理器验证 token 和 room 后，读取 `Sec-WebSocket-Key`，计算 `Base64(SHA1(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))`，通过 `HTTP.Hijacker` 接管底层 TCP 连接，写回 `101 Switching Protocols` 和 `Sec-WebSocket-Accept`。
2. **帧**：客户端发来的文本帧必须带 mask。读取 2 字节头、扩展长度、4 字节 mask 和 payload，按位异或去掉 mask，得到 UTF-8 文本；发送时写成不 mask 的文本帧（`0x81` 开头）。代码只处理单条文本帧，最大 2048 字节，不处理分片、压缩和二进制消息；足够本教程的聊天室使用。

连接成功后，服务端先发送 `OK <name> joined <room>`，然后向同房间客户端广播 `[<name>] joined`；每条聊天消息广播为 `[<name>] <message>`；断开时广播 `[<name>] left`。名字重复会收到 `ERR name already taken`。所有名字和消息都会通过 `UTF8.ValidString` 检查。

## Web 服务器

Web 服务器是一个独立的最小 FGO 项目，负责把 `site/` 下的文件送到浏览器：

<<< ../../../example/chat-web/web/main.fgo

它的对照表只有两个：

`net/http.itsmygo`：

<<< ../../../example/chat-web/web/.fgo/itsmygo/net/http.itsmygo

`os.itsmygo`：

<<< ../../../example/chat-web/web/.fgo/itsmygo/os.itsmygo

## 前端页面

`site/index.html`：

<<< ../../../example/chat-web/web/site/index.html

`site/app.js`：

<<< ../../../example/chat-web/web/site/app.js

`site/style.css`：

<<< ../../../example/chat-web/web/site/style.css

`app.js` 使用页面上 **Server address** 输入框中的地址连接后端，不再内置固定的 `9000` 默认值：首次打开时输入框为空（或从 `?server=...` / 上次成功登录保存的地址填入），必须提供后端地址才能登录。可以手动填写 `192.168.1.20:9000` 或 `http://192.168.1.20:9000`，或者在页面 URL 后加 `?server=192.168.1.20:9000` 自动填入；成功登录后会记住该地址。登录按钮先向该地址 `POST /api/login` 和 `POST /api/join`，成功后把同一地址改成 `ws://` 或 `wss://` 创建 `WebSocket`，把输入框中的每条消息发送给后端；收到的广播用 `textContent` 放进消息列表，避免把聊天内容当 HTML 执行。

## 运行 Web 应用

打开两个终端，在 `example/chat-web` 目录中直接启动两个子项目（需要已全局安装 `fgo`）：

```bash
# 终端 1：后端
cd example/chat-web
fgo run ./backend -- 9000 secret

# 终端 2：Web 服务器
cd example/chat-web
fgo run ./web -- 8080
```

`fgo run ./backend` 和 `fgo run ./web` 会把目标目录识别为独立项目，自动使用各自目录里的 `go.mod` 和 `fgo.json`，并以该项目目录作为程序工作目录；因此 Web 服务器能直接找到 `site/`。如果还没有全局 `fgo`，也可以分别进入 `backend/` 和 `web/` 目录执行 `go tool fgo run . -- ...`。

浏览器打开 `http://localhost:8080/`，填写：

- Server address：`127.0.0.1:9000` 或 `http://127.0.0.1:9000`（必须填写；如果后端在另一台机器上，填 `http://<后端IP>:9000` 或 `<后端IP>:9000`）
- Invite code：`secret`
- Name：`alice`
- Room：`lobby`

点击 `Login and Join`。再开一个浏览器标签或另一个浏览器窗口，用不同的名字（例如 `bob`）加入同一个房间。任意一边输入消息，两边都会看到 `[名字] 消息`；中文、日文和其他 UTF-8 文本会原样显示。

也可以用 `curl` 单独验证 REST API：

```bash
curl -X POST http://localhost:9000/api/login \
  -H 'Content-Type: application/json' \
  -d '{"invite":"secret","name":"alice"}'
```

邀请码错误时返回 `401` 和 `{"error":"invalid invite code"}`。

## 安全与限制

- 这是纯 HTTP/WebSocket 的内网教学项目，没有 TLS；不要把端口直接暴露到公网。
- 邀请码认证和内存 token 只用于演示，没有密码哈希、过期时间、刷新或撤销机制。
- WebSocket 实现只支持不超过 2048 字节的未分片文本帧；生产环境应使用成熟的 WebSocket 库。
- 聊天记录不持久化；后端重启后会话和房间清空。
- 后端允许任意来源的跨域请求（`Access-Control-Allow-Origin: *`），仅适合本地或可信内网。

到这里，项目已经形成完整的 Web 应用体系：浏览器页面由 FGO Web 服务器托管，REST API 负责简单认证和加入房间，WebSocket 负责实时聊天，所有服务端逻辑都写在纯 FGO 项目里。
