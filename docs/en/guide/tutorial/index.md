# Practice: Build Your First Site and Chat Room in **pure** Mode

The tutorial contains two projects. Part 1 starts by printing a line of greeting, adds a little to the previous chapter's code in each chapter, and finishes with a static file server that serves HTML and JavaScript and styles them with the Tailwind Play CDN. You will write a `web` directory by hand, open it in a browser, and learn which files run on the server and which run in the browser.

Part 2 switches to a separate project, `fgo-chat`: starting with error handling, panic protection, class/type, async/dispatch/callback, and stream handling, it ends with a UTF-8-capable command-line chat room for a local network, then extends it into a browser chat room made of a backend and a web server. Part 2 also uses **pure** mode; the CLI project is at `example/chat-room/` and the web app is at `example/chat-web/`.

## Before You Start

You will need:

1. Go 1.24 or later.
2. The `fgo` command installed as described in [Getting Started](/en/guide/getting-started).
3. A modern browser (Part 2 only needs a terminal).

Run all commands in this tutorial from the project root. Every listing gives the complete final file and marks what changed from the previous chapter, so you do not need to assemble fragments yourself. If you get stuck at some step, compare with the chapter's file listing first and make sure no lines from the previous version that are no longer needed remain.

## Why the Whole Tutorial Uses **pure** Mode

The project uses `pure` mode. It rejects native Go imports, the `func` keyword, and package and member names that have no official FGO name, so the code must be written in FGO style from start to finish.

We do not choose `wild` here because the tutorial wants to make clear which names are official FGO names. We also do not choose `learner` because the focus of the series is not a step-by-step comparison with Go, but writing an FGO project independently first. To learn how `learner` warnings map to Go code, see [User Modes](/en/spec/index) and [Differences from Go](/en/guide/differences).

There is one rule in **pure** mode you need to know in advance: standard library packages are wrapped and exported only for the members explicitly named in their mapping table. In FGO's built-in table, `net/http` has only the package name `HTTP`, and no members such as `ListenAndServe` or `FileServer`. Therefore Chapter 6 adds a small mapping table to the project that gives FGO names to the three members used in the tutorial. This is still **pure** mode: we do not fall back to `wild` and do not mix Go into the source.

## Part 1: Static Site

| Chapter | After this chapter you can | What the program looks like |
|---|---|---|
| [Chapter 1: Your First Program](/en/guide/tutorial/01-hello-world) | Create a project, switch to **pure** mode, and run an FGO program | Print a line of greeting |
| [Chapter 2: Reading Standard Input](/en/guide/tutorial/02-standard-input) | Read a line of text with FGO's input helper and handle read failures | Ask for a name, then print a greeting |
| [Chapter 3: Giving the Greeting to a Function](/en/guide/tutorial/03-functions) | Define functions with parameters and return values | Turn a name into a greeting with a function |
| [Chapter 4: Describing Site Configuration](/en/guide/tutorial/04-site-config) | Store the address and directory in a struct | Print the site configuration |
| [Chapter 5: Check Before Starting](/en/guide/tutorial/05-check-config) | Use conditional branches to decide whether the program can continue | Check whether the directory is set |
| [Chapter 6: Connecting to HTTP](/en/guide/tutorial/06-http-server) | Start a static file server with a project mapping table | A browser can open the page |
| [Chapter 7: Styling and Interactivity for the Page](/en/guide/tutorial/07-web-page) | Style with the Tailwind Play CDN and bind clicks with JavaScript | A styled page whose button responds to clicks |
| [Chapter 8: Milestone: HTTP Server](/en/guide/tutorial/08-final-server) | Organize startup information with slices and loops | A complete site server |

## Part 2: Command-Line Chat Room

Part 2 moves from the CLI chat room at `example/chat-room/` to the web app at `example/chat-web/`: first a TCP server and client using invite codes, with multi-client broadcast and UTF-8 text; then Chapter 15 adds a REST API, WebSocket, and browser page.

