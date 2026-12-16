# 第 9 章 错误处理：邀请码校验

从这一章开始进入第二个项目 `fgo-chat`：一个局域网内的命令行聊天室。前八章的静态站点项目不需要删除；本部分围绕仓库里的 `example/chat-room/` 拆解各个主题，最后在第 14 章把完整项目跑起来。

## 本章目标

理解 FGO 中两种错误处理方式的分工：

- `returns` / `throws` 负责把错误作为返回值声明出来；
- `catch` 负责在调用点捕获错误；
- `errors.New` 创建错误文本；
- 命名 error 结果（`throws err`）在省略 error 的 `return` 中会自动返回当前 `err`。

## 用 throws err 声明带错误的结果

聊天室服务端要检查客户端发来的邀请码是否和服务端一致。这个函数没有普通返回值，只可能返回错误：

```fgo
function validateInvite(provided: string, expected: string) throws err {
    if provided == "" {
        err = Errors.New("invite code is required")
        return
    }
    if provided != expected {
        err = Errors.New("invalid invite code")
    }
}
```

这里不需要 `returns (...)`，因为唯一的返回值就是 error；`throws err` 会把 Go 签名声明为 `func validateInvite(provided string, expected string) (err error)`。

- `err` 是函数的结果变量，不需要在函数开头写 `var err error`。
- 给 `err` 赋值后，执行到函数末尾会自动补一个裸 `return`，返回当前命名结果。
- 如果一直没给 `err` 赋值，它自然是 `nil`。
- 显式 `return` 不写 error 时，在 `throws err` 函数里也会补 `err`；未命名的 `throws` 没有可引用的错误变量，才补 `nil`。

如果函数有普通返回值，例如：

```fgo
function parseInvite(text: string) returns (invite: string) throws err {
    invite = String.TrimSpace(text)
    if invite == "" {
        err = Errors.New("invite code is required")
    }
    return invite
}
```

生成时 `return invite` 会变成 `return invite, err`。如果 `err` 没有赋值，返回的 error 就是 `nil`。

## 在调用点用 catch 捕获

调用可能返回错误的函数时，用 `catch`：

```fgo
catch validateInvite(invite, room.Invite) as inviteErr {
    Format.WriteLine(connection, "ERR " + inviteErr.Error())
    connection.Close()
    return
}
```

`catch` 会生成：

```go
if inviteErr := validateInvite(invite, room.Invite); inviteErr != nil {
    ...
}
```

`inviteErr` 只在 catch 块内可见。`serve` 和 `join` 的主流程也使用同样的写法：

```fgo
function serve(port: string, invite: string) throws err {
    let listener = Net.Listen("tcp", "0.0.0.0:" + port)
    catch listener as listenErr {
        err = listenErr
        return
    }
    Format.PrintLine("chat server listening on 0.0.0.0:" + port)
    while true {
        let connection = listener.Accept()
        catch connection as acceptErr {
            Format.PrintLine("accept failed:", acceptErr)
            continue
        }
        dispatch handleConnection(&room, connection)
    }
}
```

`let listener = Net.Listen(...)` 同时返回一个值和 error；紧跟的 `catch listener as listenErr` 只捕获 error，`listener` 本身仍然保留。`Accept` 失败时打印原因后 `continue`，继续等待下一个客户端。

### 补充：`&room` 和 `*Room` 是什么

`serve` 里的 `dispatch handleConnection(&room, connection)` 用到了 `&room`。`room` 的类型是 `Room`，`&room` 的类型是 `*Room`，这是 Go 的指针类型，表示“指向一个 `Room` 值的地址”，不是复制了一份房间。

- `*T` 读作“指向 `T` 的指针”；`&x` 取得变量 `x` 的地址，类型就是 `*T`。
- 下一章会看到 `handleConnection(room: *Room, ...)`，参数写成 `*Room` 表示接收房间地址；函数内用 `room.Clients` 访问的就是原来的房间，Go 会自动解引用。
- 如果参数写成 `Room`（没有 `*`），传参时结构体会被复制。`Room` 里有互斥锁 `Sync.Mutex` 和客户端列表，复制后多个 goroutine 会各锁各的、各改各的列表；所以必须传 `*Room`，让所有连接共享同一个房间。
- 指针的值可以是 `null`；如果指针没有指向有效对象就访问字段，程序会触发 panic。
- 指针类型还会出现在后面的 `*BufferIO.Scanner`（读流）和 `*HTTP.Request`（HTTP 处理器）中；[类型系统](/guide/types)有独立的小节介绍 `*T`。

## 运行与观察

在 `example/chat-room` 目录启动服务端：

```bash
go tool fgo run . -- serve 9000 secret
```

用错误的邀请码启动客户端或在程序里发送错误邀请码，会收到 `ERR invalid invite code`；服务端进程不会因为一个客户端的握手失败退出。

错误处理的原则是：**错误就用 `returns` / `throws` / `catch`；不要用 `panic` 代替正常的输入校验。**
