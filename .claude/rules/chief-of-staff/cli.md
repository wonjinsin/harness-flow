---
paths:
  - "skills/chief-of-staff/process/internal/adapter/in/**/*.go"
  - "skills/chief-of-staff/process/cmd/**/*.go"
  - "skills/chief-of-staff/process/internal/config/**/*.go"
---

# Command line

`internal/adapter/in/cli` turns words into one call of the inbound port and the answer into lines.
A command is a method of `CLI` and an entry of `actions()` with its usage line.

## Contract

| | |
|---|---|
| Exit 0 | done; the answer is on stdout and stderr is empty |
| Exit 1 | it did not work; one line on stderr, `cos: <why>` |
| Exit 2 | typed wrong; the usage of that command, or of all, on stderr |

- `errUsage` is the only way to exit 2. A value that is typed right and refused is exit 1.
- stdout holds results only. The pane of a new session is printed before Claude starts in it.
- A command that prints a sentence for the calling session (`doneNote`) owns the wording here. Which
  kind of session hears it is in the `kinds` table of the domain.
- Options count only at the end: a title may look like an option. `splitChoice` owns this.

## JSON

`cos list --json` and `cos check` are read by the board in `../mod`. `view.go` owns the shapes.

- Codes only, no words for people: the board has the words.
- An unknown value is `null`, an empty list is `[]`, a flag is always there. Never `omitempty`.
- `SetEscapeHTML(false)`, so that a title comes out as it was typed.
- A changed shape changes the fixture of the mod in the same commit: `contract_test.go` fails
  until `go test ./internal/adapter/in/cli -run Contract -update` has written it.

```go
type rowView struct {
	Number *int   `json:"number"` // null for a closed session
	Pane   string `json:"pane"`
}
```

## Input that cos does not trust

`cos` may run without the user being asked, so it takes a request only as a file that a Claude
session wrote to its scratchpad. `request.go` opens the file without following a link, checks that
what it opened is what is at the real path, and refuses what is not plain text of at most 256 KiB.
Repository names and pull request links are matched whole, never searched for in a text.

## Config

`config.Load` is the only place that reads what the environment tells `cos`. An adapter that starts
a program hands the environment on; `console/claude` adds the layout unless the user chose one.
The binary finds the skill and the mod from its own real path, so installing means linking to
`bin/cos`, never copying it.
