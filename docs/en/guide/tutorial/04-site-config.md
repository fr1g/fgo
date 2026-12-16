# Chapter 4: Describing Site Configuration

The previous two chapters had the program read a name and generate a greeting. From here on, the program turns to preparing a site server and no longer asks for a name; the greeting gives way to the startup prompt that comes later. Starting a server requires knowing the listen address and the site directory. Hardcoding these two values in functions would mean repeating them everywhere when checking configuration, printing prompts, and starting the service later.

## Goals for This Chapter

Define a struct `SiteConfig` that keeps the address and directory together, and create a default configuration with a function. The program now prints the configuration:

```text
Site address: localhost:8080
Site directory: web
```

## Change main.fgo to the Following

<<< @/en/guide/tutorial/snippets/04-main.fgo

This adds a type and a constructor:

1. `type SiteConfig struct { ... }` defines a named struct. `Address` and `Directory` are two fields, both of type `string`. The field name comes before the type, separated by a colon.
2. `defaultSiteConfig` returns a `SiteConfig`. Its body creates a value with `SiteConfig{ Address: ..., Directory: ... }`; both fields are named, so their order does not affect the result.
3. The value of the field `Address` is `"localhost:8080"`, the host name and port; `Directory` is `"web"`, the `web` directory under the project root. The directory will not actually be created until Chapter 6; for now it is only configuration.
4. After `main` gets the configuration, it reads the fields with `config.Address` and `config.Directory`, concatenates them into the prompt text, and prints it.

This deliberately uses only `let` and `+` for concatenation. Each line does one thing, making it easier to locate later when changing the prompt text.

## Run and Check

```bash
fgo run .
```

The program outputs:

```text
Site address: localhost:8080
Site directory: web
```

If there is an extra space in the output, check whether you split the text after the colon into multiple arguments of `Format.PrintLine`; `PrintLine` inserts a space between arguments. This chapter first concatenates "label and value" into one string before passing it in.

## Checkpoint

1. Changing the address or directory only requires changing one place in `defaultSiteConfig`.
2. `main` does not need to know the concrete default values; it only reads the returned `config`.
3. The program does not open a network port yet; it just prints the configuration.

The configuration can be written out, and it can also be written incorrectly. In the next chapter, before starting anything, we first check whether the directory is set.

[Previous: Giving the Greeting to a Function](/en/guide/tutorial/03-functions) · [Next: Check Before Starting](/en/guide/tutorial/05-check-config)
