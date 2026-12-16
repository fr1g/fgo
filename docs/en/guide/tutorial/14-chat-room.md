# Chapter 14: Milestone: Network Chat Application

This chapter combines the error handling, panic protection, class/type, async/dispatch/callback, and stream handling from the previous chapters into a runnable LAN chat room. The complete project is at `example/chat-room/`.

## Features

- One executable contains both the server and the client;
- The server accepts clients by invite code and rejects wrong invite codes;
- Multiple clients stay online at once and messages are broadcast line by line;
- Duplicate client names and invalid UTF-8 names/messages are rejected;
- Clients leave with `/quit`; the server stops with `Ctrl+C`;
- Implemented entirely in pure FGO, using `.fgo/itsmygo/` to declare the required standard library members.

## Project Structure

```text
chat-room/
├── .fgo/
│   └── itsmygo/
│       ├── bufio.itsmygo
│       ├── errors.itsmygo
│       ├── net.itsmygo
│       ├── os.itsmygo
│       ├── strings.itsmygo
│       ├── sync.itsmygo
│       └── unicode/
│           └── utf8.itsmygo
├── .gitignore
├── fgo.json
├── go.mod
├── main.fgo
└── README.md
```

`fgo.json` uses `"mode": "pure"`; all standard library calls are exposed through the formal names in `.fgo/itsmygo/`.

## main.fgo

<<< ../../../../example/chat-room/main.fgo

## Minimal itsmygo Tables

`net.itsmygo`:

<<< ../../../../example/chat-room/.fgo/itsmygo/net.itsmygo

`bufio.itsmygo`:

<<< ../../../../example/chat-room/.fgo/itsmygo/bufio.itsmygo

`sync.itsmygo`:

<<< ../../../../example/chat-room/.fgo/itsmygo/sync.itsmygo

`os.itsmygo`:

<<< ../../../../example/chat-room/.fgo/itsmygo/os.itsmygo

`strings.itsmygo`:

<<< ../../../../example/chat-room/.fgo/itsmygo/strings.itsmygo

`errors.itsmygo`:

<<< ../../../../example/chat-room/.fgo/itsmygo/errors.itsmygo

`utf8.itsmygo`:

<<< ../../../../example/chat-room/.fgo/itsmygo/unicode/utf8.itsmygo

## Run

Start the server in `example/chat-room`:

```bash
cd example/chat-room
go tool fgo run . -- serve 9000 secret
```

The server prints:

```text
chat server listening on 0.0.0.0:9000
```

Open another terminal and join with the same invite code:

```bash
cd example/chat-room
go tool fgo run . -- join 127.0.0.1:9000 secret alice
```

Open one more terminal and join with another name:

```bash
cd example/chat-room
go tool fgo run . -- join 127.0.0.1:9000 secret bob
```

The client output includes its own join message and broadcasts from others:

```text
OK joined as alice
[alice] joined
[bob] joined
[bob] Olá, café!
[alice] ciao!
```

A wrong invite code produces:

```text
join error: invalid invite code
```

Type `/quit` to leave the client; after a disconnect the server broadcasts `[name] left`.

## LAN Access

The server listens on `0.0.0.0:9000`; on another device in the same LAN, use the server machine's LAN IP as the server address:

```bash
go tool fgo run . -- join 192.168.1.20:9000 secret alice
```

If another machine cannot connect, check that the server machine's firewall allows TCP port 9000 and that both machines are on the same routable LAN.

## Security Notes

This is a simple chat room **for LAN learning only**:

- It uses plain TCP with no TLS; chat messages travel in cleartext on the LAN;
- The invite code is only a simple handshake password, not an account system or strong authentication;
- There is no login, authorization, rate limiting, message persistence, or message size limit;
- Do not expose it directly to the public internet; for public use, put it behind TLS and authentication at minimum.

With this, the second project is complete: from error handling, panic protection, class/type, and asynchronous concurrency to a runnable LAN chat room. Taken together, the `predict` guard, the `Room.Guard` mutex, and the per-connection scanner explain why this small program remains predictable while multiple clients talk at the same time.
