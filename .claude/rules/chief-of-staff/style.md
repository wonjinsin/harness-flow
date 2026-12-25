---
paths:
  - "skills/chief-of-staff/process/**/*.go"
  - "skills/chief-of-staff/process/.golangci.yml"
---

# Names, types and lint

## Names

- A name says what the thing is for the user: `Ledger`, `Seat`, `Launch`. No `Manager`, `Helper`,
  `Util`, `Process` or `Handle`.
- Constructors are `New<Type>`. Accessors have no `Get`. Booleans read as a question: `IsOurs`,
  `TakesSeat`, `isRecent`.
- Inputs that change something are `<Verb>Command` and the variable is `cmd`. Dependencies keep
  their role as their name: `terminal`, `sessionRepository`.
- Initialisms keep one case: `paneID`, `PullURL`.
- "Pane", "session", "seat", "stage", "phase", "state", "need" and "told" each mean one thing.
  Look at their declarations before using one for something else.

## Types

- `Session` and `Pull` are held by pointer. A collection of a struct type is a named slice of
  pointers: `Sessions`, `Panes`, `Rows`. Small values stay values: `Choice`, `Slot`, `Seat`.
- A phase, kind or direction is a named string type with its constants beside it.
- An empty result is an empty list and no error. A lookup that may miss says what nil means.
- A constructor and the methods of a type follow it directly, before the next type.

## Layout and lint

- golangci-lint **v2.15.0** in `bin/`, which git ignores, with `.golangci.yml` as it is: errcheck,
  govet, ineffassign, staticcheck, unused, revive (four arguments at most, names), lll (120).
- To install it, take the archive of that release for this machine from its GitHub releases, check
  it against the published checksums and put the binary into `bin/`. No `latest`, no script piped
  into a shell, no tool entry in `go.mod`.
- gofmt through golangci-lint; no gofumpt. One blank line between functions.
- Never add `//nolint` or an exclusion. Change the code, or stop and ask.

## Comments

English, and only what the code cannot say: why an order matters, what a limit protects, what nil
means. The comment of a package says what it is for in one line.
