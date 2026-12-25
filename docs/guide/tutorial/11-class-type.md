# 第 11 章 class 与 type：连接、客户端和房间

FGO 保留 Go 的 `type`、接口和结构体，同时提供 `class` 语法糖，把字段、方法、构造函数和接口实现检查写在一起。聊天室用它来描述客户端和房间。

## 本章目标

- 用 `type ... interface` 定义接口；
- 用 `class ... realize ...` 定义客户端类并实现接口；
- 用 `type ... struct` 和带 receiver 的方法操作房间状态；
- 理解 `class` 生成的 struct、方法、构造函数和 `realize` 断言。

## 接口与客户端 class

```fgo
type Messenger interface {
    Send(message: string)
}

class Client realize Messenger {
    Name: string
    Connection: Net.Connection

    function Send(message: string) {
        Format.WriteLine(this.Connection, message)
    }
}
```

`class Client realize Messenger` 会生成：

```go
type Client struct {
    Name       string
    Connection Net.Connection
}

func (this *Client) Send(message string) {
    Format.WriteLine(this.Connection, message)
}

func ___ConstructorClient(Name string, Connection Net.Connection) *Client {
    return &Client{Name: Name, Connection: Connection}
}

var _ Messenger = (*Client)(nil)
```

- 字段写在 class 体内，生成 struct 字段；
- `function` 方法生成指针 receiver 方法（`this` 的类型是 `*Client`），调用时操作的是同一个对象；`new Client(...)` 也返回 `*Client`；
- `realize` 生成编译期接口断言，接口没有实现时 Go 编译器会报错；
- `this` 表示当前对象（ **「纯」** 模式只接受 `this`）；
- class 还会生成 `___ConstructorClient(...)` 构造函数，FGO 源码通过 `new Client(name, connection)` 调用它；聊天室就是用 `new Client(name, connection)` 创建客户端并传入已经读取到的连接。

这里的方法名保持 Go 原名：itsmygo 只映射包级成员，方法名不做 FGO 重命名，`Send` 在客户端和接口中保持同名。

## 房间 type 与 receiver 方法

房间需要保存邀请码、客户端列表和并发保护。它不是 class 糖，而是普通的 `type` struct 加 receiver 方法：

```fgo
type Room struct {
    Invite: string
    Clients: (*Client)/[]
    Guard: Sync.Mutex
}

function (room: *Room) Join(client: *Client) returns (ok: bool) {
    room.Guard.Lock()
    for (let index = 0; index < len(room.Clients); index++) {
        if room.Clients[index].Name == client.Name {
            room.Guard.Unlock()
            return false
        }
    }
    room.Clients = append(room.Clients, client)
    room.Guard.Unlock()
    return true
}
```

- `Clients: (*Client)/[]` 是 `[]*Client` 切片，保存 `new Client(...)` 返回的客户端指针；
- `Guard: Sync.Mutex` 保护对客户端切片的读写；
- `function (room: *Room) ...` 声明带 receiver 的方法；
- `Join` 检查重名，成功加入返回 `true`，重名返回 `false`；
- `Remove` 从切片中删除指定名字的客户端，`Broadcast` 遍历客户端发送消息。

`Room` 值以指针 `&room` 传给每个连接处理函数，这样多个 goroutine 共享同一个房间状态，而不是复制互斥锁和客户端列表。

## class 与 type 怎么选

- 需要“字段 + 若干方法 + 可选接口断言”的小型对象时，`class` 更集中；
- 需要清晰表达底层数据结构、值语义或切片/互斥锁字段时，`type ... struct` + receiver 方法更直观；
- `servantof` 和 `base` 用于把 Go 的嵌入和显式调用嵌入字段方法写成更明确的语法，聊天室不需要继承关系，因此没有使用它们。
