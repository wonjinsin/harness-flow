---
paths:
  - "skills/chief-of-staff/process/**/*_test.go"
  - "skills/chief-of-staff/process/Makefile"
---

# Testing

| Command | What it runs |
|---|---|
| `make test` | domain, service and adapter tests with `-race`; no program besides `sh` and `git` |
| `make test-integration` | the built `cos` with stand-ins for herdr, gh and claude, and real git |
| `make check` | build, vet, lint and both |

## Rules

- A test never touches the real herdr, GitHub or `~/.local/state/cos`. The home folder, `PATH` and
  the repositories of a test are its own.
- One `TestXxx` per function, one `t.Run` per behavior. The name of a subtest is the behavior in
  one plain sentence: `a new session whose claude does not start leaves no pane`. The sentences of
  the behavior list are used as they are, so that a missing one can be searched for.
- Check what is left behind: the ledger, the panes, what a session was told. Not how often a
  method was called.
- A failure case checks the code with `apperror.Has`, and the line where the user acts on it.
- `t.Parallel()` once at the top of a test. No sleeps and no shared state.
- Fixed times in domain tests. The service reads the clock, so its tests set stored times relative
  to `time.Now()`.

## Stand-ins

- `internal/core/service/fakes_test.go`: `world` implements every outbound port and keeps state.
  `refuses` makes an action fail. It also fails the test when the lock is taken twice.
- `test/integration/fake_*_test.go`: the test binary answers as `herdr`, `gh` or `claude` when it is
  called by that name. It keeps its panes in a file, so several runs of `cos` see one terminal.
- They answer in the shapes of the real programs. When herdr or GitHub answers differently, change
  the stand-in first and see the test fail.

## Not proved by tests

That Claude starts, that a request arrives in its prompt, and that the real GitHub answers in this
shape. Say so in a report, and look at them in a test pane that you close afterwards.
