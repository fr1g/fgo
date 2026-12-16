# Examples

The snippets below are complete `main` packages that can be placed in `.fgo` files and run directly (requires `go.mod` and `fgo.json` to be set up in the project first).

::: warning About modes
These examples follow the `wild` style: some use Go's native `import` while calling FGO formal member names. They cannot be placed as-is in a `pure` project. **"Pure"** mode requires FGO imports and explicit member rules; see [Standard Library Mapping](/en/guide/stdlib) and [Hands-on Tutorial](/en/guide/tutorial/).
:::

## Hello

```fgo
package main

import "fmt"

function main() {
    let message = "Hello, FGO!"
    Format.PrintLine(message)
}
```

## Types and Destructuring

```fgo
package main

import "fmt"

type Item struct {
    Name:  string
    Count: int
}

const [prefix, suffix]: string = ["[", "]"]

function build() returns (items: Item/[]) {
    return Item/[]{
        Item{Name: "alpha", Count: 2},
    }
}

function main() {
    let [index, limit] = [0, 2]
    let items = build()
    let fixed = int[2]{1, 2}
    let values = int/[]{index, limit}
    Format.PrintLine(prefix+items[index].Name+suffix, fixed, values)
}
```

## Generics

```fgo
package main

import "fmt"

type Box<T: any> struct {
    Value: T
}

function identity<T: any>(value: T) returns (out: T) {
    out = value
    return
}

function main() {
    let box = from Box<int>{Value: 42}
    let same = from identity<int>(box.Value)
    var nested: from Box<(Box<int>)> = from Box<(Box<int>)>{Value: box}
    _ = nested
    Format.PrintLine(box.Value, same)
}
```

Nested generic arguments need a layer of parentheses, written as `Box<(Box<int>)>`; an unparenthesized `Box<Box<int>>` is treated as `>>` and reports an error.

## Error Handling

```fgo
package main

import (
    "fmt"
    "strconv"
)

function parse(text: string) returns (value: int) throws err {
    let parsed, parseErr = Text.ToInteger(text)
    value = parsed
    err = parseErr
    return
}

function main() {
    let value = parse("42")
    catch value as numberErr {
        panic(numberErr)
    }
    Format.PrintLine(value)
}
```

## Repository Examples

Standalone projects corresponding chapter by chapter to the [Hands-on Tutorial](/en/guide/tutorial/) are located in `example/doc-startup/`:

```text
example/doc-startup/01-hello-world/
example/doc-startup/02-standard-input/
example/doc-startup/02-standard-input-scan/
example/doc-startup/02-standard-input-scan-go/
example/doc-startup/03-functions/
example/doc-startup/04-site-config/
example/doc-startup/05-check-config/
example/doc-startup/06-http-server/
example/doc-startup/07-web-page/
example/doc-startup/08-final-server/
```

Chapters 1 through 8 are each an independent FGO project with `go tool` already configured; run from the repository root:

```bash
cd example/doc-startup/01-hello-world
go tool fgo run .

cd ../08-final-server
go tool fgo run .
```

You can also use a globally installed `fgo run .`. The styles for chapters 7 and 8 are provided by the Tailwind CSS Play CDN, so previewing the styles requires a network connection.

`02-standard-input-scan/` is the extended FGO project for chapter 2 using `Format.Scan` + `out`; `02-standard-input-scan-go/` is a plain Go counterpart of the same process, run with `go run .`.

The complete project for Part 2 (Chapters 9 through 14) is at `example/chat-room/`: a local-network command-line chat room with invite-code joining, multi-client broadcast, and UTF-8 text:

```bash
cd example/chat-room
go tool fgo run . -- serve 9000 secret
```

Open another terminal and join:

```bash
go tool fgo run . -- join 127.0.0.1:9000 secret alice
```

The project uses **pure** mode; the required standard library members are declared through `.fgo/itsmygo/`. See [Chapter 14](/en/guide/tutorial/14-chat-room) for the full walkthrough.

Chapter 15 extends the chat room into a web app made of a backend and a web server, located at `example/chat-web/`. With a globally installed `fgo`, start both subprojects directly from that directory:

```bash
# Terminal 1: REST + WebSocket backend
cd example/chat-web
fgo run ./backend -- 9000 secret

# Terminal 2: static web server
cd example/chat-web
fgo run ./web -- 8080
```

`fgo run ./backend` and `fgo run ./web` recognize each target's own `go.mod` / `fgo.json` project root and run in that directory; you can also enter each subdirectory and use `go tool fgo run . -- ...`.

Open `http://localhost:8080/` in a browser, enter the backend address (for example `127.0.0.1:9000`), invite code `secret`, a name, and a room, then log in and join. If the backend runs on another machine, enter that machine's IP and port, or open `http://localhost:8080/?server=192.168.1.20:9000` to prefill it; a successful login remembers the address. See [Chapter 15](/en/guide/tutorial/15-web-chat) for the full walkthrough.

Each example project includes a corresponding `.gitignore`: it ignores `.gengo/`, `/app`, and `.fgo/*`, and keeps `.fgo/itsmygo/`; the root `fgo.json` is not affected.
