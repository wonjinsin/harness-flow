---
paths:
  - "skills/chief-of-staff/process/**/*.go"
---

# Dependencies

Calls run command line, inbound port, service, outbound port, adapter. Imports point inward:

```text
cmd/cos ---------------> config, adapters, service
adapter/in/cli --------> inbound port, command, domain, internal/pkg
service ---------------> inbound and outbound ports, command, domain, apperror
port/in, port/in/command -> domain
port/out --------------> domain
adapter/out/* ---------> outbound port, domain, internal/pkg
domain ----------------> standard library, apperror, oneline
```

- `internal/core` never imports an adapter, `os`, `os/exec`, `net` or `encoding/json`. Domain also
  reads no clock: it takes `now`, and the service calls `time.Now()` once per command.
- Domain imports neither port package. `command` never imports its parent `port/in`.
- An adapter never imports another adapter. `cmd/cos` may hand one's result to the next.
- `internal/pkg` holds mechanics: run a program, replace a file, carry an error. No policy.
- `SessionService` is the only service. A second one needs a second domain, not a second file.

Wrong, as the service reaches past the port and domain reads the clock:

```go
out, err := exec.Command("herdr", "pane", "list").Output() // in service
s.ClosedAt = time.Now()                                    // in domain
```

## Composition

`cmd/cos/main.go` builds every adapter once and passes it in through constructors. Four parameters
at most; `SessionDependencies` and `cli.Dependencies` are the named inputs of the larger ones. No
globals, registries or `context.Value`.

The context of a run starts in `main` with the signals and goes first into every call that leaves
the process. No layer swaps in `context.Background()`.

## Check

`go vet` rejects cycles, not every forbidden import. After a change to imports:

```sh
go list -f '{{.ImportPath}}: {{join .Imports " "}}' ./internal/core/...
```
