# Write the handbook

## Applicability labels

A rule in the reference or the project handbook is `Required` unless it opens with another label
in bold: `**Required when** <condition>:`, `**Optional**:` or `**Needs project decision**:`.

- `Required`: holds for every ordinary request-driven application on this profile: inward
  dependencies, explicit composition and boundary mapping, context propagation, safe inputs and
  errors, clear ownership, tested invariants and honest verification of the changed path.
- `Required when <condition>`: the mechanism follows a real guarantee named in the condition.
  Example: all-or-nothing writes to one database require an application transaction.
- `Optional`: worth adding only when a concrete cost justifies it, such as a cache or a
  dedicated read model; leaving it out does not break the declared contract.
- `Needs project decision`: business policy, compatibility, aggregate or tenant boundaries,
  provider guarantees or infrastructure constraints that the code and accepted documents do
  not establish, such as email equivalence or authorization policy.

Labels never demand full DDD, microservices, distributed transactions, queues, caches or circuit
breakers by default. Calling something a PoC does not waive a `Required` rule.

## Decide applicability before materializing patterns

Assess every reference file, including production risks a PoC lacks. Record each disposition
with its scope and rationale:

- Adopted: a project rule with concrete paths and examples.
- Deferred: relevant but later or blocked; name the trigger or decision, and claim no compliance.
- Not applicable: no matching guarantee or mechanism; say why and revisit when risk changes.
- Open: code and accepted requirements do not establish the policy.

One-insert CRUD needs constraints, not a broker. An all-or-nothing multi-write needs one
transaction now ([transactions.md](../go/transactions.md)); reliable post-commit publication
needs an outbox or equivalent, not an inline HTTP call. Do not invent tenants for a tenantless
project.

## Go tooling scope

Plan project-local golangci-lint concretely: a compatible pinned official version, an ignored
binary location, the module-root `.golangci.yml`, existing runner commands and the CI job.
Merge existing quality configuration. No gofumpt, duplicate standalone linters or unrequested
analyzers. Show non-handbook paths and actions before running anything. Respect handbook-only,
no-install and no-CI-edit scope; document deferred steps without re-asking settled choices.
Handbook approval does not permit source moves, global installs, application `go.mod` changes,
broad formatting or `--fix`.

## Output location

Use accepted locations that fit the selected plan. Do not move guidance silently, put durable
rules in ignored plans or specs, or force-add ignored files.

- Claude Code native rules: `.claude/rules/architecture.md` is the common entrypoint; detailed
  rules go in focused files such as `domain.md`, `http.md` and `persistence.md`, named in the
  plan. Files without `paths` frontmatter load at startup. A conditional file's frontmatter
  lists globs of real source paths under `paths`, and the file loads when a matching file is
  read, written or edited. Keep planning-critical rules in the common surface before any scoped
  trigger. Do not load the encyclopedia unconditionally or drop detail to meet a length quota.
  No shared mirror, extra root pointer or other reader is implied.
- Shared handbook: keep its accepted location. If none exists, propose `docs/guidelines/index.md`
  and adjacent pages. Reader files hold approved reading instructions, not copies.

## Handbook shape

- Always-read files hold rules every change needs; conditional files hold the rest and start
  with `Read when: <condition>` (Claude Code native rules use `paths` frontmatter instead).
- Every file has at most 100 lines of at most 100 columns; split by topic, never cut a guarantee.
- The entrypoint holds a routing table from each task (planning, each kind of change, review,
  setup refresh) to the files it needs, and records:
  - the approved profile, the responsibility-to-path map, its authority beneath canonical
    instructions, and local exceptions with reasons;
  - mode, readers, output and wiring paths, loading conditions, shared-entrypoint effects and
    proposed, approved or verified status;
  - the disposition ledger, separating rules from implemented state;
  - exercised verification and its limits, without fossilizing historical logs into rules.

## Required depth

For each substantial rule give one sentence, its actual owner and paths, one correct
target-language example (with its failure path when the rule guards one) and one check. Add
rationale, violations or revisit triggers only where a reader would otherwise choose wrongly.
"Follow SOLID" or "add transactions" is not a rule; repeated boilerplate adds no depth.

Include one complete slice with success and negative behavior: real entry adapter, handler and
DTO, inbound contract, service and domain, outbound contract, concrete adapter and mapping,
composition. Trace an actual compound decision, collection calculation and representation
conversion to named owners with before/after calls and direct checks. Include read models and
application inputs and results, and state absent behavior rather than inventing it.

A code example fits in one file; a longer implementation points to the project's real source
path. Fragments name their surrounding types and assumptions and do not pose as runnable apps.
No placeholders or `TODO` in accepted examples; verify unfamiliar APIs or name the blocked
example. When a change renames or removes a symbol, path or test, update the handbook in the
same change and delete stale paths.

## Related files

- [discover.md](discover.md) settles delivery; [verify.md](verify.md) wires readers and refreshes.
- [behavior-ownership.md](../go/behavior-ownership.md): owners for compound behavior.
- [naming-and-signatures.md](../go/naming-and-signatures.md): command placement and callers.
- [lint-and-format.md](../go/lint-and-format.md): golangci-lint settings, checks and limits.
