# Practice: Build Your First Site in **pure** Mode

This tutorial series builds a single project. We start by printing a line of greeting, add a little to the previous chapter's code in each chapter, and finish with a static file server that serves HTML and JavaScript and styles them with the Tailwind Play CDN. You will write a `web` directory by hand, open it in a browser, and learn which files run on the server and which run in the browser.

## Before You Start

You will need:

1. Go 1.24 or later.
2. The `fgo` command installed as described in [Getting Started](/en/guide/getting-started).
3. A modern browser.

Run all commands in this tutorial from the project root. Every listing gives the complete final file and marks what changed from the previous chapter, so you do not need to assemble fragments yourself. If you get stuck at some step, compare with the chapter's file listing first and make sure no lines from the previous version that are no longer needed remain.

## Why the Whole Tutorial Uses **pure** Mode

The project uses `pure` mode. It rejects native Go imports, the `func` keyword, and package and member names that have no official FGO name, so the code must be written in FGO style from start to finish.

We do not choose `wild` here because the tutorial wants to make clear which names are official FGO names. We also do not choose `learner` because the focus of the series is not a step-by-step comparison with Go, but writing an FGO project independently first. To learn how `learner` warnings map to Go code, see [User Modes](/en/spec/index) and [Differences from Go](/en/guide/differences).

There is one rule in **pure** mode you need to know in advance: standard library packages are wrapped and exported only for the members explicitly named in their mapping table. In FGO's built-in table, `net/http` has only the package name `HTTP`, and no members such as `ListenAndServe` or `FileServer`. Therefore Chapter 6 adds a small mapping table to the project that gives FGO names to the three members used in the tutorial. This is still **pure** mode: we do not fall back to `wild` and do not mix Go into the source.

## Route

| Chapter | After this chapter you can | What the program looks like |
|---|---|---|
| [Chapter 1: Your First Program](/en/guide/tutorial/01-hello-world) | Create a project, switch to **pure** mode, and run an FGO program | Print a line of greeting |
| [Chapter 2: Reading Standard Input](/en/guide/tutorial/02-standard-input) | Read a line of text with FGO's input helper and handle read failures | Ask for a name, then print a greeting |
| [Chapter 3: Giving the Greeting to a Function](/en/guide/tutorial/03-functions) | Define functions with parameters and return values | Turn a name into a greeting with a function |
| [Chapter 4: Describing Site Configuration](/en/guide/tutorial/04-site-config) | Store the address and directory in a struct | Print the site configuration |
| [Chapter 5: Check Before Starting](/en/guide/tutorial/05-check-config) | Use conditional branches to decide whether the program can continue | Check whether the directory is set |
| [Chapter 6: Connecting to HTTP](/en/guide/tutorial/06-http-server) | Start a static file server with a project mapping table | A browser can open the page |
| [Chapter 7: Styling and Interactivity for the Page](/en/guide/tutorial/07-web-page) | Style with the Tailwind Play CDN and bind clicks with JavaScript | A styled page whose button responds to clicks |
| [Chapter 8: Finalizing the Program](/en/guide/tutorial/08-final-server) | Organize startup information with slices and loops | A complete site server |

## Conventions

- The project directory is called `fgo-site`, and the site directory is called `web`.
- The server listens on `localhost:8080`.
- Run the program with `fgo run .`; once the server starts, open `http://localhost:8080/` in a browser.
- The server occupies the current terminal while it runs. Press `Ctrl+C` to stop it; after changing a `.fgo` file, stop it and run it again.
- Output in the tutorial shows only what the program itself prints. On the first build, `fgo` also reports how many files it generated in the terminal; that is build information, not program output.
- The companion project in the repository is at `example/doc-startup/`, with one independent directory per chapter. We recommend writing the code yourself first and comparing with the repository example when stuck.
- Starting with Chapter 2, complete rewritten files mark changes from the previous chapter in color: green for added lines and red for deleted old content. Red lines only explain what changed; the copy button skips them automatically, so copying gives you the new file for that chapter.

Now start with [Chapter 1](/en/guide/tutorial/01-hello-world).
