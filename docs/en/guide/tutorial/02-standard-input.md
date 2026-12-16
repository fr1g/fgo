# Chapter 2: Reading a Name from Standard Input

The previous chapter's greeting was hardcoded. To make the program first ask "who are you" and then put the name into the greeting, it needs to read a line of text from standard input. FGO provides a built-in helper `Format.ReadLine`, similar to JavaScript's `prompt()`, so you do not have to set up a reader and buffer yourself.

## Goals for This Chapter

At runtime, first show a prompt, read the line containing your name, and then print a greeting that includes the name. After running `fgo run .` in a terminal, a complete interaction looks like this, where `Ada` is what you type:

```text
Enter your name: Ada
Hello, Ada!
```

## Change main.fgo to the Following

<<< @/en/guide/tutorial/snippets/02-main.fgo

Green lines are new in this chapter, and red lines are deleted from the previous chapter. Red lines only help you see the changes and are not part of the new file; the copy button in the top-right corner of the code block skips them.

The key code is these three statements:

```fgo
let name = Format.ReadLine("Enter your name: ")
catch name as inputError {
    Format.PrintLine("Failed to read input: ", inputError)
    return
}
```

1. `Format.ReadLine` is the input helper provided by FGO, not a member of `fmt`. You can pass a prompt string or omit it. When passed, it first writes the prompt to standard output without a newline, so you can continue typing the name on the same line.
2. Each call reads one line, removes the trailing newline, and returns the string in `name`. This is also why you do not need to handle carriage returns or newlines when concatenating later.
3. Reading can fail, for example when input ends before anything has been read. Therefore it returns two results: the text and the error. `let name = ...` first receives the text, and the immediately following `catch name as inputError` checks the error from the same read. It enters the braces only on error, where the error value is called `inputError`.
4. On error, the program prints the reason and then executes `return` to end `main`, without printing the greeting. The `catch` error variable is valid only inside the braces and is unavailable outside the block.

In the successful branch, `name` is an ordinary string. `Format.PrintLine("Hello, " + name + "!")` concatenates the fixed prefix, the name, and the exclamation mark and prints them.

## Run and Check

Run this in the project root:

```bash
fgo run .
```

When you see the prompt, type a name and press Enter:

```text
Enter your name: Ada
Hello, Ada!
```

Try again and submit an empty line by pressing Enter directly. Reading itself succeeds, and `name` is an empty string, so it prints `Hello, !`. This chapter does not validate whether the name is empty; reading an empty line and a read failure are two different things.

You can also test a read failure: after the prompt appears, press `Ctrl+D` in a macOS or Linux terminal, or `Ctrl+Z` then Enter in a Windows terminal, to end standard input. The program prints a read error and exits, for example:

```text
Enter your name: Failed to read input:  EOF
```

Here `EOF` means input has ended; the exact wording is provided by the system. The program does not treat this case as a normal name.

## Checkpoint

1. The prompt has no newline, so the name can be typed directly after it.
2. On normal input, it prints a greeting with the name instead of a fixed name.
3. When input ends, it first prints the reason for the error and does not print `Hello, ...` again.
4. All reads go through `Format.ReadLine`; no native imports or self-created readers are introduced.

## What Go Would Normally Do (Optional)

`Format.ReadLine` is a helper FGO provides for conveniently reading one line. If you plan to migrate fully to Go later, you will find that the more common approach with the Go standard library is to prepare a variable and then let `fmt.Scan` write what it reads into that variable. Below is a complete Go program that is not part of the `fgo-site` project and can be saved separately as `main.go`:

<<< @/en/guide/tutorial/snippets/02-scan-go-main.go

Run `go run main.go` in the directory where you saved it, type `Ada`, and you get:

```text
Read 1 item(s): Ada
```

This Go code does four things in order:

1. `var name string` prepares a string variable. Before anything has been read, its value is the empty string `""`.
2. `fmt.Scan(&name)` reads standard input and writes the result into `name`. Here `&name` takes the memory address of `name`, not the text content of the name.
3. `Scan` returns two values: the number `n` of items read and assigned successfully, and a possible error `err`. When one name is read successfully, `n` is 1.
4. `if err != nil` handles read failures, and after `return` it does not continue to print. On success, it prints the result with `fmt.Println`.

Why pass an address to `Scan`? When calling a function, ordinary arguments are passed by value. If you passed only the current contents of `name`, `Scan` would receive a copy, and modifying it would not affect the outer `name`. Passing an address is like telling `Scan`: "Write the result to where that variable lives." Therefore you must first have `var name string` and then pass the address of that existing variable so `Scan` can assign the new value back to it.

`Scan` and `ReadLine` from the previous section also differ in one more way: `Scan` reads one item separated by whitespace, treating spaces, tabs, and newlines as separators. When you enter `Ada Lovelace`, it writes only `Ada` into `name`, leaving the rest in the input. `ReadLine` keeps reading to the end of the line and returns the whole line as one string.

### `out` in FGO Replaces `&name`

Go requires you to write `&name` explicitly on every call. FGO folds this address-taking action into the parameter position, written as `out name`:

```fgo
var name: string
let count = Format.Scan(out name)
catch count as scanErr {
    Format.PrintLine("Failed to read input: ", scanErr)
    return
}
```

`out name` means "pass the address of this existing variable"; the function writes directly back to the original `name` through the address. It does not copy the contents of `name`, nor does it declare a new variable. Here `var name: string` and `let count = Format.Scan(out name)` correspond to Go's `var name string` and `fmt.Scan(&name)`; `count` receives the number of items read, and the immediately following `catch count as scanErr` catches the error from the same call, matching the `ReadLine` style from the previous section. After compilation, the argument is equivalent to `&name`. FGO's `out` can appear only in the argument position of a function call. For the detailed rules, see [Out Address Passing in Basic Syntax](/en/guide/syntax#out-address-passing).

The original name `Scan` is already a valid FGO formal name, and the built-in table explicitly registers it as an official name, so **pure** mode can use `Format.Scan` directly without creating a project mapping table for it. Change `main.fgo` to the extended version below and it will run. Green marks lines added relative to the main program, and red marks deleted lines; the copy button skips red lines:

<<< @/en/guide/tutorial/snippets/02-scan-main.fgo

As with the Go program in the previous section, enter `Ada` and run `fgo run .`, and it prints:

```text
Read 1 item(s): Ada
```

This code still runs in **pure** mode and does not use native imports. It lays out the process of "prepare a variable first, then pass its address to Scan" directly, while `ReadLine` bundles the prompt, read, and error into one helper. This extension is optional: just restore the main version of `main.fgo` before continuing to the next chapter; the later configuration and server chapters do not depend on this branch.

Now `main` is responsible for reading the name, generating the greeting, and printing all at once. In the next chapter, we split "generating the greeting" into a separate function so that `main` only gets the name and prints the result.
