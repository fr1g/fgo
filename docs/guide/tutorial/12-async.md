# 第 12 章 async、dispatch、callback：并发处理连接

聊天室服务端同时服务多个客户端：接受连接的循环不能停下来等某一个客户端读完所有消息。FGO 用 `dispatch` 启动 goroutine，用 `async function` 和 `callback` 把回调式异步函数写得更直观。

## 本章目标

- 用 `dispatch handleConnection(...)` 为每个连接启动 goroutine；
- 用 `async function` 自动把函数体包装进 goroutine；
- 理解 `callback(...) name` 参数如何生成 `func(...)` 类型；
- 知道共享的房间状态为什么要用互斥锁保护。

## dispatch：启动连接处理器

服务端接受连接后不直接调用处理器阻塞当前循环，而是使用 `dispatch`：

```fgo
while true {
    let connection = listener.Accept()
    catch connection as acceptErr {
        Format.PrintLine("accept failed:", acceptErr)
        continue
    }
    dispatch handleConnection(&room, connection)
}
```

`dispatch handleConnection(&room, connection)` 生成：

```go
go handleConnection(&room, connection)
```

`dispatch` 也支持代码块：`dispatch { handleConnection(&room, connection) }` 会生成 `go func() { ... }()`。本章使用调用形式，每个客户端连接都有自己的 goroutine，主循环马上回去等待下一个连接。

`&room` 把房间地址传给 goroutine，多个连接共享同一个 `Room`；`Join`、`Remove` 和 `Broadcast` 通过 `Room.Guard` 互斥锁保护客户端列表。

## async function 与 callback

客户端连上服务端后，需要持续读取服务端广播的消息，同时主流程还要读取用户从标准输入输入的内容。读取服务端消息的函数写成：

```fgo
async function readStream(scanner: *BufferIO.Scanner, connection: Net.Connection, callback() finished) {
    for scanner.Scan() {
        Format.PrintLine(scanner.Text())
    }
    finished()
}
```

scanner 参数类型 `*BufferIO.Scanner` 是指针类型：`BufferIO.NewScanner(...)` 返回的就是 `*BufferIO.Scanner`。传入指针让后台读取使用同一个 scanner 和它的缓冲状态，而不是复制一份扫描器。

`callback() finished` 生成 Go 参数 `finished func()`。`async function` 生成的函数体没有显式 `dispatch { ... }` 块，因此整个函数体会被包进一个 `go func() { ... }()`：

```go
func readStream(scanner *BufferIO.Scanner, connection Net.Connection, finished func()) {
    go func() {
        for scanner.Scan() {
            Format.PrintLine(scanner.Text())
        }
        finished()
    }()
}
```

调用处传入普通函数字面量作为回调，连接关闭时由回调关闭网络连接：

```fgo
readStream(scanner, connection, function() {
    connection.Close()
})
```

调用 `readStream` 后它立刻返回，主 goroutine 继续执行读取标准输入的循环；读取线程则在后台接收广播。客户端退出时关闭连接，服务端读到 EOF 后广播 `[name] left`。

## 规则回顾

- `dispatch call()` 生成 `go call()`；`dispatch { ... }` 生成 `go func() { ... }()`。
- 没有 `dispatch { ... }` 的 `async function` 会把整个函数体包成一个 goroutine。
- 如果函数体里已经有多个 `dispatch { ... }`，每个块各自生成 `go func`，不再额外包装整个函数体。
- `callback(type...) name` 生成 `name func(type...)`；回调参数本身不会自动在后台运行，是否异步由 `async` 或 `dispatch` 决定。
- 共享变量必须自己保证并发安全；`Room` 用 `Sync.Mutex` 保护客户端切片。
