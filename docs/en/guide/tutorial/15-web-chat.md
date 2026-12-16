# Chapter 15: Web App: REST API, WebSocket, and Frontend

The chat room in Chapter 14 is a terminal TCP program. This chapter turns it into a web app: one FGO backend provides a REST API and a WebSocket channel, and another FGO web server hosts the HTML, JavaScript, and CSS page. The browser logs in and joins a room with REST, then chats in real time over WebSocket.

## Architecture

```text
Browser (HTML + JavaScript)
  ├─ GET  /                   -> web server :8080 serves site/index.html
  ├─ GET  /app.js, /style.css -> web server :8080 serves static files
  ├─ POST /api/login          -> backend :9000 exchanges invite code for a token
  ├─ POST /api/join           -> backend :9000 joins a room with a Bearer token
  └─ GET  /ws?token=&room=    -> backend :9000 WebSocket text chat
```

Both programs are **pure** mode FGO projects:

- `example/chat-web/backend/`: REST + WebSocket backend, listens on TCP 9000 by default.
- `example/chat-web/web/`: static web server, listens on TCP 8080 by default and hosts the page in `site/`.

The backend only handles data and connections; the page is served by a separate web server. Refreshing the page or changing styles does not affect the backend, and other clients can reuse the backend API.

## Project Structure

```text
example/chat-web/
├── README.md
├── backend/
│   ├── .fgo/itsmygo/
│   │   ├── crypto/sha1.itsmygo
│   │   ├── encoding/base64.itsmygo
│   │   ├── encoding/json.itsmygo
│   │   ├── errors.itsmygo
│   │   ├── io.itsmygo
│   │   ├── net.itsmygo
│   │   ├── net/http.itsmygo
│   │   ├── os.itsmygo
│   │   ├── strings.itsmygo
│   │   ├── sync.itsmygo
│   │   ├── time.itsmygo
│   │   └── unicode/utf8.itsmygo
│   ├── fgo.json
│   ├── go.mod
│   └── main.fgo
└── web/
    ├── .fgo/itsmygo/
    │   ├── net/http.itsmygo
    │   └── os.itsmygo
    ├── fgo.json
    ├── go.mod
    ├── main.fgo
    └── site/
        ├── index.html
        ├── app.js
        └── style.css
```

## REST API

The backend provides three entry points:

| Method and path | Purpose | Request | Success response |
|---|---|---|---|
| `POST /api/login` | Authenticate with an invite code and get a token | JSON `{"invite":"secret","name":"alice"}` | JSON `{"token":"...","name":"alice"}` |
| `POST /api/join` | Join or create a room with a token | Header `Authorization: Bearer <token>`, JSON `{"room":"lobby"}` | JSON `{"name":"alice","room":"lobby"}` |
| `GET /ws?token=<token>&room=<room>` | Upgrade to WebSocket and enter the room | Query parameters | `101 Switching Protocols` |

Errors use JSON `{"error":"..."}` with the matching status: `400` for malformed JSON or invalid name/room, `401` for an invalid invite code or token, and `405` for a disallowed method. Responses include `Access-Control-Allow-Origin: *`, so the page on port 8080 can call the backend on port 9000; `OPTIONS` preflight requests return `204` directly.

Authentication is a simple invite-code exchange for a token: after login the token is stored in the backend's in-memory session list, and the client sends it in the `/api/join` request header. `/api/join` updates the session's room and creates the room. A WebSocket connection must supply both the token and the room name already joined. Tokens are generated from the current time and are intended for intranet demos only.

Backend handler functions have the signature `function handleLogin(writer: HTTP.ResponseWriter, request: *HTTP.Request)`. `*HTTP.Request` is the request pointer passed by `net/http`: one request corresponds to one request object, and reading `request.Method`, `request.Header`, `request.URL`, and `request.Body` operates on that request rather than copying the whole request. `writer.Header().Set(...)` writes response headers through the `HTTP.ResponseWriter` interface, whose implementation is provided by `net/http`.

## Backend main.fgo

<<< ../../../../example/chat-web/backend/main.fgo

## Backend itsmygo Tables

`crypto/sha1.itsmygo`:

<<< ../../../../example/chat-web/backend/.fgo/itsmygo/crypto/sha1.itsmygo

`encoding/base64.itsmygo`:

<<< ../../../../example/chat-web/backend/.fgo/itsmygo/encoding/base64.itsmygo

`encoding/json.itsmygo`:

<<< ../../../../example/chat-web/backend/.fgo/itsmygo/encoding/json.itsmygo

`errors.itsmygo`:

<<< ../../../../example/chat-web/backend/.fgo/itsmygo/errors.itsmygo

`io.itsmygo`:

<<< ../../../../example/chat-web/backend/.fgo/itsmygo/io.itsmygo

`net.itsmygo`:

<<< ../../../../example/chat-web/backend/.fgo/itsmygo/net.itsmygo

`net/http.itsmygo`:

<<< ../../../../example/chat-web/backend/.fgo/itsmygo/net/http.itsmygo

`os.itsmygo`:

<<< ../../../../example/chat-web/backend/.fgo/itsmygo/os.itsmygo

