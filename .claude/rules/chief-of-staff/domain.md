---
paths:
  - "skills/chief-of-staff/process/internal/core/**/*.go"
  - "skills/chief-of-staff/process/internal/adapter/out/persistence/**/*.go"
---

# Domain

`internal/core/domain` decides everything: where a session goes, its number, its state, whether a
pull request can be merged, what is news. It is pure, so each rule is tested with values alone.

## The aggregate

`Ledger` holds every `Session` in the order they were opened. It is loaded and stored whole.

| Type | Role |
|---|---|
| `Ledger` | aggregate root: finding, numbering, seats, what the board shows |
| `Session` | entity, named by its `PaneID` |
| `Pull` | value inside a session, replaced whole by each look at GitHub |
| `Screen`, `Pane`, `Tab`, `Seat` | what the terminal shows, never stored |

- What can be asked again is not stored: numbers, seats, steps.
- What differs between the kinds of session is in the `kinds` table of `session.go`. Never write
  `if s.Kind == Review` elsewhere: add a column. Looking for the sessions of one kind, as
  `ReviewOf` does, is no difference between them.

```go
var kinds = map[Kind]struct {
	takesSeat bool
	ownsPulls bool
	choice    Choice
}{
	Ask: {takesSeat: true, ownsPulls: true},
}
```

## Unknown is not no

Each unknown has its own value, and the safe side is the one that says less:

- `Told == nil` means that nobody has looked yet; an empty set means that nothing was told. Mixing
  them up makes every old comment news.
- A conflict is unknown until GitHub has worked it out. It is then neither shown as none nor a
  reason to merge.
- A state of the checks that cos has never seen is a failure. Checks that GitHub refuses to tell are
  `ChecksUnknown`, not none.
- A pull request that could not be read, or only in part, keeps what was known of it.
- A session closed at an unknown time, as the user closed its pane, counts from when that is seen.

A lookup that may find nothing says so where it is declared: `Find returns ...; nil means ...`.

## Time

Domain takes `now` and never reads a clock. The ledger stores whole seconds, so compare times with
`Before` and `Sub`, never with `==`.

## Where a decision goes

- About one session: a method of `Session`. About several: a method of `Ledger`. About a place on
  the screen: `pane.go`. About one pull request: a method of `Pull`.
- A service that compares fields, counts, or loops to decide holds a rule that belongs here.
- An adapter that decides what an answer means does too: it maps words of GitHub or herdr to
  domain values and stops.

Wrong, in the service:

```go
if session.Phase == domain.Waiting && len(session.Pulls) > 0 { … }
```
