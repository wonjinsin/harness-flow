---
paths:
  - "skills/chief-of-staff/process/**"
---

# cos: architecture

`skills/chief-of-staff/process` is `cos`, a Go command line program. It opens Claude sessions in
herdr panes, remembers them, and asks GitHub about their pull requests. These rules sit beneath
`AGENTS.md` and load when a file of `process/` is read or edited. They were set up from the
`setup` skill; paths below are relative to `process/`.

## Path map

| Responsibility | Path | Owner |
|---|---|---|
| Object graph, signals, exit code | `cmd/cos/main.go` | `run` |
| Environment and places | `internal/config/config.go` | `config.Load` |
| Words typed, lines and JSON printed | `internal/adapter/in/cli/` | `CLI` |
| What callers can ask | `internal/core/port/in/`, `command/` in it | `SessionUseCase`, `*Command` |
| Order of steps | `internal/core/service/session_*.go` | `SessionService` |
| Every judgment | `internal/core/domain/` | `Ledger`, `Session`, `Pull`, `Screen` |
| What cos needs from outside | `internal/core/port/out/` | one interface per outside system |
| The ledger, its lock | `internal/adapter/out/persistence/jsonfile/` | `SessionRepository` |
| Panes and Claude in them | `internal/adapter/out/terminal/herdr/` | `Terminal` |
| Repositories and worktrees | `internal/adapter/out/checkout/git/` | `Checkouts` |
| Pull requests | `internal/adapter/out/pulls/github/` | `PullProvider` |
| The start of the main Claude | `internal/adapter/out/console/claude/` | `Console` |
| What sessions are told | `internal/adapter/out/rules/textfile/text/*.md` | `RuleProvider` |
| What the main session is told | `internal/adapter/out/console/claude/text/main.md` | |
| Mechanics without policy | `internal/pkg/*/`: one small package for each | |
| The built program end to end | `test/integration/` | |

## What to read

| Task | Files |
|---|---|
| Any change | this file, [dependencies.md](dependencies.md), [domain.md](domain.md) |
| A new or changed command | [cli.md](cli.md), [ports-and-service.md](ports-and-service.md) |
| Another program, a file, the ledger | [outside.md](outside.md), [errors.md](errors.md) |
| Tests, names, lint | [testing.md](testing.md), [style.md](style.md) |
| Building it for use, trying the mod | [install.md](install.md) |

## Where cos departs from the setup profile

- **Exit codes, not HTTP.** The inbound transport is the command line: [cli.md](cli.md).
- **One aggregate, one lock.** Every session is in one `domain.Ledger`, changed through
  `SessionRepository.Update`. That call is the transaction; there is no `Transactor`.
- **Errors carry a code and a line for the user, no kind and no stack.** Every failure ends in the
  same exit code and nothing is logged: [errors.md](errors.md).
- **`adapter/out/persistence/jsonfile` is one package.** It has no `db/`, `dao/`, `provider/` or
  `repository/` folders: one file format, two owner files and one mapper.
- **Rules are text files, embedded.** They are prompts, so they are Markdown and not Go strings.
- **Standard library only.** A new module in `go.mod` needs the user's word.

## Dispositions

- Adopted: source tree, dependencies, responsibilities, domain, ports, service, errors, testing,
  naming and signatures, types, lint and format, behavior ownership.
- Not applicable, as nothing here serves requests or uses a database: HTTP contract, DTO, handler
  and middleware, Chi, persistence and SQL, transactions, Ent, PostgreSQL. Revisit when `cos`
  gains a server or a database.
- Not applicable: logging and Zerolog. A run answers on stdout and stderr and ends.
- Deferred: a CI job for `make check`. The repository has no workflow yet.

## Lines that no change may cross

- `cos` runs without asking the user. It never gets a command that pushes, opens, comments on,
  approves or merges a pull request.
- It touches only the panes, tabs and worktrees that it made, and never forces a removal. A session
  that the user added with `cos add` is told how to report, followed and gone to, never closed or
  opened again.
- What it cannot read is unknown, and unknown is never "no": [domain.md](domain.md).
