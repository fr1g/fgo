---
layout: home

hero:
  name: FGO
  text: Formal/Go
  tagline: A more readable surface dialect for Go. Formal standard library names, source-to-source translation, zero third-party dependencies.
  actions:
    - theme: brand
      text: Start Reading
      link: /en/guide/introduction
    - theme: alt
      text: Differences from Go
      link: /en/guide/differences
    - theme: alt
      text: Quick Start
      link: /en/guide/getting-started

features:
  - title: Formal Names
    details: fmt becomes Format, strings becomes String, strconv becomes Text; standard library names are unified through the itsmygo mapping table.
  - title: Readable Declarations
    details: let, catch, returns/throws, suffix array/slice types, type-first/colon declarations, destructuring, and null.
  - title: Still Go
    details: It generates plain Go code, so you can keep using the Go toolchain, go.mod, tests, cgo, and existing .go files.
  - title: Installable
    details: Run it via go install or go tool with a tool directive inside your project, with no need to commit tool binaries to the repository.
  - title: AI Slop Warning
    details: "This project relies entirely on DeepSeek. It started when I was learning Go with Kimi and felt my eyes being burned by lye, so I decided to translate this layer. The creator is a devoted C-family user (though I have never used C/C++: C#, Java, JS/TS), which determined the direction of the dialect. If you think I am a C-family diehard like Belikov, all I can say is that you are right; I really am. If you simply look down on a dialect translation layer piled up purely from prompts, or are a Go supremacist who discriminates against C-family languages, then you should open your Grok, throw this project at it and spray your opinions, then listen to your faithful AI friend flatter you, and block this project while you are at it."
---
