# Discover the target and map the reference

The shared reference is authoring material. The project handbook records how its rules apply to
actual code, beneath canonical instructions and accepted local decisions. Copied essays or
translated Go syntax do not establish adoption.

## Discovery record

Read canonical instructions, accepted architecture records, manifests, module boundaries and
representative HTTP, background and persistence slices. Inspect generated-code markers, errors
and actual commands. Record:

- Structure: language and framework, module roots, entrypoints, routes, DTO/core/port/adapter
  ownership, generated code and existing guidance.
- Behavior: public request, response and error contracts, invariants, identity and tenancy,
  transactions and external effects.
- Constraints: database or ORM, async and resource lifetimes, deployment and migration limits,
  accepted exceptions.
- Evidence: available commands, implemented tests, a representative executable slice,
  unavailable runtimes and unresolved policies.

Describe current gaps separately from desired rules. Package names, a generated guide or a
passing build do not prove architectural compliance. Inspect public configuration examples, not
secrets; do not modify user-scope instructions or other repositories.

## Choose delivery before writing

Discovery and candidate plans may come first. Writing guidance, rules or pointers waits until
delivery is resolved. Use the native question interface when available, explain the choices in
the user's language, and keep delivery separate from architecture.

- Claude Code native rules: rules and examples live in `.claude/rules/`. They load at startup or
  by path, and activated detail consumes context. No other reader integration is implied.
- Shared handbook plus reader wiring: one authoritative handbook with thin pointers from the
  selected readers. It is reusable across tools, but ordinary documents do not load
  automatically.

For shared mode, ask which readers to connect: Claude Code, Codex and OMP, allowing several.
Offer the full set, not only tools with existing files. No wiring requires an explicit
handbook-only choice. Reuse approved choices; never infer them from the active session or from
file presence. Claude-native rules plus other readers need an explicit mode decision, not two
authorities.

Before writing, show the mode, readers, concrete paths, what loads always, by path or on fetch,
and any effect on shared entrypoints, under the project's approval policy. Preserve the
arrangement on refresh; changing it needs a new decision. Approval is not proof of installation
or loading and does not authorize application changes.

## Map the reference to the project

Map each responsibility to its canonical path, actual target path, owning type or API,
target-language mechanism, disposition and verification, using concrete names. Missing lint
coverage does not waive a rule. For each existing provider and repository method, record the
tables it writes, whether it begins or holds a transaction, and whether it spans aggregates,
then classify each finding below. Splitting files resolves none.

Classify existing mismatches before changing guidance:

- Equivalent naming: record the mapping and use the accepted project names.
- Established exception: preserve its boundary, rationale and scope.
- Unapproved architectural departure: present the conflict and ask which rule governs; do not
  migrate source silently.
- No governing rule: record a handbook gap with the observed code, not an equivalent or an
  established exception.
- Unknown behavior: inspect the actual API or ask the precise unresolved policy question.

Layout cleanup does not authorize changing JSON fields, identifiers, pagination,
authentication, errors or side effects. Preserve current contracts pending decisions.

## Adapt semantics to another language

Explain each conversion instead of imposing parallel Go-style packages:

- Interfaces and ports: a native interface or protocol boundary; no ORM or transport models in
  core.
- `context.Context`: actual cancellation, deadline, task lifetime and transaction scope; `async`
  alone is not cancellation.
- Wrapped errors: typed categories or exceptions that retain private causes, with a stable, safe
  public mapping owned by the adapter.
- Transaction callback: existing repositories and providers resolve one real ORM transaction or
  session through a propagated scope or a verified request- or task-local equivalent; never swap
  singleton fields.
- DTO, domain and record mapping: explicit validation and conversion owners, with hydration,
  loaded-state and serialization semantics and no hidden lazy I/O.
- Composition: supported request, transaction and dependency lifetimes, not assumed singleton
  safety.

Opening a session does not bind all I/O. Verify framework APIs, and surface conflicts with
active-record or route-owned business logic instead of erasing the chosen boundaries.

## Related files

- [write.md](write.md): applicability labels and the handbook output contract.
- [verify.md](verify.md): reader wiring, refresh and validation, including unfamiliar readers.
- [source-tree.md](../go/source-tree.md): the Go source tree.
- [dependencies.md](../go/dependencies.md): import direction and call rules.
- [naming-and-signatures.md](../go/naming-and-signatures.md): command placement and signatures.
- [types.md](../go/types.md): entity and value shapes.
- [lint-and-format.md](../go/lint-and-format.md): quality tooling.
