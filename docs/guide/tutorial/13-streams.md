# 第 13 章 处理流：TCP、行协议与 UTF-8

网络连接本质上是一个双向字节流。聊天室用“一行一条消息”的文本协议把字节流切成消息，并在写入和读取时验证 UTF-8，让中文、日文等文本可以正常传输。

## 本章目标

- 用项目 `.fgo/itsmygo/` 对照表开放 `net`、`bufio`、`sync`、`os`、`strings`、`errors` 和 `unicode/utf8` 中用到的成员；
- 用 `BufferIO.NewScanner` 按行读取 `Net.Connection` 流；
- 用 `Format.WriteLine` 向连接写入一行；
- 用协议行 `JOIN`、`OK`、`ERR` 区分握手和聊天消息；
- 用 `UTF8.ValidString` 拒绝非法 UTF-8。

## 为纯模式补充标准库成员

内置 `net`、`bufio` 等表只提供包名映射， **「纯」** 模式不会导出没有正式名称的成员。聊天室在 `.fgo/itsmygo/` 下新增最小对照表，例如：

```text
// .fgo/itsmygo/net.itsmygo
net = Net
Listen = Listen
Dial = Dial
Conn = Connection
```

```text
// .fgo/itsmygo/bufio.itsmygo
bufio = BufferIO
NewScanner = NewScanner
Scanner = Scanner
```

其他表见 `example/chat-room/.fgo/itsmygo/`。这样源码可以继续写 **「纯」** 模式的 `Net.Listen`、`Net.Dial`、`BufferIO.NewScanner`，不需要切回 `wild`。类型方法名保持 Go 原名：`connection.Close()`、`scanner.Scan()`、`listener.Accept()` 等方法不由 itsmygo 重命名。

## 连接与监听

服务端监听所有内网网卡：

```fgo
let listener = Net.Listen("tcp", "0.0.0.0:" + port)
```

客户端连接服务端地址：

```fgo
let connection = Net.Dial("tcp", server)
```

`listener.Accept()` 返回一个新的 `Net.Connection`；`Net.Connection` 实现了 `io.Reader` 和 `io.Writer`，所以可以直接交给 `BufferIO.NewScanner` 读取，也可以作为 `Format.WriteLine` 的写入目标。

## 按行读取和写入

```fgo
let scanner = BufferIO.NewScanner(connection)
if !scanner.Scan() {
    connection.Close()
    return
}
let fields = String.Fields(scanner.Text())
```

- `scanner.Scan()` 读取下一行，成功返回 `true`，到达连接末尾返回 `false`；
- `scanner.Text()` 返回不含换行符的当前行；
- 读取端要用同一个 scanner 连续读取握手行和后续消息，不能对同一个连接创建第二个 scanner，否则第一个 scanner 可能已经缓冲了后续数据；
- 写入一行使用 `Format.WriteLine(connection, message)`，它会自动在末尾追加换行。

## 行协议

客户端连接后先发送：

```text
JOIN <invite> <name>
```

服务端验证邀请码和名字后回复：

```text
OK joined as <name>
```

失败时回复：

```text
ERR invite code is required
ERR invalid invite code
ERR invalid name
ERR name already taken
```

握手成功后，双方发送的每一行都会广播为：

```text
[<name>] <message>
```

协议只用空格分隔握手字段；名字不允许包含空格，消息本身可以包含空格和任意合法 UTF-8 文本。

## 验证 UTF-8

Go 的 `net.Conn` 按字节读写，TCP 本身不理解字符编码。聊天室在握手名字和每条消息进入广播前检查：

```fgo
if !UTF8.ValidString(name) {
    Format.WriteLine(connection, "ERR invalid name")
    connection.Close()
    return
}
```

消息循环里：

```fgo
if !UTF8.ValidString(message) {
    Format.WriteLine(connection, "ERR invalid UTF-8")
    continue
}
```

`UTF8.ValidString` 来自 `unicode/utf8` 的对照表：

```text
// .fgo/itsmygo/unicode/utf8.itsmygo
utf8 = UTF8
ValidString = ValidString
```

因此“支持 UTF-8”不是只打印几个中文字符，而是明确检查输入字节是否是合法 UTF-8，再按行广播。`BufferIO.NewScanner` 默认按 `\n` 切分并剥离 `\r\n`，可以同时处理 Unix 和 Windows 客户端发来的行结束符。
