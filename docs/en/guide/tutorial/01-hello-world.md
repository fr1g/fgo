# Chapter 1: Your First Program: Hello World

The guide's conventions say that this project will eventually start a static file server. Before worrying about addresses and files, let's confirm that the toolchain, project structure, and way of running things all work.

## Goals for This Chapter

Create a **pure** mode project called `fgo-site`, understand the smallest FGO program, and see it print:

```text
Hello, FGO!
```

## Create the Project

Run this in the directory where you want to put the project:

```bash
fgo init fgo-site
cd fgo-site
```

`fgo init` generates `main.fgo`, `go.mod`, `fgo.json`, and `.gitignore`. `fgo.json` contains the mode, interface language, and default tasks; without global `~/.fgo/fgo.json` defaults, the mode is `"wild"` and the interface language is `"chs"` (`fgo init` reads the global defaults). `.gitignore` ignores generated content such as `.fgo/*`, but keeps the `.fgo/itsmygo/` you create later. Open `fgo.json` and change `mode` to `"pure"` while keeping `userLanguage` and `scripts`:

```json
{
  "mode": "pure",
  "userLanguage": "chs",
  "scripts": {
    "dev": ["run", "."],
    "build": ["build", "-o", "./app", "."],
    "test": ["test", "./..."]
  }
}
```

The mode is read every time the project runs. If you later write something **pure** mode does not accept, `fgo` points out the file and position during translation instead of building first and letting you guess what went wrong.

## Write the Complete main.fgo

Confirm that `main.fgo` contains the following; if it matches the generated content, you do not need to change it again:

<<< ../../../../example/doc-startup/01-hello-world/main.fgo

Read through it from top to bottom:

1. `package main` means this is an executable program, not something for other packages to import.
2. `import { Format }` is FGO's official import syntax. `Format` is the FGO package name for `fmt` in this project's standard library mapping table. **pure** mode does not accept native Go imports such as `import "fmt"`.
3. `function main()` is the program entry point. **pure** mode requires the full `function` keyword and does not allow the `func` abbreviation.
4. `let message = "Hello, FGO!"` declares a variable whose type is inferred from the string on the right. Here `let` is FGO syntax.
5. `Format.PrintLine(message)` prints the variable's contents to the terminal and adds a newline. It does the job of `fmt.Println` in Go, but the source uses only FGO package and member names.

FGO does not require semicolons at the end of lines. Use four spaces for indentation consistently, and keep that format in the later chapters.

## Run

Run this in the project root:

```bash
fgo run .
```

The first run shows build information, followed by the program output:

```text
Hello, FGO!
```

This program exits as soon as it finishes printing, so the command returns to the prompt. The later chapters that start a server wait for requests forever, and only then will you need to press `Ctrl+C` to stop them.

Building generates a `.gengo` directory in the project; it is an intermediate artifact that `fgo` uses to call the Go toolchain. Do not edit the files inside it by hand or commit it to version control; `fgo init` already added it to `.gitignore`. Generated files under `.fgo` such as `.fgo/docs/` are ignored by default too, but `.fgo/itsmygo/` is kept; the root `fgo.json` is not affected. You only edit `.fgo` source files, then run the command again.

## Checkpoint

Your project should now be able to do these three things:

1. The mode in `fgo.json` is `pure`.
2. `fgo run .` reports no mode errors or transpilation errors.
3. The last line in the terminal is `Hello, FGO!`.

The greeting is just one fixed line of text. In the next chapter, the program first asks for your name and then puts it into the greeting.

[Next: Reading a Name from Standard Input](/en/guide/tutorial/02-standard-input)
