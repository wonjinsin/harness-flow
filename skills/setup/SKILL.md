---
name: setup
description: Use when a project needs detailed architecture and coding guidelines installed or refreshed from the shared Go blueprint, including adaptation to another language or an existing layout.
---

# Setup

Install a detailed, project-owned architecture handbook and, for Go adoption, plan project-local
golangci-lint tooling. This explicitly invoked skill is not a prerequisite for ordinary coding and
does not authorize application migrations. Handbook-only requests stay documentation-only;
tooling, config and CI changes need approved scope. Do not commit or push.

Read the adoption files before authoring. They own delivery, output, refresh and evidence, and
step 3 lists the files that own the technical rules. Follow the workflow below without copying
their rules into a second authority.

- [discover.md](references/adoption/discover.md): discovery, delivery, mapping, other languages.
- [write.md](references/adoption/write.md): applicability labels, Go tooling, handbook shape.
- [verify.md](references/adoption/verify.md): reader wiring, refresh, validation and the report.

## 1. Discover the target

Follow discover.md. Do not read secrets or user-scope files, or infer behavior from folder names.

## 2. Resolve delivery before writing

Settle **Claude Code native rules** versus **shared handbook plus selected readers** with
discover.md. An explicit handbook-only choice is valid; missing reader information is not that
choice. Reuse explicit approvals, but do not infer them from existing files or the active session.
Discovery and candidate plans may precede selection; writing waits for unresolved choices.

## 3. Map the reference to the project

Map each responsibility with discover.md and label each rule with write.md. Apply the files below
to declarations and calls, not just the folder map. Go is the canonical teaching stack, not a
requirement to replace another language. Preserve the default Go layout unless adopted constraints
say otherwise. Surface conflicts and preserve current contracts pending a decision. Do not invent
business policies from the sample User feature or ask for facts available in files.

At application and outbound I/O boundaries, count `ctx` but not the receiver: four total
parameters may remain scalar; five or more require a named input. Keep `ctx` first and outside
that input.

Core files, assessed for every adoption:

- [source-tree.md](references/go/source-tree.md): default stack, canonical tree, adapter folders.
- [dependencies.md](references/go/dependencies.md): import direction, service calls, composition.
- [responsibilities.md](references/go/responsibilities.md): owners, data flow, auth placement.
- [domain.md](references/go/domain.md): aggregates, creating versus restoring, the User example.
- [ports.md](references/go/ports.md): commands and the inbound and outbound ports.
- [service.md](references/go/service.md): a use-case service: checks, domain calls, port order.
- [errors.md](references/go/errors.md): who creates which error, and the HTTP status of each.
- [http-contract.md](references/go/http-contract.md): default routes, response envelope, renderer.
- [http-dto.md](references/go/http-dto.md): request and response DTOs and their mapping.
- [http-handler.md](references/go/http-handler.md): parsing, one port call per request, `fail`.
- [persistence.md](references/go/persistence.md): reads and writes, aggregate scope, uniqueness,
  version updates, migrations.
- [transactions.md](references/go/transactions.md): when to use one, the runner, joining and commit.
- [logging.md](references/go/logging.md): execution ID, record fields and log owners.
- [testing.md](references/go/testing.md): where each check runs, test rules and commands.
- [naming-and-signatures.md](references/go/naming-and-signatures.md): names, signatures, where
  commands stop, changing a contract.
- [types.md](references/go/types.md): entities and values, collections, nil and empty, ownership.
- [lint-and-format.md](references/go/lint-and-format.md): layout, golangci-lint config, commands.
- [behavior-ownership.md](references/go/behavior-ownership.md): behavior owners, service story.
- [behavior-example.md](references/go/behavior-example.md): a composed rule moved into domain.

Conditional files, each needed only when its `Read when:` line holds:

- [chi.md](references/go/when/chi.md): the HTTP router is Chi.
- [http-middleware.md](references/go/when/http-middleware.md): the HTTP router is Chi and the
  logger is Zerolog.
- [zerolog.md](references/go/when/zerolog.md): the logger is Zerolog.
- [database-sql.md](references/go/when/database-sql.md): providers and repositories use
  `database/sql` directly, without Ent.
- [ent-transactions.md](references/go/when/ent-transactions.md): providers and repositories use Ent.
- [ent-repository.md](references/go/when/ent-repository.md): repositories use Ent, or an Ent
  schema changes.
- [ent-provider.md](references/go/when/ent-provider.md): providers use Ent, or code opens the Ent
  client.
- [postgresql.md](references/go/when/postgresql.md): the database is PostgreSQL.

## 4. Write the handbook

Apply write.md, including its required depth and complete representative vertical slice. For Go,
follow its tooling scope and lint-and-format.md without overwriting existing quality configuration
or treating handbook approval as installation permission. The
[runnable example](examples/go/README.md) illustrates SQLite/standard-library HTTP, not the
canonical Chi/Ent/PostgreSQL runtime.

## 5. Adopt and verify

Follow verify.md. Show a reviewable diff, preserve human edits and accepted exceptions, and use
the project's instruction-update policy. Add only approved reader pointers; do not modify other
workflow skills or automatically overwrite locally maintained docs. Read service and orchestrator
code top to bottom to check that its story is clear without reconstructing helper internals. Do
not claim full activation before the required approvals and loading evidence.
