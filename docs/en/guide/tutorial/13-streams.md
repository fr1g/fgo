# Chapter 13: Handling Streams: TCP, Line Protocol, and UTF-8

A network connection is essentially a bidirectional byte stream. The chat room turns that byte stream into messages with a text protocol of "one message per line" and validates UTF-8 while reading and writing, so Chinese, Japanese, and other text can be transferred correctly.

## Goals for This Chapter

- Expose the required members of `net`, `bufio`, `sync`, `os`, `strings`, `errors`, and `unicode/utf8` through project `.fgo/itsmygo/` tables;
- Read a `Net.Connection` stream line by line with `BufferIO.NewScanner`;
- Write one line to a connection with `Format.WriteLine`;
- Distinguish handshake and chat messages using the protocol lines `JOIN`, `OK`, and `ERR`;
- Reject invalid UTF-8 with `UTF8.ValidString`.

## Adding Standard Library Members for pure Mode

Built-in tables for `net`, `bufio`, and the others provide only package-name mappings; **pure** mode does not export members without a formal name. The chat room adds minimal tables under `.fgo/itsmygo/`, for example:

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

The other tables are in `example/chat-room/.fgo/itsmygo/`. This lets pure-mode source use `Net.Listen`, `Net.Dial`, and `BufferIO.NewScanner` without switching back to `wild`. Method names keep their Go names: `connection.Close()`, `scanner.Scan()`, and `listener.Accept()` are not renamed by itsmygo.

## Listening and Connecting

The server listens on all LAN interfaces:

```fgo
let listener = Net.Listen("tcp", "0.0.0.0:" + port)
```

The client connects to the server address:

```fgo
let connection = Net.Dial("tcp", server)
```

`listener.Accept()` returns a new `Net.Connection`. `Net.Connection` implements `io.Reader` and `io.Writer`, so it can be passed directly to `BufferIO.NewScanner` for reading or to `Format.WriteLine` as the write target.

## Reading and Writing Lines

```fgo
let scanner = BufferIO.NewScanner(connection)
if !scanner.Scan() {
    connection.Close()
    return
}
let fields = String.Fields(scanner.Text())
```

- `scanner.Scan()` reads the next line, returning `true` on success and `false` at the end of the connection;
- `scanner.Text()` returns the current line without the trailing newline;
- keep using the same scanner for the handshake line and subsequent messages; creating a second scanner for the same connection can lose data already buffered by the first scanner;
- write one line with `Format.WriteLine(connection, message)`, which appends a newline automatically.

## Line Protocol

After connecting, the client first sends:

```text
JOIN <invite> <name>
```

After checking the invite code and name, the server replies:

```text
OK joined as <name>
```

On failure it replies:

```text
ERR invite code is required
ERR invalid invite code
ERR invalid name
ERR name already taken
```

After a successful handshake, every line sent by either side is broadcast as:

```text
[<name>] <message>
```

The handshake uses spaces to separate fields; names cannot contain spaces, while messages may contain spaces and any valid UTF-8 text.

## Validating UTF-8

Go's `net.Conn` reads and writes bytes; TCP itself knows nothing about character encoding. The chat room checks the handshake name and every message before broadcasting:

```fgo
if !UTF8.ValidString(name) {
    Format.WriteLine(connection, "ERR invalid name")
    connection.Close()
    return
}
```

Inside the message loop:

```fgo
if !UTF8.ValidString(message) {
    Format.WriteLine(connection, "ERR invalid UTF-8")
    continue
}
```

`UTF8.ValidString` comes from the `unicode/utf8` table:

```text
// .fgo/itsmygo/unicode/utf8.itsmygo
utf8 = UTF8
ValidString = ValidString
```

So "UTF-8 support" does not just mean printing a few Chinese characters: it explicitly verifies that incoming bytes are valid UTF-8 before broadcasting by line. `BufferIO.NewScanner` splits on `\n` and strips `\r\n` by default, so it handles line endings from both Unix and Windows clients.
