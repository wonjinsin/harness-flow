---
paths:
  - "skills/chief-of-staff/process/internal/adapter/out/**/*.go"
  - "skills/chief-of-staff/process/internal/pkg/**/*.go"
---

# Files and other programs

## Programs

Every call goes through `internal/pkg/program`: a list of arguments, a limit, never a shell. Two
adapters need more than that: `console/claude` has to hold the terminal itself, and
`terminal/herdr/socket.go` asks over the socket for what the herdr program cannot do.

```go
call := program.Call{Args: []string{"herdr", "pane", "close", paneID}, Limit: limit}
ended, err := program.Run(ctx, call)
```

- `err` means that the program did not run to its end. A failed run is `ended.ExitCode`; `Output`
  turns it into an error for callers that need the output or nothing.
- Limits: herdr and local git 5 s, GitHub 20 s, git over the network 60 s, a new worktree 110 s,
  the start of Claude 60 s.
- A program over its limit, or whose `cos` was interrupted, gets SIGTERM first and is killed a
  second later: git removes a half made worktree itself when it may end that way.
- Undoing a step runs with `context.WithoutCancel(ctx)`, or an interrupted `cos` could not undo it.
- When an exit code is an answer (`git show-ref`), read `ExitCode` and return a bool.
- A value goes in as its own argument, or as a variable of a GraphQL query, never into the text.
- `Terminal.Screen` is one call, `herdr api snapshot`: the board asks every five seconds. Do not
  add a second call to it.
- herdr types the options of `agent start` into a shell. Long texts go in as the path of a file.

## Mapping

- `answer.go` of an adapter has the JSON shapes of that program, private to the package, with a
  mapper to domain. Read only the fields that are used.
- An answer that cannot be read is a failure. It never becomes an empty list.
- Tell failures apart by code (`agent_pane_busy`), never by their text.

## Worktrees

- A worktree is ours when `made-by-cos` is in the folder that git keeps about it (`IsOurs`). The
  path and the branch prove nothing: someone can make another one in the same place.
- Whether a failed `git worktree add` left something of ours is not in its exit code. Make one only
  under the lock on the repository folder, and only where nothing is.

## The ledger file

`jsonfile` keeps `~/.local/state/cos/ledger.json`.

- One process changes it at a time, under `flock` on `ledger.json.lock`. Reading takes no lock,
  since the file is replaced as a whole (`wholefile.Replace`).
- It is written only when its text changed: the board looks every five seconds.
- A file that is not valid JSON is reported and left alone. Never start over by yourself.
- `entry.go` and `pull.go` are the only places that know the field names. A new field is optional
  when read, and its zero value means what sessions from before had.
- No tokens and no text written by other people go into it.
