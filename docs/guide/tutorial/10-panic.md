# 第 10 章 panic 处理：predict 与 recover

错误值用于可以预期、需要交给调用方处理的失败；`panic` 表示程序遇到了无法继续正常的意外状态。FGO 用 `predict` 把 Go 中常见的 `defer func() { recover() }()` 写成代码块。

## 本章目标

- 理解 `panic` 与普通 error 的区别；
- 用 `predict` 和 `recover` 保护单个网络连接的处理器；
- 知道 `recover` 只能恢复同一个 goroutine 里的 panic。

## 用 predict 写 defer + recover

Go 的写法是：

```go
defer func() {
    if recovered := recover(); recovered != nil {
        // 记录并处理 panic
    }
}()
```

FGO 写成：

```fgo
predict {
    if using (recovered = recover()) {
        Format.PrintLine("connection panic recovered:", recovered)
    }
}
```

`predict` 生成一个 `defer func() { ... }()`，放在函数体开头；函数后续代码抛出的 panic 会在这里被 `recover()` 接住，程序不会因此退出。`using` 用来判断 `recovered = recover()` 是否成功拿到非 `nil` 的恢复值。

聊天室服务端的连接处理器采用了这个保护：

```fgo
function handleConnection(room: *Room, connection: Net.Connection) {
    predict {
        if using (recovered = recover()) {
            Format.PrintLine("connection panic recovered:", recovered)
        }
    }
    let scanner = BufferIO.NewScanner(connection)
    // ...
}
```

一个客户端处理器发生异常时，只有该处理器所在的 goroutine 结束，服务端仍然继续接受其他客户端。

## 注意事项

- 能预期并需要调用方处理的失败（例如邀请码不匹配、输入读取失败）仍然使用 `throws` / `catch`，不要用 `panic` 代替。
- `recover` 只能恢复调用它的 goroutine 中的 panic；`dispatch` 启动的另一个 goroutine 中的 panic 不会被当前 goroutine 的 `predict` 捕获。
- `predict` 要放在可能触发 panic 的代码之前；它生成的是 defer，不是 try/catch。
- 如果 panic 被捕获，当前函数不会继续从 panic 位置往下执行，而是直接结束并返回命名结果；因此有返回值时要注意调用方拿到的结果。

## 运行验证

`example/chat-room` 的 `handleConnection` 已包含上述 `predict`。正常运行时这段保护不会触发；它作为服务端每个连接的最后一道防线。完整项目见[第 14 章](/guide/tutorial/14-chat-room)。
