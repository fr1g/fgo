# Chapter 5: Check Before Starting

The previous chapter put the address and directory into `SiteConfig`. If the directory field is an empty string, handing it to the static file service means not saying where files should be read from. This chapter first has the program check whether the configuration is usable and writes the result into the prompt text; when the next chapter actually starts the server, the same check decides whether to begin listening.

## Goals for This Chapter

Add two functions: `canServe` answers "can this configuration start", and `startupMessage` generates a prompt based on the answer. The program still only prints text and does not open a port. Under normal conditions it outputs:

```text
Serving directory web: http://localhost:8080/
```

## Change main.fgo to the Following

<<< @/en/guide/tutorial/snippets/05-main.fgo

The two new functions each do one thing:

1. `canServe` takes the configuration and returns a `bool` indicating whether it can start. `if config.Directory == ""` checks whether the directory is an empty string; if so it takes the `if` branch, otherwise the `else` branch. Both branches only assign to the named return value `ready`, and the final bare `return` returns it.
2. `startupMessage` takes one additional parameter, `ready`. It concatenates two different prompts in the branches: when it can start it gives the directory and access address, and when it cannot it states clearly that the service will not start. This way the caller only prints the returned `message` and does not need to repeat two sets of prompts.

`main` changes in only two steps: first call `canServe(config)` to get `ready`, then pass `config` and `ready` together to `startupMessage`. `Address` and `Directory`, which are not used by these two functions, still come from the same configuration value; no global variables are needed.

## Run and Check the Normal Branch

```bash
fgo run .
```

It outputs:

```text
Serving directory web: http://localhost:8080/
```

## Walk Through the Empty Directory Branch

Open `main.fgo` and temporarily change `Directory: "web"` in `defaultSiteConfig` to `Directory: ""`; save it and run again:

```text
Site directory is not set; the server will not start
```

This shows the check is really working. After testing, change `Directory` back to `"web"` and run once more to confirm the original output returns. In the next chapter, the server's start condition will be handed to `canServe`; with an empty directory the program just prints the prompt and exits.

## Checkpoint

1. `canServe` returns `true` only when the directory is not an empty string.
2. The prompt text is generated uniformly by `startupMessage`; `main` does not assemble the two branches' text itself.
3. The program still does not access the network and does not require the `web` directory to exist yet.

The configuration check is in place. The next chapter creates the `web` directory, gives `net/http` FGO names, and actually turns the program into a static file server.

[Previous: Describing Site Configuration](/en/guide/tutorial/04-site-config) · [Next: Connecting to HTTP](/en/guide/tutorial/06-http-server)