`strings.itsmygo`:

<<< ../../../../example/chat-web/backend/.fgo/itsmygo/strings.itsmygo

`sync.itsmygo`:

<<< ../../../../example/chat-web/backend/.fgo/itsmygo/sync.itsmygo

`time.itsmygo`:

<<< ../../../../example/chat-web/backend/.fgo/itsmygo/time.itsmygo

`unicode/utf8.itsmygo`:

<<< ../../../../example/chat-web/backend/.fgo/itsmygo/unicode/utf8.itsmygo

## WebSocket Handshake and Frames

The backend implements a WebSocket server with only the Go standard library, in two steps.

1. **Handshake**: after the `GET /ws` handler validates the token and room, it reads `Sec-WebSocket-Key`, computes `Base64(SHA1(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))`, takes over the underlying TCP connection through `HTTP.Hijacker`, and writes `101 Switching Protocols` with `Sec-WebSocket-Accept`.
2. **Frames**: text frames from clients must be masked. It reads the 2-byte header, extended length, 4-byte mask, and payload, XORs away the mask to get UTF-8 text, and writes unmasked text frames (`0x81` first byte) when sending. The code handles one unfragmented text frame up to 2048 bytes and does not handle fragmentation, compression, or binary messages; that is enough for this tutorial chat room.

After a connection succeeds, the server sends `OK <name> joined <room>`, then broadcasts `[<name>] joined` to clients in the same room. Every chat message is broadcast as `[<name>] <message>`, and a disconnect broadcasts `[<name>] left`. A duplicate name receives `ERR name already taken`. Every name and message is checked with `UTF8.ValidString`.

## Web Server

The web server is a separate minimal FGO project that serves the files in `site/` to the browser:

<<< ../../../../example/chat-web/web/main.fgo

Its tables are only:

`net/http.itsmygo`:

<<< ../../../../example/chat-web/web/.fgo/itsmygo/net/http.itsmygo

`os.itsmygo`:

<<< ../../../../example/chat-web/web/.fgo/itsmygo/os.itsmygo

## Frontend Page

`site/index.html`:

<<< ../../../../example/chat-web/web/site/index.html

`site/app.js`:

<<< ../../../../example/chat-web/web/site/app.js

`site/style.css`:

<<< ../../../../example/chat-web/web/site/style.css

`app.js` connects to the backend using the address in the page's **Server address** input. There is no hardcoded default port: on first open the input is empty (or prefilled from `?server=...` or the last successfully used address), and an address is required before login. Type `192.168.1.20:9000` or `http://192.168.1.20:9000`, or add `?server=192.168.1.20:9000` to the page URL to prefill it; a successful login remembers the address. The login button first calls `POST /api/login` and `POST /api/join` on that address, then replaces `http` with `ws` or `https` with `wss` to create a `WebSocket` and sends each input message to the backend; incoming broadcasts are inserted into the message list with `textContent`, so chat content is never executed as HTML.

## Run the Web App

Open two terminals and start both subprojects directly from `example/chat-web` (this requires a globally installed `fgo`):

```bash
# Terminal 1: backend
cd example/chat-web
fgo run ./backend -- 9000 secret

# Terminal 2: web server
cd example/chat-web
fgo run ./web -- 8080
```

`fgo run ./backend` and `fgo run ./web` recognize the target directories as standalone projects, use each directory's `go.mod` and `fgo.json`, and run the program with that project directory as its working directory; this lets the web server find `site/` directly. If you do not have a global `fgo`, you can still enter `backend/` and `web/` separately and run `go tool fgo run . -- ...`.

Open `http://localhost:8080/` in a browser and fill in:

- Server address: `127.0.0.1:9000` or `http://127.0.0.1:9000` (required; if the backend runs on another machine, use `http://<backend-IP>:9000` or `<backend-IP>:9000`)
- Invite code: `secret`
- Name: `alice`
- Room: `lobby`

Click `Login and Join`. Open another browser tab or window and join the same room with a different name, for example `bob`. Type a message on either side, and both sides see `[name] message`; Chinese, Japanese, and other UTF-8 text appears unchanged.

You can also test the REST API directly with `curl`:

```bash
curl -X POST http://localhost:9000/api/login \
  -H 'Content-Type: application/json' \
  -d '{"invite":"secret","name":"alice"}'
```

A wrong invite code returns `401` and `{"error":"invalid invite code"}`.

## Security and Limitations

- This is a plain HTTP/WebSocket teaching project for a local network, with no TLS; do not expose the ports directly to the public internet.
- Invite-code authentication and in-memory tokens are for demonstration only: there are no password hashes, expiry, refresh, or revocation.
- The WebSocket implementation supports only unfragmented text frames up to 2048 bytes; use a mature WebSocket library in production.
- Chat history is not persisted; restarting the backend clears sessions and rooms.
- The backend allows cross-origin requests from any origin (`Access-Control-Allow-Origin: *`), which is suitable only for local or trusted LAN use.

At this point the project forms a complete web application: the browser page is hosted by an FGO web server, the REST API handles simple authentication and room joining, and WebSocket handles real-time chat, with all server-side logic written in pure FGO projects.
