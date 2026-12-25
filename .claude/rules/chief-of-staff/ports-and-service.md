---
paths:
  - "skills/chief-of-staff/process/internal/core/port/**/*.go"
  - "skills/chief-of-staff/process/internal/core/service/**/*.go"
---

# Ports and service

## Ports

- `port/in/session.go` has `SessionUseCase`, one method per command. A change takes a `*Command`
  from `port/in/command`; a question takes plain values.
- `port/out` has one interface per outside system, named for its role: `Terminal`, `Checkouts`,
  `PullProvider`, `RuleProvider`, `Console`. The ledger is split: `SessionProvider` reads and
  `SessionRepository` changes.
- Ports speak domain and standard library types. No JSON tags, no names of herdr or GitHub fields.
- `ctx` comes first. Count it and every other name: four may stay, five need a named input. Lint
  does not look at interfaces, so count there yourself.
- A command stops at the service. Outbound ports take domain values, as `Start(ctx, launch)`.

## Service

`SessionService` puts steps in order and holds no rule: load, ask domain, call out, store. The
files are named for what they do: `session_open.go`, `session_check.go`, `session_close.go`.

```go
session, resumed, err := s.place(ctx, o.caller, o.choose) // one lock: choose, make a pane, remember
if err != nil {
	return err
}
opened(session.PaneID, resumed)
if resumed != "" {
	err = s.resume(ctx, session, o.choice)
} else if err = s.start(ctx, session, o.choice); err != nil {
	err = s.takeBack(ctx, session, err)
}
```

- Every command that opens a session goes through `open`: `ask`, `work` and `review` differ only in
  the `opening` they pass.
- `current` reads the ledger and the terminal without the lock.

## The lock

`Update(ctx, change)` holds the ledger for the length of `change`.

- Inside: domain calls, and the `Terminal` when making a pane has to be one step with remembering
  it. Nothing else. git and GitHub can take a minute, and the board waits on this lock.
- Never call `Update` inside `Update`.
- Look first, change later: ask the outside world, then take the lock, then decide again on the
  ledger that `change` receives. It may have moved on since it was loaded.

## Order of effects

A run can die between any two steps. Order them so that what is left is known:

- Made: remember it at once. A pane is stored before the lock is let go.
- About to be removed: remember what is needed to bring it back, then remove it.
- Told: say it, then note that it was said. News may come twice and never not at all.
- Opened: tell the caller the pane before Claude starts in it. That can take a minute.
