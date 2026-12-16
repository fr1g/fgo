# Chapter 6: Connecting to HTTP

The previous four chapters all prepared configuration and prompts. This chapter begins listening on a port and hands requests from the browser to the static file service. We are still in **pure** mode, so we first have to deal with a tooling issue: FGO knows that the `net/http` package is called `HTTP`, but it does not know which FGO names its members should use.

## Why a Project Mapping Table Is Needed

In **pure** mode, standard library members have only two kinds of names available: those that already follow the formal naming rules and are written into the built-in table, or those explicitly named by the project's own `itsmygo` mapping table. The built-in table for `net/http` has only a package-name rule and no member rules. So if you write `HTTP.ListenAndServe` directly, **pure** mode tells you that this member has no FGO name.

This is not a reason to switch back to `wild`. FGO provides a project-level mapping table: place a rule file under the project's `.fgo/itsmygo/` according to the import path, telling the tool "which FGO name this original Go name uses in this project". This chapter uses only three members, so we write only three rules. The names on the right are the FGO formal names chosen for the project, and the tutorial's code uses them throughout.

## Step 1: Create the HTTP Mapping Table

Create `.fgo/itsmygo/net/http.itsmygo` at the project root with the following contents:

<<< @/en/guide/tutorial/snippets/06-http.itsmygo

On each line, the left side is the Go name and the right side is the FGO name:

1. `ListenAndServe` maps to `Listen`. This function starts listening on an address and hands received requests to the handler that follows; it blocks until an error occurs and then returns. The right side is not `Serve` because `net/http` itself already has a member called `Serve`, and two members in the same package cannot share the same FGO name.
2. `FileServer` maps to `ServeFiles`. It creates a handler from a directory, mapping request paths to files under that directory.
3. `Dir` maps to `Directory`. It is the directory path type; the code uses `HTTP.Directory(config.Directory)` to convert the string configuration into a directory value and then passes it to `ServeFiles`.

These right-hand names take effect only in this project and must stay consistent in `main.fgo`. For the rule file format and how rules are merged, see [itsmygo Mapping Table Spec](/en/spec/itsmygo).

## Step 2: Prepare a Minimal Page

Create `web/index.html` at the project root:

<<< @/en/guide/tutorial/snippets/06-index.html

This file is not transpiled by FGO; the browser displays whatever it receives. The filename must be `index.html` because when the directory itself is accessed, the static file service looks for this default index page.

## Step 3: Start the Service in main.fgo

The complete contents are:

<<< @/en/guide/tutorial/snippets/06-main.fgo

Compared with the previous chapter, the import list has one more item, `HTTP`. Import items are separated by commas; a trailing comma after the last item is optional. The new addition in `main` is this call inside `if ready`:

```fgo
catch HTTP.Listen(config.Address, HTTP.ServeFiles(HTTP.Directory(config.Directory))) as serveError {
    Format.PrintLine("Server stopped: ", serveError)
}
```

Read from the inside out:

1. `HTTP.Directory(config.Directory)` turns `"web"` from the configuration into a directory value recognized by the file service.
2. `HTTP.ServeFiles(...)` creates a handler from this directory: a request for `/app.js` looks for `app.js` in the directory, and a request for `/` looks for `index.html`.
3. `HTTP.Listen(config.Address, ...)` listens on `localhost:8080` and hands each request to the handler. It returns an error value.
4. `catch` catches the error if the call fails. Because this waits for the function to return an error, it is an "expression form" `catch`: when the call succeeds, the program stops at this step waiting for requests; only if startup fails or listening is interrupted does it enter the braces to print the prompt, after which `main` ends.

There is no separate branch outside `if ready` because when the condition is not met there is no need to start the service; after printing Chapter 5's prompt, the program ends naturally.

## Run and Visit

Run this in the project root:

```bash
fgo run .
```

The program prints:

```text
Serving directory web: http://localhost:8080/
```

The terminal does not return to the prompt because the server is waiting for requests. Open `http://localhost:8080/` in a browser; you should see the title `Hello, FGO!` and the explanatory text on the page. You can also open another terminal to request the page and confirm a nonexistent address:

```bash
curl -i http://localhost:8080/
curl -i http://localhost:8080/missing
```

The first response is `200 OK` with the HTML shown earlier; the second is `404 Not Found`. A 404 is the static file service's normal answer to "this file does not exist", not an FGO program crash.

Return to the terminal and press `Ctrl+C` to stop the server. Pressing `Ctrl+C` ends the process directly, so the print in `catch` does not run.

## Two Failure Cases

### The Port Is Already in Use

Leave the first server running, open another terminal, and run the same `fgo run .` in the project root. The second process completes the build and startup prompt but fails when listening on the port, then prints:

```text
Server stopped:  ... address already in use
```

The ellipsis represents the specific error text provided by the system, and the wording may differ across systems. What matters is that the error is caught by `catch` and the program exits normally instead of leaving an unhandled crash in the terminal. The first server keeps working on the occupied port.

### The Directory Is Not Set

Temporarily change `Directory` in `defaultSiteConfig` to an empty string and run; Chapter 5's check makes `ready` equal to `false`. The program only prints `Site directory is not set; the server will not start` and exits without entering `HTTP.Listen`. Remember to change it back to `"web"` after testing.

## Two Runtime Details

1. **`web` is resolved relative to the program's working directory.** The tutorial consistently starts in the project root with `fgo run .`, so `web` means `web` under the project root. If you later run the built executable from another directory, adjust `SiteConfig.Directory` accordingly or switch the working directory to the right place.
2. **Changes to server code do not take effect automatically.** The current tool does not watch files for changes. After modifying a `.fgo` file or the mapping table, press `Ctrl+C` first and then run `fgo run .` again. Changes to page files only under the `web` directory do not require a restart, as the next chapter shows.

## Checkpoint

1. The mapping table is located at `.fgo/itsmygo/net/http.itsmygo`, and the source uses `HTTP.Listen`, `HTTP.ServeFiles`, and `HTTP.Directory` from it.
2. The page is accessible at `http://localhost:8080/`, and 404 and port-in-use behavior match the description above.
3. The whole process does not switch back to `wild` and does not mix raw Go code into `.fgo` files.

The server can now send the page, but the page is still a single standalone HTML file. In the next chapter, we style the page with the Tailwind CSS Play CDN and add a browser script to see how they work together.

[Previous: Check Before Starting](/en/guide/tutorial/05-check-config) · [Next: Styling and Interactivity for the Page](/en/guide/tutorial/07-web-page)
