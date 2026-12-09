# Lint and format

The only added quality runner is golangci-lint, and the only formatter is gofmt, run through it;
never gofumpt. [write.md](../adoption/write.md) plans the install and
[verify.md](../adoption/verify.md) checks it.

## Layout

- One blank line separates handwritten function and method declarations, one-line accessors
  included. It goes before an attached doc comment or directive, never between them and their
  function; anonymous callbacks inside expressions need none. gofmt does not add it.
- A multi-clause SQL statement is a raw string beside the method that owns it, one clause per line,
  as the `UPDATE` in [persistence.md](persistence.md#concurrent-updates) is.
- Handwritten Go lines, tests included, stay within 120 columns. Generated files are skipped by
  their `Code generated ... DO NOT EDIT.` line, golangci-lint's default.

```go
func (e *Error) Unwrap() error { return e.cause }

func (e *Error) Stack() []uintptr { return e.stack }
```

Wrong, as the two methods touch, a layout gofmt keeps and even aligns:

```go
func (e *Error) Unwrap() error    { return e.cause }
func (e *Error) Stack() []uintptr { return e.stack }
```

## Config

Start the module root's `.golangci.yml` from this config. Rule names and settings follow
[golangci-lint's configuration](https://golangci-lint.run/docs/linters/configuration/#revive):

```yaml
version: "2"
linters:
  default: none
  enable:
    - errcheck
    - govet
    - ineffassign
    - staticcheck
    - unused
    - revive
    - lll
  settings:
    lll:
      line-length: 120
    revive:
      rules:
        - name: argument-limit
          arguments: [4]
        - name: var-naming
        - name: receiver-naming
        - name: error-naming
formatters:
  enable:
    - gofmt
```

- With `rules` listed, revive runs only those rules. Keep `argument-limit` 4 and `line-length` 120
  as they are, with no `default: all`.
- `argument-limit` counts `ctx` and every parameter name but not the receiver, so five parameters
  fail ([naming-and-signatures.md](naming-and-signatures.md#signatures)). It checks every function
  and method declaration, domain constructors and helpers included; `Respond` in
  [http-contract.md](http-contract.md) stays at four by taking a `Body`. It skips interface methods,
  function fields and literals, so review port interfaces yourself.
- Never add a lint exception yourself: no `//nolint`, `//revive:disable` or config exclusion.
  Change the code instead; if a framework fixes a signature that cannot fit, stop and ask.
- **Required when** depguard is added: it encodes the import graph in
  [dependencies.md](dependencies.md), with a fixture showing that one forbidden import fails; it
  cannot see same-package or interface-routed peer calls.

## Commands

Install the official release archive, checked against its published checksum, into the ignored
project-local `bin/`; never a floating `latest`, a piped install script or a `go.mod` tool entry.
Run these from the module root through the existing Makefile or task runner:

```sh
./bin/golangci-lint version
./bin/golangci-lint config verify --config .golangci.yml
./bin/golangci-lint run --config .golangci.yml ./...
```

The explicit `--config` keeps a home-directory config out. CI runs the same binary and config
without `--fix` and fails on any issue; `--fix` and `golangci-lint fmt` run locally only when asked.

## Related files

- [write.md](../adoption/write.md): what to install and where; [verify.md](../adoption/verify.md):
  the four-or-five fixture and what lint cannot see.
- [naming-and-signatures.md](naming-and-signatures.md): the parameter rule;
  [persistence.md](persistence.md): SQL.
