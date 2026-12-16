# fgo-chat-room

一个使用 FGO 编写的局域网命令行聊天室。服务端和客户端在同一个程序里，通过邀请码加入，消息按行广播，支持 UTF-8 文本。

## 运行

在项目目录中执行：

```bash
# 启动服务端（监听所有网卡的 9000 端口）
go tool fgo run . -- serve 9000 secret

# 另开终端，加入聊天室
go tool fgo run . -- join 127.0.0.1:9000 secret alice
```

局域网中的其他机器把 `127.0.0.1` 换成服务端的内网 IP 即可。客户端输入 `/quit` 离开，按 `Ctrl+C` 停止服务端。

协议是 UTF-8 文本行：

- `JOIN <invite> <name>`：客户端握手。
- `OK joined as <name>` / `ERR <message>`：服务端响应。
- 之后每行文本都会广播为 `[<name>] <message>`。

`.fgo/itsmygo/` 是本项目在**「纯」**模式下为 `net`、`bufio`、`sync`、`os`、`strings`、`errors` 和 `unicode/utf8` 中用到的成员添加的对照表。
