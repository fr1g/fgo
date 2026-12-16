# Chapter 10: Panic Handling: predict and recover

Errors represent failures that are expected and should be handled by the caller; `panic` means the program has reached an unexpected state it cannot continue from normally. FGO uses `predict` to write the usual Go `defer func() { recover() }()` pattern as a block.

## Goals for This Chapter

- Understand the difference between `panic` and an ordinary error;
- Protect a single network connection handler with `predict` and `recover`;
- Know that `recover` can only recover a panic in the same goroutine.

## Writing defer + recover with predict

In Go:

```go
defer func() {
    if recovered := recover(); recovered != nil {
        // record and handle the panic
    }
}()
```

In FGO:

```fgo
predict {
    if using (recovered = recover()) {
        Format.PrintLine("connection panic recovered:", recovered)
    }
}
```

`predict` generates a `defer func() { ... }()` at the point where it appears; panics raised by the remaining statements of the function are caught by `recover()` here, so the process does not exit. `using` checks whether `recovered = recover()` produced a non-`nil` recovery value.

The chat server's connection handler uses this guard:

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

If one client handler panics, only the goroutine running that handler ends; the server continues accepting other clients.

## Caveats

- Expected failures that the caller should handle (for example an invite mismatch or a read failure) still use `throws` / `catch`; do not replace them with `panic`.
- `recover` only recovers panics in the goroutine that calls it; a panic in a goroutine started by `dispatch` is not caught by the current goroutine's `predict`.
- Place `predict` before code that may panic; it generates a defer, not a try/catch.
- If a panic is recovered, the current function does not resume after the panicking statement; it returns and yields the named results. Take care when the function has return values.

## Verify

`handleConnection` in `example/chat-room` already contains this `predict`. It does not trigger during normal operation; it is a last line of defense for each server connection. See [Chapter 14](/en/guide/tutorial/14-chat-room) for the complete project.