The final chapter (Chapter 15) expands the CLI chat room from Chapter 14 into a real web application: a backend provides REST APIs for simple invite-code authentication and joining a room, and implements WebSocket text frames for real-time chat; a separate web server hosts the HTML, JavaScript, and CSS page. The browser logs in and joins a room through REST, then connects to the chat room over WebSocket, forming a complete web application made of a **backend, a web server, and a browser page**.

| Chapter | After this chapter you can | What the program does |
|---|---|---|
| [Chapter 9: Error Handling: Invite Code Validation](/en/guide/tutorial/09-errors) | Declare and handle errors with `returns` / `throws` / `catch` | Reject wrong invite codes |
| [Chapter 10: Panic Handling: predict and recover](/en/guide/tutorial/10-panic) | Protect each connection handler with `predict` | One bad connection does not crash the server |
| [Chapter 11: class and type: Connections, Clients, and Rooms](/en/guide/tutorial/11-class-type) | Model with interface, class, struct, and receiver methods | A room stores and broadcasts to clients |
| [Chapter 12: async, dispatch, and callback: Concurrency for Connections](/en/guide/tutorial/12-async) | Handle concurrent clients and background stream reading with goroutines | Multiple clients chat at once |
| [Chapter 13: Handling Streams: TCP, Line Protocol, and UTF-8](/en/guide/tutorial/13-streams) | Process network streams line by line and validate UTF-8 | Chinese and Japanese messages transfer correctly |
| [Chapter 14: Milestone: Network Chat Application](/en/guide/tutorial/14-chat-room) | Assemble and run the complete chat server and client | A working LAN CLI chat room |
| [Chapter 15: Web App: REST API, WebSocket, and Frontend](/en/guide/tutorial/15-web-chat) | Authenticate and join a room with REST, then connect HTML with WebSocket | A browser page + backend + web server |
| [Afterword: What Now?](/en/guide/tutorial/final) | Decide whether to stay with FGO, write in Wild mode, or move on to Go | A choice about what comes next |

### Final Deliverable

After completing Chapter 15 you will have a complete LAN web chat room:

- Open `http://localhost:8080/` in a browser, fill in the invite code, name, and room name, and log in and join through the REST API;
- The backend listens on port `9000` and provides `/api/login`, `/api/join`, and `/ws` for simple authentication, room management, and WebSocket broadcast;
- The page, JavaScript, and CSS are hosted by a separate web server; both the backend and the web server are pure FGO projects;
- Multiple browser tabs or other devices in the same room can send and receive UTF-8 messages in real time; duplicate names are rejected, and different rooms do not interfere;
- The final code is at `example/chat-web/`; the terminal chat room from Chapter 14 remains at `example/chat-room/`.

## Conventions

- In Part 1, the project directory is called `fgo-site`, and the site directory is called `web`; in Part 2, the project is `fgo-chat`.
- The Part 1 server listens on `localhost:8080`; the Part 2 chat server listens on TCP port 9000 by default in the examples.
- Run the Part 1 program with `fgo run .`; once the server starts, open `http://localhost:8080/` in a browser. Part 2 uses `go tool fgo run . -- serve ...` and `join ...`.
- The server occupies the current terminal while it runs. Press `Ctrl+C` to stop it; after changing a `.fgo` file, stop it and run it again.
- Output in the tutorial shows only what the program itself prints. On the first build, `fgo` also reports how many files it generated in the terminal; that is build information, not program output. See Chapter 14 for Part 2 source, protocol, and run instructions.
- The companion projects for Part 1 are at `example/doc-startup/`, with one independent directory per chapter; Part 2 uses the standalone project `example/chat-room/` and the final web app project `example/chat-web/`. We recommend writing the code yourself first and comparing with the repository example when stuck.
- Starting with Chapter 2, complete rewritten files mark changes from the previous chapter in color: green for added lines and red for deleted old content. Red lines only explain what changed; the copy button skips them automatically, so copying gives you the new file for that chapter.

Now start with [Chapter 1](/en/guide/tutorial/01-hello-world).
