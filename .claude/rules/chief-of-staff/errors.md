---
paths:
  - "skills/chief-of-staff/process/**/*.go"
---

# Errors

Every failure is an `apperror.Error`: a snake_case code for callers and tests, and one line that
the user or a Claude session reads and can act on.

```go
return apperror.Fail("no_seat", "every slot is taken (%d), close a session first", seatLimit)
return apperror.Wrap(err, "not_sent", "%s is open, but the request was not sent", session.PaneID)
```

- The line says what did not work and what is left behind: a pane that stayed open is named. It
  may hold pane IDs, paths, names of repositories and the first line another program wrote. It
  never holds a token or the text of a comment.
- `Wrap` puts the cause after a colon. Wrap where a layer knows something the cause does not, and
  pass the error on as it is otherwise. There is no prefix with the name of the use case, as the
  command that was typed says it.
- Branch on codes with `apperror.Has(err, code)`, never on text. A code that another layer
  branches on is a constant of the port, as `outport.ShellBusy`.
- Domain and service create refusals with `Fail`. An adapter reports what the outside said and
  does not judge it.
- The command line turns an error into exit 1, `errUsage` into exit 2. Nothing else exits.
- Handle an error or return it. `_ =` is for closing what was only read, for a try whose failure
  the next step reports, and for cleaning up after a failure that is itself returned: a temporary
  file, a worktree that was only half made.

Wrong, as the user is told neither what is left nor what to do:

```go
return errors.New("start failed")
```
