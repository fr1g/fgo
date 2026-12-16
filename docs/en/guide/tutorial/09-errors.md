# Chapter 9: Error Handling: Invite Code Validation

Starting with this chapter, we move to a second project, `fgo-chat`: a command-line chat room for a local network. The static site project from the first eight chapters does not need to be deleted; this part walks through the topics using the complete project in `example/chat-room/` and finally runs the full project in Chapter 14.

## Goals for This Chapter

Understand how the two error-handling mechanisms divide their work:

- `returns` / `throws` declare errors as return values;
- `catch` captures errors at the call site;
- `errors.New` creates an error message;
- a named error result (`throws err`) is returned automatically by a `return` that omits the error.

## Declaring a Result with an Error

The chat server must check whether the invite code sent by a client matches the server's code. This function has no ordinary return value and can only return an error:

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

No `returns (...)` is needed because the only result is an error; `throws err` declares the Go signature `func validateInvite(provided string, expected string) (err error)`.

- `err` is a result variable; there is no need to write `var err error` at the top of the function.
- After `err` is assigned, reaching the end of the function automatically inserts a naked `return`, which returns the current named result.
- If `err` is never assigned, it is naturally `nil`.
- When an explicit `return` omits the error, a `throws err` function appends `err`; an unnamed `throws` function has no error variable to reference, so it appends `nil`.

If a function has an ordinary return value, for example:

```fgo
function parseInvite(text: string) returns (invite: string) throws err {
    invite = String.TrimSpace(text)
    if invite == "" {
        err = Errors.New("invite code is required")
    }
    return invite
}
```

then `return invite` becomes `return invite, err`. If `err` has not been assigned, the returned error is `nil`.

## Catching Errors at the Call Site

When calling a function that may return an error, use `catch`:

```fgo
catch validateInvite(invite, room.Invite) as inviteErr {
    Format.WriteLine(connection, "ERR " + inviteErr.Error())
    connection.Close()
    return
}
```

`catch` generates:

```go
if inviteErr := validateInvite(invite, room.Invite); inviteErr != nil {
    ...
}
```

`inviteErr` is visible only inside the catch block. The main flows of `serve` and `join` use the same pattern:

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

`let listener = Net.Listen(...)` returns both a value and an error; the immediately following `catch listener as listenErr` captures only the error while `listener` remains available. When `Accept` fails, it prints the reason and executes `continue` to wait for the next client.

### Note: What Are `&room` and `*Room`?

`serve` uses `dispatch handleConnection(&room, connection)`. `room` has type `Room`, and `&room` has type `*Room`: this is Go's pointer type, meaning "the address of a `Room` value", not a copy of the room.

- `*T` is read as "a pointer to `T`"; `&x` takes the address of the variable `x` and has type `*T`.
- The next chapter shows `handleConnection(room: *Room, ...)`; a parameter written as `*Room` receives the address of a room, and `room.Clients` inside the function accesses the original room (Go dereferences it automatically).
- If the parameter were `Room` without `*`, passing it would copy the struct. `Room` contains the mutex `Sync.Mutex` and the client list; copied across goroutines, each copy would lock and modify its own list. We must pass `*Room` so every connection shares the same room.
- A pointer can be `null`; accessing fields through an invalid pointer causes a panic.
- Pointer types also appear later as `*BufferIO.Scanner` (stream reading) and `*HTTP.Request` (HTTP handlers). See [Type System](/en/guide/types) for a dedicated section on `*T`.

## Run and Observe

Start the server in the `example/chat-room` directory:

```bash
go tool fgo run . -- serve 9000 secret
```

Starting a client with a wrong invite code receives `ERR invalid invite code`; the server process does not exit because one client fails the handshake.

The principle is: **use `returns` / `throws` / `catch` for expected errors; do not use `panic` as ordinary input validation.**
