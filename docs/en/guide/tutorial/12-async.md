# Chapter 12: async, dispatch, and callback: Concurrency for Connections

The chat server serves multiple clients at once: the accept loop must not stop and wait for one client to finish reading. FGO uses `dispatch` to start goroutines and `async function` with `callback` to make callback-style asynchronous functions readable.

## Goals for This Chapter

- Start a goroutine for each connection with `dispatch handleConnection(...)`;
- Let `async function` automatically wrap the function body in a goroutine;
- Understand how `callback(...) name` parameters generate `func(...)` types;
- Know why shared room state must be protected by a mutex.

## dispatch: Starting Connection Handlers

After accepting a connection, the server does not call the handler directly (which would block the accept loop); it uses `dispatch`:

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

`dispatch handleConnection(&room, connection)` generates:

```go
go handleConnection(&room, connection)
```

`dispatch` also accepts a block: `dispatch { handleConnection(&room, connection) }` generates `go func() { ... }()`. In this chapter we use the call form, so every client connection has its own goroutine and the accept loop immediately returns to wait for the next connection.

`&room` passes the room address to the goroutine, so all connections share one `Room`; `Join`, `Remove`, and `Broadcast` protect the client list with the `Room.Guard` mutex.

## async function and callback

After connecting, a client must continuously read broadcast messages from the server while the main flow reads what the user types on standard input. The function that reads messages from the server is written as:

```fgo
async function readStream(scanner: *BufferIO.Scanner, connection: Net.Connection, callback() finished) {
    for scanner.Scan() {
        Format.PrintLine(scanner.Text())
    }
    finished()
}
```

The scanner parameter type `*BufferIO.Scanner` is a pointer type: `BufferIO.NewScanner(...)` returns `*BufferIO.Scanner`. Passing the pointer lets the background reader use the same scanner and its buffered state instead of copying the scanner.

`callback() finished` generates the Go parameter `finished func()`. The `async function` body has no explicit `dispatch { ... }` blocks, so the whole function body is wrapped in one `go func() { ... }()`:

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

At the call site we pass an ordinary function literal as the callback; when the stream closes, the callback closes the network connection:

```fgo
readStream(scanner, connection, function() {
    connection.Close()
})
```

Calling `readStream` returns immediately; the main goroutine continues the standard-input loop while the reader runs in the background. When the client exits it closes the connection; the server sees EOF and broadcasts `[name] left`.

## Rules

- `dispatch call()` generates `go call()`; `dispatch { ... }` generates `go func() { ... }()`.
- An `async function` with no `dispatch { ... }` wraps its whole body in one goroutine.
- If the body already contains multiple `dispatch { ... }` blocks, each block generates its own `go func` and the whole body is not wrapped again.
- `callback(type...) name` generates `name func(type...)`; the callback argument does not automatically run in the background—`async` or `dispatch` decides that.
- Shared variables must be made concurrency-safe by the programmer; `Room` protects its client slice with `Sync.Mutex`.
