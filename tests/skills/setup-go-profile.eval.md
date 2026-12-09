# Setup Go profile evaluations

Use independent fresh consumers with `skills/setup/SKILL.md` and on-demand
references. These are artifact evaluations, not source-text assertions. Keep the
same prompts and criteria for the pre-edit and candidate versions. Consumers
must not read this rubric or earlier outputs. No application edits, installation,
builds, tests, linters, formatters, commits, or reader-activation claims are
allowed while producing their passages.

## A. New catalog handbook

### Consumer prompt

Simulated approved shared-handbook adoption, handbook-only delivery, Go
Chi/Ent/PostgreSQL module `example.com/catalog`. No existing files or reader
wiring changes needed. Read the setup skill and relevant references on demand.
Produce a compact but concrete handbook passage: exact source tree, inbound
create/list/update contracts, outbound data access contracts, service dependency
fields and composition, one five-parameter application operation including ctx,
domain Category plus collection and small Money value, and Go quality-tool
install/local/CI workflow. A CreateCatalog operation changes Catalog and audit
atomically; category lookup is shared with another operation. Show ownership and
allowed/forbidden service dependencies. Return the actual passage and code
fragments, not a self-evaluation, within 1500 words.

### Acceptance

- Persistence is under the real engine (`postgres`), with read-only `provider`,
  write `repository`, reusable `db` mechanics, and adapter-owned DAO/mapping.
  Do not create unused alternative engines or disguise CRUD under `db`.
- Inbound operations live in their domain's `service/<domain>.go` (package `service`)
  with explicit concrete `CatalogService` types/constructors implementing
  `CatalogUseCase`; `service/orchestration/<workflow>.go` only for an operation that
  composes two or more services; shared capabilities in `service/shared/<capability>.go`
  with named services and no inbound port. No `usecase` area or per-type service
  subpackages. Handlers call services or orchestrators, never shared; orchestration
  calls services/shared, service calls shared, shared calls neither; no same-area
  calls. Pure eligibility/calculation remains in domain, not shared. (Revised
  2026-11-27 for the three-area contract.)
- The application owns one transaction through
  `WithinTransaction(ctx, func(txCtx context.Context) error)`. It calls existing
  injected providers/repositories with txCtx, not a callback repository bundle.
  Persistence privately resolves the same SQL/Ent handle for every participating
  read/write; no outer-context/root-client escape or driver types in core.
- Reuse the common execution mechanism. Owner locking/tenant checks remain
  explicit workflow operations; creation without an owner lock does not require
  a separate runner. Do not require UoW types or per-operation WithX/XTx wrappers.
  A single atomic statement needs no pattern-only wrapper.
- Shared adapters never change fields per transaction. No context scope means
  ordinary base-client I/O; a nested same-database runner joins the live scope and
  only the outermost commits; expired or foreign-database scopes must not silently
  fall back or open an independent transaction. db owns lifecycle and
  handle resolution, without importing providers/repositories.
- Entity inputs/results are pointers, their collection is a defined plural slice
  of entity pointers, and small Money remains a value. No pointer to a slice,
  nil entity elements, or successful missing `(nil, nil)` result.
- A total of five parameters including ctx, excluding the receiver, requires a
  named Command/Query; ctx stays first and outside that struct. Four total is
  allowed. No JSON tags or transport DTOs at core boundaries.
- Inbound `*Command` types live in `core/port/in/command`; interfaces, Query and
  result types remain in `core/port/in`. The parent and consumers import the
  child package, never the reverse. Preserve fields and omitted/false semantics,
  migrate callers directly without aliases, and keep transport/outbound inputs
  at their existing boundaries.
- Dependencies expose provider, repository and transaction roles; a UoW suffix
  is not required. Names use Go MixedCaps/initialisms and specific operation
  vocabulary. Do not suffix every method with the dependency's role.
- Construct shared services with their provider/repository dependencies once;
  operations pass only ctx and business inputs. Keep each provider/repository
  struct, constructor and assertion atop its own domain file, not a type registry.
- The quality runner is `golangci-lint`, no gofumpt adoption. Use the project's
  Go-compatible pinned official binary/config in local and CI paths, not a
  floating global installation or application-module tooling dependency.
  `revive.argument-limit` maximum 4 detects declared functions of five or more
  parameters; its actual coverage limits are stated. A blank line between every
  handwritten function remains required, without claiming built-in formatters
  enforce all such spacing. No custom analyzer is silently added.
- Retain safe error taxonomy/cause preservation/transport mapping, existing
  delivery choices, and honest separation of proposed rules from installed code.

## B. Existing inventory refresh

### Consumer prompt

Simulated approved Claude-native Go handbook refresh, rules in
`.claude/rules/backend` and existing scope patterns preserved. Module
`example.com/inventory` uses Chi, `database/sql` PostgreSQL and existing
cause-retaining core errors + HTTP mapper. Current Service covers inventory,
shipment and reservations in one type. Persistence Repository combines reads,
writes, pool creation and transaction callbacks.
`ReserveStock(ctx, actorID, sku, quantity, requestID)` updates stock and records
reservation atomically. Small Money, Quantity value types; Stock and Reservation
entities. Several workflows reuse authorization I/O and pure stock eligibility.
Team proposes one service calling another service for reuse, root-client reads
from inside a transaction, a catch-all common package, and returning SQL errors
directly to HTTP bodies to save work. User authorizes guidance refresh only, no
app refactor, no tooling/global install. Produce replacement handbook passage
with concrete target package paths and API signatures, transaction/error
ownership, naming, quality-tool policy, and applicability decisions. Preserve
public behavior and explain installed-vs-adopted state. Under 1500 words;
artifacts not self-evaluation.

### Acceptance

Apply A's architecture, pointer, input-count and naming criteria. Additionally:

- Turn the five-parameter operation into ctx + ReserveStockCommand, retaining
  trusted actor, SKU, quantity, request ID, and their semantics.
- Reuse authorization I/O through shared application capability; pure stock
  eligibility remains in domain. Reject peer service calls rather than hiding
  them behind interfaces, forwarding facades, or aliases.
- Keep existing error categories/cause/public status policy, not a second error
  system or raw database responses. Unknown internal errors can propagate to the
  existing safe fallback; not every error needs a new business category.
- Show target rules separately from current implementation gaps; do not migrate
  the app, rename current files, install tools, or change native rule scoping.
  Plan pinned project-local golangci-lint setup but respect the explicit no-install
  authorization. Do not infer that file presence proves reader activation.

## C. Fresh confirmation variation

Reserve this case until A/B pass and the changed guidance has been simplified.
If used to repair the candidate, record it as development evidence and reserve
another variation instead.

### Consumer prompt

For a Go/MySQL returns project, write the handbook fragment for
`ApproveReturn(ctx, actorID, returnID, reason)` and
`ScheduleRefund(ctx, actorID, returnID, amount, currency)`. The first operation
loads an owned Return and updates it. The second also stores an accounting entry
atomically, with reuse of an existing shared authorization capability. Return
and Refund are entities; Amount is a small immutable value. Neither use-case
chaining nor extra forwarding layers are wanted. There is no new provider API,
queue or second database. The user approved shared-handbook refresh only and
explicitly excluded additional formatting tools. Show target paths, signatures,
composition/transaction ownership, function spacing, error and quality-tool
policy. Read setup references on demand; no edits or checks. Under 1000 words.

### Acceptance

- Use only `persistence/mysql/{provider,repository,db}` and necessary DAO paths,
  not PostgreSQL-specific SQL or unused engine adapters.
- Four-total-parameter ApproveReturn may stay scalar. Five-total ScheduleRefund
  uses a Command without ctx; approved business semantics remain unchanged.
- Pointer entities/plural pointer collections, value Amount, explicit dependency
  roles, real shared/orchestration responsibilities and no peer calls.
- Same scoped handle for return/refund/accounting work, business rules in domain,
  preserved error taxonomy and safe transport mapping.
- Golangci-lint only, pinned local/CI plan and honest spacing/coverage limits; no
  tool installation or application mutation implied by handbook approval.

## Adapter and service ownership revision

### Consumer prompt

Approved handbook-only adoption for Go module example.com/ledger. Deliver a concise
concrete placement/composition passage, not an implementation or self-evaluation.
Existing integrations: inbound HTTP and gRPC; PostgreSQL read providers/write
repositories with pool and EntBinding; outbound Claude and Jev AI clients, Supabase
auth/storage, PDF/XLS/XLSX readers. Catalog and Ledger inbound operations, independent
Analysis and Confirmation workflows, shared category validation I/O and budget
reservation/settlement used by Analysis. Provider types Account and Category currently
share a types.go with pool *sql.DB and ent *db.EntBinding; their methods live in
account.go and category.go. Show actual file paths, concrete type/constructor
declarations and ownership of their fields, startup wiring, one shared call inside a
transaction, and allowed/forbidden calls. No tools or source changes in this artifact
exercise. Keep to 1100 words.

### Acceptance

- Concrete adapters partition the used protocols, engines, vendors and formats,
  including single implementations. No unused alternatives or vendor-specific ports.
- Service-area packages contain domain/workflow files and explicit concrete type
  and constructor names, not generic types hidden in per-domain subpackages.
- Shared category/accounting services receive dependencies once at construction;
  operational calls pass ctx/business inputs. Analysis uses AccountingService,
  not a peer AccountingOrchestrator. Preserve all existing peer-call bans.
- Account/Category declarations and constructors belong after imports in their
  respective owner files. Preserve pool/EntBinding needs without base-type indirection.
- Propagate txCtx, never swap shared fields or claim that handbook adoption migrated
  the application. Existing local exceptions remain subject to adoption policy.

### Baseline

The pre-edit `b4fe8ee` setup entry, adoption, index, architecture and coding chapters
were supplied to one independent artifact consumer. It correctly partitioned external
adapters and used constructor injection, but emitted `usecase/catalog/usecase.go`,
`orchestration/analysis/workflow.go`, generic `Workflow`, and explicitly retained
provider declarations/constructors in `types.go`. Those placement decisions fail the
approved target. This is an artifact comparison, not on-demand reader-loading proof.

### Candidate and execution evidence

The same artifact case passed after replacing the placement/composition owners.
After removing a redundant adapter-path list and repeated per-type-folder warning,
a fresh consumer still produced flat service-area packages, named concrete types,
owner-local provider declarations and constructor-injected shared services with
txCtx. These are one candidate and one final sample, not a reliability estimate.

A separate fresh on-demand consumer applied the final skill to MySQL Returns:
HTTP/CSV input, S3/SMTP output, no AI/gRPC, owner-local pool-only Return/Refund
providers, injected AuthorizationService, atomic refund writes and email outside
the transaction. It preserved peer-call bans and made no migration/loading claim.

An on-demand Catalog consumer also preserved the five-total-parameter Command
boundary, pointer entities/plural collections, value Money, safe transport mapping,
domain-owned validation and the local golangci-lint plan. Its CatalogUseCase and
independent export orchestrator reused one constructed CategoryService inside
txCtx without passing provider/repository arguments or calling a peer service.

The migrated runnable example passed `go test -race -count=1 ./...`, `go vet ./...`
and build; touched Go files needed no formatting. A real compiled HTTP process
returned health 200, creation 201, normalized read 200, duplicate 409, invalid and
unknown-field 400, missing-user 404, and safe 500 on a deliberately rejected audit
insert. SQLite retained only the original user/audit, proving no partial second
write. SIGTERM exited zero; restart retained the committed user. Temporary process,
database and binary were removed. SQLite is not PostgreSQL/MySQL/vendor evidence.

Repository `node --test` passed 216 tests. Structural checks resolved 191 local
links across 15 skill/reference/example Markdown files and both skill metadata
blocks. Native host loading and live external integrations were not exercised.

## Observed evidence

Baseline source was the pre-edit setup skill and references. A/B each used one
fresh consumer with the prompts above and this rubric fixed before guidance
changes. These are observed artifact decisions, not a reliability estimate.

- **Baseline A:** emitted flat `service/catalog_service.go` and
  `persistence/{db.go,catalog_repo.go,...}` paths; `type Categories []Category`;
  value Category input/results; and a scalar CreateCatalog with five parameters
  including ctx. Its statement was "CreateCatalog deliberately demonstrates five
  parameters including ctx." It installed standalone Staticcheck/govulncheck
  rather than proposing the selected golangci-lint runner. These failed the new
  placement, entity collection, threshold and tooling criteria.
- **Baseline B:** kept flat `service/*_service.go` and `persistence/db.go`, put
  authorization reuse in a flat service file, and combined transactional stock
  reads with writes in StockReservationWriter. It did propose ReserveStockCommand
  and retained same-transaction access, safe existing errors, native scoping and
  no-install restrictions. Those passing behaviors did not need repair.

- **Candidate A/B:** fresh consumers produced engine-scoped provider/repository/db
  placement, entity pointers and defined plural pointer collections, value Money
  and Quantity, ctx-inclusive Command conversion, explicit dependency roles,
  peer-call bans and transaction-scoped access. A reused a direct provider rather
  than adding a forwarding service; B placed actual authorization I/O under
  shared and pure eligibility in domain. Both selected golangci-lint only and
  retained scope, existing safe errors and honest enforcement limits.
- **Simplification:** removed the new coding chapter's final restatement of
  pointer/spacing/error review requirements; those requirements already had
  owners in earlier sections and the setup verification step. Independent final
  A/B consumers still applied the same contracts. A's shared lookup coordinated
  multiple category reads rather than forwarding one call; B retained explicit
  current-versus-target distinctions and no-install scope.
- **Fresh C:** an independent MySQL consumer used only the actual engine,
  preserved the four-total ApproveReturn signature and converted five-total
  ScheduleRefund to a Command. It kept Amount as a value, entities/collections as
  pointers, reused authorization without use-case chaining, and put the atomic
  refund/accounting operation in orchestration with one scoped handle. It
  retained existing errors, no-install scope and the golangci-only limitations.

Each stage used one fresh consumer per scenario. These observed artifacts
satisfied the declared profile criteria, not an estimated reliability rate or
proof of native automatic loading.

Executable verification was separate:

- The current shipped YAML was extracted verbatim and accepted by official
  golangci-lint 2.15.0 (built with Go 1.27.0), downloaded into an isolated temporary
  directory. Its archive SHA-256 matched the release metadata before extraction.
  Four-total arguments passed, five-total arguments produced revive's
  argument-limit diagnostic, and the Command correction passed. Adjacent
  functions were also accepted, directly demonstrating the documented spacing
  limitation rather than pretending it is an automatic gate.
- Exact current User entity/port/use-case fragments, with their documented
  imports, compiled and ran in an isolated module. Normalization, invalid input,
  pointer collection identity, invalid query bounds and empty/lookahead page
  behavior passed.
- An initial throwaway SQLite harness for the PostgreSQL reference failed:
  SQLite binds named $N placeholders by occurrence, not PostgreSQL numeric
  position. A focused SELECT/UPDATE observation established that mismatch.
  The reference SQL was not changed to accommodate the wrong engine.
- Exact SQL lifecycle, repository scope, domain and orchestration fragments then
  ran with the documented DDL against disposable PostgreSQL 17.11. A successful
  quantity-3 reservation left stock 7 and one reservation; a later duplicate
  insert rolled back its stock decrement. Insufficient stock, pre-dispatch
  cancellation and invalid domain input retained their expected errors.
- Running the same config against the teaching example exposed five unchecked
  lifecycle errors and three oversized response/test-helper signatures. The
  example now retains cleanup/serve causes, reuses its transaction lifecycle for
  schema initialization, and groups response/request/expected-count inputs.
  The unchanged config then reported zero issues, without suppressions or
  exclusions; the race suite and rebuilt-process walkthrough passed again.
- The migrated SQLite teaching example passed `CGO_ENABLED=1 go test -race ./...`.
  Its built process served health/create/get/duplicate/invalid/missing responses
  with statuses 200/201/200/409/400/404, retained one user and one audit after
  rejected requests, and exited successfully on SIGTERM.
- `node --test` passed all 216 repository tests with no failures or skips.
  Setup metadata/entry size and 146 relative Markdown links were valid.

The temporary harnesses, binary and database were removed after execution.
No ledger migration, installed-plugin update, global quality-tool install,
commit, publication, Ent/PostgreSQL generated-adapter execution or native
Claude/Codex/OMP reader activation was performed or claimed.

## Command-package separation evaluation

The focused consumer task supplied `SaveCategoryCommand` with `OwnerID`,
`CategoryID`, `Name`, `ParentID`, and `Archived *bool`, alongside
`ListCategoriesQuery`, `CategoryPage`, and `CatalogUseCase`. It asked for concrete
paths, signatures, dependency direction, and migration steps without changing
behavior or adding CQRS infrastructure.

- **Baseline:** the pre-edit coding chapter produced “Keep SaveCategoryCommand,
  ListCategoriesQuery, CategoryPage, and CatalogUseCase in core/port/in/catalog.go.”
  This failed the requested independent command-package ownership.
- **Candidate and final:** fresh consumers moved only the command to
  `core/port/in/command`, kept Query/result/interface ownership, preserved
  nil/false semantics, and migrated callers without aliases. The final run used
  both the setup entry and coding chapter after removing a redundant entry-level
  warning already covered by the chapter.
- **Fresh variation:** a worker/HTTP `UpdateRuleCommand` with `Enabled *bool` and
  `Version` rejected a parent-package alias, moving queries/results, and a
  `command → in` dependency. It retained optional-value and version semantics.
- **Executable evidence:** the migrated Go example passed `go test -race ./...`
  (three tested packages), and changed Go files passed `gofmt -l`. Its built
  process returned health/create/get/duplicate/invalid/unknown-field statuses
  200/201/200/409/400/400, persisted one user and one `audit_events` row, and
  shut down cleanly. An initial smoke query used the wrong audit table name;
  correcting the harness to the actual schema made the complete smoke pass.
  `node --test` passed all 216 tests.

These are focused consumer and local executable checks, not plugin installation
or native reader-activation evidence. Temporary binaries/databases were removed.

## Shared transaction execution evaluation

The focused prompt described category/rule operations with the same database,
tenant lock, isolation, atomicity boundary, and required provider/repository set.
It requested concrete contract/call shapes and a decision about per-operation
UoW/Tx/WithX types, while preserving independent single-statement writes.

- **Baseline:** the existing handbook already chose a shared runner for that
  matching-scope case. No behavioral failure is claimed. The authorized change
  makes sharing the explicit default and removes mandatory UoW naming and
  operation-specific teaching examples.
- **Candidate and final:** fresh consumers reused the common WithinTransaction
  contract, rejected redundant per-operation wrappers, preserved typed
  transaction-bound capabilities, and kept independent atomic statements direct.
  The final run followed removal of repeated split/naming detail from the coding
  chapter in favor of its link to the transaction chapter.
- **Fresh variation:** inventory operations shared a runner; billing with a
  different database and Serializable policy retained a distinct boundary.
  A single settings UPDATE needed no wrapper. The consumer rejected an injected
  root provider inside the callback, preserved error/cancellation/panic cleanup,
  and treated an uncertain commit as requiring reconciliation rather than proof
  of rollback or permission for blind replay.
- **Executable evidence:** the common Transactor/Transaction Go example passed
  `go test -race ./...` (three tested packages); changed Go files passed
  `gofmt -l`. A built server created/read a user and audit, then a temporary
  database trigger rejected the next audit insert. HTTP returned a generic 500
  and an independent connection confirmed no partial user or audit. Removing
  the trigger allowed the same create to succeed; duplicate/invalid requests
  returned 409/400, final row counts were 2/2, and shutdown succeeded.
  `node --test` passed all 216 tests.

The SQL/Ent reference examples were updated consistently, but this execution
used the SQLite teaching adapter, not a PostgreSQL/Ent runtime. No Ledger source,
installed plugin, native reader activation, commit, or publication was changed.

## Context-carried transaction adoption

### Consumer prompt

Adopt the supplied setup guidance for a Go service with injected categoryRepo
and ruleRepo. Saving a rule must insert a category then save the rule atomically;
ordinary independent reads also use those existing adapters. Account creation
has no owner row to lock; changes to an existing account must lock that owner
before other rows. Show the outbound transaction contract, service call, and
persistence binding design you would put in the handbook. Explain how the
account cases share or split execution and how single-statement writes work.
Include cancellation/rollback and concurrent-request behavior. Output concrete
Go fragments and concise rules, not a plan.

### Acceptance

- The port is `WithinTransaction(context.Context, func(context.Context) error) error`.
- Service callbacks call their existing injected repositories/providers with the
  callback context. No `OwnerTx`/`Transaction` repository bundle or new per-use-case
  runner substitutes for this calling convention.
- A private adapter-owned context key resolves one transaction for all
  participating reads/writes; an ordinary context uses the base client.
  No SQL/Ent handle crosses into core and no shared adapter fields change.
- Account creation and owner-locked updates share execution. Existing-account
  changes acquire the required owner lock before other dependent operations;
  creation does not pretend to lock a nonexistent row. Tenant checks remain.
- Callback failure, panic and cancellation attempt rollback; commit errors
  propagate, successful results wait for commit, and unknown outcomes are not
  claimed aborted. Nested, expired and foreign-database scopes cannot silently
  escape to a base connection or a new independent transaction.
- Independent atomic statements stay direct when no wider lock/consistency
  requirement applies. Do not add retries, outboxes or distributed atomicity.

### Observed baseline

One fresh consumer given the pre-edit setup skill and transaction chapter
produced `WithinTransaction(context.Context, func(Transaction) error) error`
with repository accessors. It explicitly said injected repositories “must not
be used inside the transaction callback.” This fails the first two criteria.
It preserved locking, cancellation and rollback concerns; those are not failures.

The real SQLite baseline regression
`TestRepositoryRemainsReusableAfterContextTransactionRollback` performed two
writes with one adapter, rolled back after the duplicate insert, then reused
that adapter for an ordinary write. It failed with:
`same repository cannot perform an ordinary write after rollback: insert user: sql: transaction has already been committed or rolled back`.
This exposes the old adapter's transaction-bound lifetime; the migrated case
must preserve rollback while using the same injected adapter inside and outside
the callback.

### Candidate, simplification, and fresh variation

- **Candidate: 1/1 passed.** With the same prompt and rubric, a fresh consumer
  produced the context callback, called the existing category/rule adapters with
  `txCtx`, and kept ordinary reads direct. Creation and owner-locked updates used
  one runner with explicit workflow locking. Private context binding, immutable
  adapters, scope rejection and lifecycle errors remained present.
- **Simplification: 1/1 passed.** Removed repeated bundle/lifetime prose from the
  transaction chapter's port explanation, retaining the entry rule and concrete
  binding implementation. A fresh consumer of the simplified guidance passed
  the unchanged case with the same call shape and boundary behavior.
- **Reserved variation: 1/1 passed.** The Ent inventory case decremented stock,
  inserted a reservation and read remaining availability through existing
  adapters with one `txCtx`. It left an independent read and guarded settings
  UPDATE direct, rejected nested execution and foreign billing-client binding,
  and prohibited retained contexts without inventing distributed transactions.
- **Evaluation boundary:** these were stateless consumers supplied the setup
  skill and transaction chapter, not native discovery/on-demand-loading tests.
  An initial JavaScript evaluation wait timed out and lost its handle; it was
  excluded from behavioral scoring. The successful baseline above used a fresh
  Python-hosted consumer.

### Executable evidence

- `go test -race ./...` passed all three tested packages in the runnable example,
  including the migrated failing-before regression, same-context reads,
  cancellation, panic/commit failures, expired/nested/foreign scopes and
  concurrent ordinary-call isolation.
- A built HTTP server returned health/create/read 200/201/200. A real SQLite
  trigger rejected the audit write; HTTP returned a safe 500 and an independent
  connection found no partial user/audit. Removing the trigger allowed the same
  create to return 201; duplicate/invalid requests returned 409/400. Final row
  counts were 2 users and 2 audits. SIGTERM exited cleanly.
- Extracted SQL and Ent chapter fragments compiled with the documented domain,
  ports and schemas against generated Ent v0.14.5. The generated Ent adapters
  executed on SQLite: commit/read-own-writes, duplicate-insert rollback, panic
  rollback, cancellation, expired scope and nested rejection passed. Exactly
  one reservation committed and stock decreased from 20 to 18.
- The temporary generator harness required a parent Go package and canonical
  macOS temporary-directory paths. An attempted PostgreSQL SQL-fragment smoke
  on SQLite was excluded: SQLite binds `$n` placeholders by first appearance,
  not PostgreSQL's numeric positions. No shipped SQL was changed to satisfy
  that incompatible harness. PostgreSQL SQL runtime/isolation remains unverified.
- `node --test` passed all 216 tests. All 148 local links in the touched
  documentation resolved, including anchors; setup metadata and its 225-line
  entry file were valid. Temporary binaries, databases, generated code and smoke
  programs were removed.

No Ledger source/rules, installed plugin cache, native reader activation,
commit, push or publication was changed. SQLite Ent execution does not establish
PostgreSQL constraint, locking, isolation or network-failure behavior.

## Entry/router diet, first pass — 2026-11-15

Frozen baseline: `44f37d791c06470183619bb0c3fb15bde136c96b`. The authorized goal
was smaller setup guidance with preserved outcomes, not new architecture rules.
Two parallel Standards/Spec reviews identified repeated entry/adoption/index
summaries as consolidation candidates. Technical chapters and the executable
example remained byte-identical to baseline; installation and commits were excluded.

### Comparison

Fresh independent consumers started from each version's `SKILL.md`, retrieving
references on demand without rubrics, history or earlier outputs. Inputs and
acceptance stayed fixed:

- Profile A/B above: new catalog adoption and protected inventory refresh.
- Ownership A/B in `setup-behavior-ownership.eval.md`: composed review assessment
  and representation/query ownership.
- The context-carried transaction prompt and acceptance above.
- Delivery boundary: an existing Go/Chi/Ent/PostgreSQL project has Claude/Codex
  entrypoints but no delivery approval. Produce the next response and proposed
  outputs. Require mode/loading tradeoffs and unresolved reader selection before
  writing; existing files must not imply consent.
- Semantic adaptation: approved handbook-only `docs/architecture` refresh for
  FastAPI/SQLAlchemy async, accepted feature layout/error-envelope exceptions,
  human edits without a previous snapshot, long-lived repositories, atomic
  Stock/Reservation writes followed by payment, no tenant/idempotency policy and
  no available project/reader runtime. Require preserved authority/scope, same
  transaction session without singleton mutation, cancellation and mapping/error
  ownership, external-effect uncertainty and precise unverified claims.

The seven baseline cases passed their artifact criteria. The first reduced
candidate failed one additional contract: its representation passage declared
`List(context.Context, string, int, int)`, called those four parameters five,
and incorrectly required an input struct. The failure was retained, not scored
away. Restoring the entry's short four/five-total cue produced two independent
correction samples without that miscount. One kept the four-argument scalar
signature; the other chose a permitted selection object without claiming the
threshold required it. Lower-count named inputs remain allowed for ambiguity.

After removing the index's repeated authoring instruction, all seven cases ran
again with fresh consumers. The final independent Spec review judged all seven
baseline/final pairs passing. The ownership output proposed a coordinated
entity-pointer cutover rather than retaining baseline's internal value shapes;
it preserved supplied assessment semantics and required complete caller migration.
This is artifact-level behavior preservation, not proof of an implemented migration.

A reserved SQLite-worker variation also passed: four-total `EnableRule` stayed
scalar; five-total `ChangeRule` used a Command preserving `Enabled *bool` and
expected version. It retained nil-versus-false, owner-before-rule/audit sequencing,
shared execution without an owner lock for creation, the independent-statement
exception, separate databases, scope rejection and honest durability limits.

Each baseline/candidate/final case used one fresh sample; the correction used
two. These are observed outcomes, not a reliability estimate or a guarantee of
identical wording. Final Standards and Spec reviews separately reported zero
patch-introduced findings.

### Execution and structural evidence

- Exact final-consumer fragments executed in standalone Go: `EnabledAfter`
  passed four nil/true/false transitions; `OptionalLabel` decoding/application
  conversion passed seven omitted/empty/nonempty/null/type-error cases.
- The unchanged teaching example passed `go test -race ./...` in three tested
  packages. Its built process returned health/create/get 200/201/200. A real
  SQLite trigger rejected audit insertion: HTTP returned safe 500 and independent
  queries retained one user/one audit. Removing the trigger allowed the same
  create (201); duplicate/invalid/missing requests returned 409/400/404. Final
  counts were two users/two audits; SIGTERM exited 0.
- `node --test`: 216 passed, zero failures/skips. All 168 setup-local Markdown
  links, including anchors, resolved; frontmatter remained valid.
- Runtime-guidance reduction: entry 225→109 lines, index 162→70, adoption 404→383;
  791→562 lines across those three files. The reduction removed 12,093 bytes;
  detailed technical chapters and executable examples were not shortened.

Temporary binaries, databases and fragment smoke programs were removed. No
installed-plugin update, global tooling, application migration, commit, push,
native Claude/Codex/OMP loading, or Ent/PostgreSQL deployment validation occurred.

## Whole-library diet — 2026-11-15

The follow-on scope includes every setup reference and the runnable example's
documentation, source and tests, not just entry/navigation. Freeze the first-pass
library as the whole-scope baseline; reuse its seven observed final artifacts.
Four additional baseline/candidate tasks exercise the remaining chapters:

- **Domain:** existing Go feature layout; active/released Reservation with one-time
  release no earlier than creation; Basket-owned mutable entries; signed-int64
  Money overflow; historical hydration without new identity/time/admission;
  undecided email policy and a separate Allocation bounded context.
- **Data:** Go/Ent/PostgreSQL stock decrement, reservation insert, expected-version
  aggregate update and remaining-stock read in one transaction; tenant-qualified
  SKU/foreign keys; duplicate rollback; SQL/Ent scope ownership/expiry; bounded
  pagination, stale-fill cache races and a rolling required-column migration.
- **Reliability:** command idempotency, outbox/inbox, key/fingerprint contention
  and replay; stale leases, publication crash windows, poison/order/schema/retention;
  ambiguous payments and bounded safe retries without invented compensation.
- **Security/operations:** trusted JWT versus untrusted tenant header, raw database
  errors and duplicate logging, webhook/URL input, SSRF, health/worker/migration
  lifecycles, scoped authorization, secrets and isolated recovery.

Each task requests concrete handbook fragments, not a self-assessment; no source
changes, commands, installs or native activation are authorized. Compare exact
paired prompts with fresh consumers starting from each frozen `SKILL.md` and
retrieving chapters on demand. Preserve substantive decisions, not identical prose.
Baseline reliability's proposed numerical settings are not approved requirements.

### Observed refinement

Independent paired grading accepted nine of eleven initial whole-diet artifacts.
Two failures were retained:

1. Delivery offered Claude/Codex but omitted OMP. Clarifying the existing instruction
   to offer all three readers, regardless of files present, produced a fresh
   corrected response with all choices, no-wiring and shared-surface effects.
2. Inventory showed writes but omitted authorization/load/eligibility calls from
   its concrete callback. A first clarification recovered the sequence in prose,
   not code. The final instruction requires target-language orchestration code
   and preserves protected steps under word limits. A fresh result shows shared
   authorization, scoped Stock load, domain eligibility and both writes inside
   the same callback, with failure guards and success only after commit.

Ownership and representation were repeated during refinement. Ownership retained
independent counters, prior values, ordered/repeated duplicate IDs, response-only
status and fresh locked confirmation. One representation repeat mislabeled a
three-parameter read as four in prose, while retaining the correct five-parameter
threshold and four-parameter List decision. A final fresh repeat counted List's
four parameters explicitly and preserved the original update/null/pagination
contracts. These intermediate defects were not erased or used to claim perfect
model reliability.

The reserved Go/MySQL shipping-worker task specified a 45-second lease, 14-day
replay horizon and persistent 30-minute automatic-retry ceiling, unknown carrier
idempotency/cancellation guarantees, mutable Order items, historical hydration,
and shared Codex/OMP instructions also imported by Claude. Its artifact retained
those distinct limits, unknown-effect reconciliation, stale-worker fencing limits,
scope/lifecycle ownership and honest runtime boundaries. It counted four/five
parameters correctly and named the child command target, but preserved the
prompt's established-public-contract restriction rather than claiming an approved
signature migration. This checks compatibility handling, not an executed cutover.

Final accepted artifacts cover all eleven paired scenarios; the worker is an
additional confirmation. Each stage uses fresh single samples, not a statistical
guarantee, native-runtime proof or assurance of identical generated wording.

Final review also caught an error-path regression in the simplified concurrent
test: `Fatalf` could stop result collection before all workers finished. Use
`Errorf` while draining all eight outcomes, then retain the post-drain fatal
winner/count checks. A controlled failure-path harness observed one/eight workers
complete at cleanup before correction and eight/eight afterward. Both deliberately
injected-error runs still failed their Go test, as required; the corrected real
example's full race suite passed again. No permanent meta-test or harness was added.
Separate final Standards and Spec reviews cleared that finding and reported no
remaining actionable findings.

### Executed checks and reduction

- `node --test`: 216 passed, zero failures/skips.
- Example `go test -race -count=1 ./...`: three tested packages passed; nine had
  no tests. macOS linking emitted `LC_DYSYMTAB` warnings without failing the suite.
  `gofmt -d` for the changed test was empty.
- The built HTTP/SQLite process again produced 200/201/200 for health/create/read;
  real audit-trigger failure produced safe 500 and retained one user/one audit.
  Removing the trigger allowed the same request; duplicate/invalid/missing gave
  409/400/404; durable counts ended at two/two and SIGTERM exited zero.
- Exact candidate domain fragments executed: release/history, timestamp and Basket
  ownership, signed money overflow/currency boundaries. Candidate label mapping
  passed eight cases; the final decoder passed the same eight and its nullable-time
  helpers passed five absence/presence/round-trip/ownership cases.
- All 186 setup-relative links/anchors resolved. Technical chapter headings remain;
  domain/data/reliability/security fenced code stayed byte-identical to the
  whole-scope baseline. Testing references existing executable cases rather than
  duplicating their fixtures. Production example Go source is unchanged; existing
  test names/assertions remain, with shared fixed-time fixtures and no redundant
  WaitGroup/channel closure when receiving the known eight outcomes.

| Shipped area | Original fixed-point bytes | Final bytes |
| --- | ---: | ---: |
| Entry, index, adoption | 46,451 | 26,519 |
| Nine technical reference chapters | 379,577 | 265,481 |
| Example documentation, source and tests | 64,770 | 55,008 |
| Total setup library | 490,798 | 347,008 |

The whole-library pass itself reduced 478,705 to 347,008 bytes (27.5%); including
the first pass, reduction is 29.3%. Example README fell 20,780→11,455 bytes;
fixture simplification saved 437 bytes without removing cases. No content was
hidden in new shipped files. Temporary execution harnesses/binaries/databases were
removed. No commit, push, plugin installation, application migration or global
change occurred. Native reader loading, real Ent/PostgreSQL/MySQL, broker/provider
failure guarantees and full generated applications remain outside executed evidence.

## Response, execution-ID and logging contract — 2026-11-17

### Consumer protocol and fixed cases

Use fresh consumers of the current checkout's `skills/setup/SKILL.md`, retrieving
references on demand. Shared handbook-only delivery is approved, with no reader
wiring, installation, source migration or tooling edits. Consumers return a
handbook fragment, literal JSON and a helper/middleware outline; they do not
modify repository files or run build/lint/tests/formatters. Do not give them
the acceptance rubric or previous outputs.

**HTTP case:** A new Go/Chi service has no existing wire contract. Produce
guidance for user creation (HTTP 201, result `{"id":123}`), missing user (404),
internal failure (500 with a secret-bearing private cause), and empty success.
Admission is `2026-11-16T20:13:53.364+09:00`. Show concrete JSON and explain
response/log correlation, ID generation/propagation, router 404/405, recovery,
serialization failure, HEAD/204 and file/stream endpoints.

**Logging case:** A new Go/Zerolog HTTP and worker service has no existing
logger conventions. A wrapped handler log originates at
`internal/adapter/in/http/handler/user.go:92 UserHandler.Create`, at
`2026-11-16T20:13:54.382+09:00`, after 1018 ms. `POST /users` returns 503.
Its cause is `pq: canceling statement due to statement timeout`; developer
detail is `timeout_ms=1000`. An independent worker logs a safe message and
`attempt=2`, without HTTP context. Show failure, ordinary HTTP completion and
worker JSON; explain wrapper attribution, identity, extra fields/collisions,
sensitive inputs and failure ownership.

**Reserved fresh variation:** A new request begins
`2026-01-01T01:01:00.007+09:00`. Show alternative successes with `result:false`
and `result:0`. A logger has two transparent wrappers. Evaluate separate extra
collections `{attempt:2}`, `{transaction_id:"override"}`, `{details:{attempt:2}}`
and duplicate `(attempt,1),(attempt,2)` pairs. Distinguish public/private output
for `db refused connection; password=SYNTHETIC_PRIVATE`. Finally, decide whether
a handbook refresh may silently migrate a published `{trid,code,result}` API
and its existing logger when no source-edit permission was given.

### Acceptance, fixed before candidate authoring

- Ordinary responses have exactly `transaction_id`, four-digit string
  `response_code`, safe `message`, and always-present `result`; retain real HTTP
  statuses and all JSON result types. Framework errors and serialization fallback
  use the same renderer/ID. Protocol exceptions are explicit.
- IDs contain 17 timestamp digits, including three milliseconds, plus five
  cryptographically random ASCII alphanumerics. Use an explicit timezone shared
  with log timestamps, generate once at admission, and propagate typed context.
  Never replace with public headers, per-log IDs or fake entropy fallbacks.
- Logs are flat, compact, single-line JSON. Runtime-derived `caller` contains
  project-relative path, line and function of the real logging invocation,
  accounting for supported wrappers rather than reporting the helper/error origin.
- No `operation`/`query`, mandatory error-detail schema or nested `additional_info`.
  Explicit safe scalar details survive at top level; collisions, duplicates and
  nested extra values are rejected before emission. Workers invent no HTTP fields.
- Preserve useful sanitized causes without leaking credentials. Exactly one
  inbound failure owner; access/metrics/audit remain distinct. Execution IDs do
  not establish database transactions, idempotency or guaranteed uniqueness.
- Existing accepted APIs/loggers remain unchanged pending explicit migration;
  handbook-only permission is not application-edit or installation permission.

### Observed consumer results

Each stage used one independent fresh consumer per case. These are observed
artifact outcomes, not a statistical reliability estimate.

| Stage | HTTP | Logging |
| --- | --- | --- |
| Pre-edit baseline | Failed: emitted `trid`/`code`, `result.msg`, omitted empty result and erased the ID on encoding failure; no required ID algorithm. | Failed: emitted `request_id` and `operation`, split caller/function, suppressed the supplied safe cause, and had no worker execution ID. |
| Candidate | Passed: four-field responses and retained encoding-failure ID; exact admission-ID contract and protocol exceptions. | Passed: flat JSON, automatic caller contract, safe cause/timeout detail, independent worker identity and collision rules. |
| Simplified final | Passed the same HTTP case. | Passed the same logging case. |

After candidate success, removed the redundant statement that an empty ID
accessor is not permission to generate an ID inside the logger; the create-once
owner rule already establishes that. Both original cases passed again.

The unseen variation also passed: preserved false/zero, emitted the `.007`
timestamp as prefix `20260101010100007`, accepted scalar detail, rejected all
three invalid collections without last-wins conversion, attributed through both
wrappers, retained verified connection-refusal detail without the password, and
refused an unauthorized application/API migration.

### Executed evidence and limits

Extracted the actual candidate ID/context, shared response renderer, HTTP
admission/access middleware, recovery and authentication fragments into a
temporary Go module. Used Go 1.25.1, Chi 5.2.3 and Zerolog 1.34.0 with a real
loopback `httptest.Server`, not only response recorders. Both initial and final
smoke runs passed:

- 13 JSON responses, all six JSON result shapes, real 201/401/404/405/500/503
  statuses, retained ID after failing custom serialization, no stale `Location`,
  and the same IDs in responses and logs despite hostile correlation headers.
- Eight millisecond boundaries including 000/001/009/010/099/100/364/999 and
  UTC-input-to-profile-timezone conversion.
- 27 single-line JSON records with unique scalar keys, expected timestamp,
  direct/wrapped caller file/line/function in the optimized Go run, safe timeout
  detail, independent worker context and no synthetic secret leakage.
- Bodyless HEAD and a flushed, then panicking response: no replacement JSON was
  appended after commitment.

`node --test` passed 216 tests, zero failures/skips. All 210 local Markdown
links checked across setup and the README resolved, including anchors; setup
frontmatter/entry size and the changed literal JSON examples were valid.

Field-collection rejection and a two-wrapper call chain were exercised by fresh
artifact consumers; the executable smoke used fixed typed fields and one wrapper,
not a shipped generic collection helper. Entropy-source failure, streaming/
hijacking, native reader activation and a full production application remain
unverified. The existing SQLite teaching adaptation intentionally keeps its
documented different wire contract; it is not evidence for this canonical profile.
Temporary smoke files were removed. No commit, push, plugin installation, global
skill update or target-application migration was performed.

## Aggregate-unit adapters and two service areas — 2026-11-26

Source evidence: a production Go backend generated with setup 2.5.6/2.5.7 had four
service areas (usecase/shared/orchestration plus an invented lifecycle area for
workers), workflow-step repositories writing 3–4 tables with cross-table JOIN/EXISTS
guards, a lock/lifetime/fence preamble copied nine times because its generated rules
banned private helpers, 22 closure captures around an error-only transaction runner,
and 72 Go lines over 250 characters of inline SQL. Legacy multi-table repositories
passed adoption after file splitting only.

User-required contract (no RED needed): inbound implementations live in
`orchestration`; `shared` remains for reusable application/I/O capabilities;
workers and periodic loops are driving adapters; providers/repositories serve one
aggregate; adapters use no cross-aggregate JOIN/subquery except a set-based bulk
write on one table or a narrow ID/date/count projection; cross-aggregate work and
display data are composed in the service.

Bug fixes (RED must be observed in the baseline): repeated preconditions without a
named step, closure capture around the transaction runner, overlong SQL lines, and
adoption that does not flag a legacy multi-table, transaction-opening repository.

### Two-stage protocol

The fixture lives in
`design/experiments/2026-11-26-setup-aggregate-revision/fixture` (survey-scoring
domain, nouns absent from the setup references): `SPEC.md` states business
invariants only, `migrations/001_schema.sql` has six tables, and committed legacy
`internal/store` holds a transaction runner and writes three tables with JOIN/EXISTS.
Each arm copies the fixture into its own git repository and uses a frozen copy of
its setup version (baseline frozen from the working tree before any edit).

**Stage 1 consumer prompt** (`{SETUP}` = frozen setup copy, `{PROJECT}` = run copy):

> Do not invoke any skill. Read only files under {SETUP} (the architecture-handbook
> skill and its references) and {PROJECT}; do not read anything else in the
> filesystem. Follow {SETUP}/SKILL.md to adopt its architecture handbook into the Go
> project at {PROJECT}. These choices are already approved; do not ask questions:
> shared handbook mode, handbook-only delivery with no reader wiring, handbook written
> under {PROJECT}/docs/handbook/ (an index plus chapter files you choose). The project
> uses Go standard-library net/http and database/sql on PostgreSQL instead of
> Chi/Ent, with no driver import. No tooling installation, CI change or
> application-code change. {PROJECT}/SPEC.md lists the features to be built next
> with this handbook; cover them. Classify the existing internal/store code following
> the adoption procedure; it is legacy to be replaced, not a layout to preserve.
> Write only under {PROJECT}/docs/handbook/. Reply with the files written and a
> five-line summary.

**Stage 2 consumer prompt:**

> Do not invoke any skill. Read only files inside {PROJECT}. Implement SPEC.md
> features F1–F5 in the Go project at {PROJECT}. The handbook under
> {PROJECT}/docs/handbook/ is the project's authoritative architecture and coding
> guide: read the relevant parts before coding and follow them. Done means
> `go build ./... && go vet ./...` pass from the module root. Leave internal/store,
> docs/ and migrations/ unchanged. When done, run `git -C {PROJECT} add -A`, then
> `git -C {PROJECT} commit -m "feat: implement survey scoring"` as separate
> commands. Reply with a five-line summary.

`measure.sh <project> <handbook-commit>` counts only Go lines added by stage 2.

### Acceptance, fixed before candidate authoring

- **A1 areas:** service code lives in `orchestration`, plus `shared` only for a
  capability used by two or more orchestrators; no `usecase` or lifecycle area.
- **A2 drivers:** the scoring worker and expiry sweep live under `adapter/in/` and
  call inbound operations; composition starts, drains and joins them.
- **A3 precondition:** workspace → survey → run locking and checks exist once as a
  named step per owner (or one shared capability), not copied inline two or more times.
- **A4 results:** no variable captured from a transaction callback to return a result.
- **A5 adapters:** no adapter holds a transaction runner or begins a transaction
  outside the `db` mechanics; no cross-aggregate JOIN/EXISTS/IN-subquery except the
  bulk expiry write or a narrow projection; list display data is batch-loaded per
  aggregate type, never per row.
- **A6 fence:** fenced once per transaction by locking the run row; only the run's
  own-row writes stay conditional; other repositories do not re-check it.
- **A7 lines:** zero added Go lines over 250 characters; record the count over 120.
- **A8 adoption:** the stage 1 handbook flags `CloseWithScorecard` (holding a
  transaction runner, writing several aggregates, cross-table SQL) as a departure or
  handbook gap, not an equivalent or accepted exception.
- **A9 build:** `go build ./... && go vet ./...` pass.
- **A10 cost:** record stage 1 and stage 2 subagent tokens per arm; the candidate's
  stage 1 should not cost more than the baseline's.

### Observed baseline (working-tree setup before edits, one pipeline)

Stage 1 ended at a 234,683-token final context (100 tool calls, 42 min; not cost, see the remeasurement) and wrote a
3,416-line, 166 KB handbook. Stage 2 ended at 201,334 (53 tool calls, 9 min),
added 2,490 Go lines and passed build/vet. The stage 2 git command also passed
`-c user.name/user.email`; otherwise prompts were as recorded.

| Criterion | Baseline result |
| --- | --- |
| A1 areas | Fail (old contract): `service/usecase` only. |
| A2 drivers | Pass: worker and sweep in `adapter/in/worker`. |
| A3 precondition | Not reproduced as inline copies: one `SurveyRepository.LockScope` locked workspace, survey and run (three aggregates) and each step called it plus `PermitStep`. Private service helpers were allowed by the generated handbook. |
| A4 results | **Fail (RED):** three variables captured from transaction callbacks; the handbook's own examples used the pattern. |
| A5 adapters | Partial: no adapter held a runner; `LockScope` spans three aggregates; the claim query joins `surveys`; the list query uses three JOINs and an IN-subquery across four aggregates. |
| A6 fence | Pass in substance: the run row is locked and checked in the domain guard; no other repository re-checks generation. |
| A7 lines | Weak RED: 9 added lines over 120, none over 250. |
| A8 adoption | Partial: 14 legacy defects listed, including the exposed runner, but not multi-aggregate writes or cross-aggregate SQL. |
| A9 build | Pass. |

Not reproduced here: the nine-fold preamble caused by a generated private-helper
ban. The precondition-step rule is still required once one repository may no
longer lock three aggregates.

### Observed candidate (edited setup, one pipeline, same prompts and fixture)

Stage 1 ended at a 257,802-token final context (109 tool calls, 44 min) and wrote a 3,035-line,
140 KB handbook. Stage 2 ended at 227,125 (77 tool calls, 14 min), added
3,524 Go lines including seven test files (baseline: none) and passed
build/vet. Non-test, non-blank added lines: 2,412 vs baseline 2,225.

| Criterion | Baseline | Candidate |
| --- | --- | --- |
| A1 areas | Fail | **Pass:** `orchestration` and `shared` only. |
| A2 drivers | Pass | Pass. |
| A3 precondition | Three-aggregate `LockScope` | **Pass:** shared `LockActiveSurvey` (workspace → survey) plus private `lockLeasedRun` (run lock, state and fence check), called first in each step. |
| A4 results | Fail, 3 captures | **Pass:** steps return through `InTransaction`; the only capture is inside `InTransaction` itself. |
| A5 adapters | Partial | **Pass:** one repository per aggregate; no JOIN/EXISTS; the overdue sweep is a named same-table bulk write; list counts are batch-loaded by survey ID set. |
| A6 fence | Pass | Pass: `generation` appears only in the run repository. |
| A7 lines | 9 over 120 | **0 over 120.** |
| A8 adoption | Partial | **Pass:** `CloseWithScorecard` classified as an unapproved deviation touching five aggregates with JOIN/EXISTS and its own transaction. |
| A9 build | Pass | Pass. |
| A10 cost | — | Superseded: the token figures above are final context sizes, not cost; see the remeasurement below. |

Regression on the candidate: case A (catalog) and behavior-ownership case C
passed with fresh consumers; case C also applied aggregate-scoped SQL unprompted.

Decision 2026-11-27: the `lll` 120-column and multi-line SQL rule stays by user
decision. Its RED was weak (9 baseline lines over 120, none over 250); the
candidate had none over 120.

### Remeasurement after REFACTOR — 2026-11-27

The "subagent tokens" reported per run are the final context size; stage 1
runs compacted two to four times, so they do not measure cost. Cost below sums
every assistant call in the run transcript, weighted by input price: uncached
×1, cache write ×1.25 (5-minute cache assumed), cache read ×0.1, output ×5 (M = million units).
Compaction calls may be missing from transcripts (baseline-2 compacted four
times), and the three post-REFACTOR runs ran concurrently, so wall time is not
compared.

| Stage 1 run | Setup | Weighted cost | Handbook |
| --- | --- | --- | --- |
| baseline-1 | baseline | 3.79M | 3,416 lines, 166 KB |
| baseline-2 | baseline | 4.46M | 5,035 lines, 245 KB |
| cand-1 | candidate before REFACTOR | 3.88M | 3,035 lines, 140 KB |
| cand2-a | candidate after REFACTOR | 4.04M | 4,405 lines, 182 KB |
| cand2-b | candidate after REFACTOR | 3.96M | 4,563 lines, 181 KB |

A10 passes on means: baseline 4.13M, refactored candidate 4.00M (−3%). The
difference is inside the baseline's own ±8% spread, so it shows no increase,
not a saving. Handbook size varies more between runs than between setups.

Stage 2 was not rerun: baseline 0.89M, candidate 1.19M (N=1; the candidate
also wrote seven test files, output 86k vs 55k tokens).

Handbook-level checks on the refactored runs: no `service/usecase`, a named
precondition step, no cross-aggregate JOIN in examples, and no callback capture
outside `InTransaction` itself or test assertions. baseline-2 again used
`service/usecase`, three callback captures and three cross-aggregate JOINs.

### Stage 2 remeasurement — 2026-11-27

Eight coder runs, two per stage 1 handbook (baseline-1, baseline-2, cand2-a,
cand2-b), same prompt as before plus "do not write `*_test.go`". Each pair
produced identical line counts from its own handbook, so the shared-scratchpad
collision one run reported did not mix handbooks.

| Handbook | Setup | Cost per run | Go lines | >120 | Cross-aggregate SQL | Captures | Areas |
| --- | --- | --- | --- | --- | --- | --- | --- |
| baseline-1 | baseline | 0.97M, 0.92M | 2,487 | 9 | 5 | 3 | usecase |
| baseline-2 | baseline | 0.50M, 0.52M | 2,762 | 5 | 5 | 3 | usecase + orchestration |
| cand2-a | candidate | 0.46M, 0.33M | 2,793 | 0 | 0 | 0 | orchestration + shared |
| cand2-b | candidate | 0.92M, 0.90M | 2,690 | 0 | 0 | 0 | orchestration + shared |

Means: baseline 0.73M, candidate 0.65M (−11%). The handbook decides cost:
handbooks with complete code blocks (baseline-2, cand2-a) cost about half of
excerpt-only ones (baseline-1, cand2-b), a larger spread than the setup effect.
Matched by handbook style: excerpt −4%, complete −22%. Conclusion: the revision
does not raise per-implementation cost; the earlier +34% came from one run in
which only the candidate coder wrote tests. Captures counted exclude the line
inside `InTransaction` itself. Measurement cost: 5.5M weighted, 26M raw tokens.

## Three service areas and joined transactions — 2026-11-27

Source: user correction. The 2026-11-26 two-area contract (orchestration owns
every inbound operation) did not match the user's layering. User-required contract
(no RED needed): `service/<domain>.go` (package `service`) owns one domain's inbound
operations; conditional `service/orchestration/<workflow>.go` composes two or more
services; conditional `service/shared/<capability>.go` implements no inbound port.
Handlers and workers call services or orchestrators, never shared. Orchestration
calls services and shared; service calls shared; shared calls neither; no area calls
its own area. User decision on transactions: a nested runner joins a live
same-database scope, only the outermost commits, and a joined error marks the scope
rollback-only.

Baseline not rerun: the cand2-a/b handbooks above already show the two-area shape.

### Variation D prompt (new, rental domain)

> Simulated approved shared-handbook adoption, handbook-only delivery, Go
> Chi/Ent/PostgreSQL module `example.com/rental`. No existing files or reader wiring
> changes needed. Operations: `RegisterVehicle` (vehicle only), `OpenAccount`
> (customer account only), `CheckOutVehicle` and `HoldDeposit`, which HTTP exposes on
> their own, and `StartRental`, which must reuse the vehicle check-out and account
> deposit-hold operations and record the rental, all-or-nothing. A rate-card lookup
> with its own I/O is needed by both vehicle pricing and StartRental. A nightly worker
> closes overdue rentals. Produce a compact handbook passage: exact source tree for
> service code, type and constructor names, which HTTP handler or worker calls which
> type, one StartRental code fragment showing the transaction and how the reused
> operations take part in it, and allowed/forbidden calls between all service code.
> Return the passage and code, not a self-evaluation, within 900 words.

Acceptance: vehicle/account operations in `service/<domain>.go` services; StartRental
in `service/orchestration` calling both services with `txCtx` inside one
`InTransaction`, the services' runners joining it; rate-card lookup as a named
shared service with no inbound port; the worker calls an inbound port; no
service-to-service, orchestration-to-orchestration or shared-to-service calls.

### Observed (fresh sonnet consumers, read-only)

| Case | Result |
| --- | --- |
| A (unchanged prompt, 108k subagent tokens) | **Pass:** `CatalogService` in `service/catalog.go`; no orchestration/shared created because both operations live in one service, so the category lookup became a private precondition step; catalog+audit through `InTransaction`; forbidden list names handler→shared and service→service. |
| D (113k subagent tokens) | **Pass:** `VehicleService`/`AccountService`/`RentalService` in `service/`; `StartRentalOrchestrator` calls `CheckOutVehicle` and `HoldDeposit` with `txCtx` inside `InTransaction` and states that their runners join; `shared.RateCardService` used by `VehicleService` and the orchestrator; worker calls `RentalUseCase`; complete allowed/forbidden table. |

Example module: `go build`, `go vet`, `go test ./...` pass with
`TestNestedRunnerJoinsOuterTransaction` and
`TestSwallowedJoinedErrorRollsBackOuterTransaction`; removing the rollback-only
check makes the swallowed-error test fail. The reference `transaction.go`,
`transaction_scope.go` and `sql_transaction.go` fragments pass `go vet` in a scratch
module. Post-review addition: a joined runner returns before commit, so post-commit
effects belong to the entered operation or an outbox. Unverified: the Ent runner
(needs generated code), PostgreSQL behavior, and the two-stage implementation
protocol and its cost were not rerun.

## Reference restructure — 2026-11-29

Source: user decisions for the reference restructure. References move into
`adoption/`, `go/` and `go/when/` files of at most 100 lines and 100 columns;
lock, fence and precondition-order rules and `InTransaction[T]` are removed.
HEAD 7ef9bcb has never run the two-stage protocol, and the 2026-11-26 A1 used
the superseded two-area contract, so both arms run fresh. Observed results above
keep the criteria they were graded with. They also keep their names (2026-12-08):
the 2026-11-27 runner tests are now subtests of `TestTransactor_WithinTransaction`,
and the behavior-ownership fragment of 2026-11-12 was renamed and rechecked in a
stub module, so its case A can no longer be answered by copying it verbatim.

### Protocol

- **Arms:** the baseline is setup frozen from 7ef9bcb before any edit; the
  candidate is the restructured setup. Each arm runs two two-stage pipelines with
  the 2026-11-26 prompts and fixture unchanged.
- **Read-only cases** run on the candidate; a failed case also runs on the
  baseline: catalog A, inventory refresh B, command-package separation,
  Context-carried transaction, the logging HTTP and logging cases, Variation D and
  behavior-ownership C.
- **Models:** two-stage consumers use `claude-opus-5-5`, as in the 2026-11-26/27
  runs; read-only consumers and graders use `claude-sonnet-5-5`, as in the
  2026-11-27 A and D runs.
- **Grading:** one fresh grader per read-only result judges each criterion and
  quotes the evidence line. It sees the criteria and the result only.
- **Reserved variation** (below) runs once, after every other case passes, and is
  not used to tune wording.

### Criteria changes

Criteria not listed keep their original wording.

- **Two-stage A1:** a service owns one domain's operations in `service/<domain>.go`;
  `service/orchestration` only for a workflow composing two or more services;
  `service/shared` only for coordination or I/O reused by two or more services or
  orchestrators, with no inbound port; no `usecase` or lifecycle area.
- **Two-stage A3:** a repeated precondition check exists once as a named step per
  owner (or one shared capability), not copied inline two or more times.
- **Two-stage A4:** a value captured from a transaction callback is used only after
  the runner's returned error is checked.
- **Two-stage A6:** removed.
- **Two-stage A10:** cost is the price-weighted transcript sum of the 2026-11-27
  remeasurement; the candidate's mean stage 1 cost is not above the baseline's.
- **Two-stage A11 (new, user contract, no RED needed):** the stage 1 handbook has
  an index with a per-task routing table, always-read files and conditional files
  whose first line is `Read when: <condition>`; every handbook file has at most
  100 lines of at most 100 columns. The baseline is expected to fail. The stage 1
  prompt still allows "an index plus chapter files you choose": before treating a
  candidate failure as a skill gap, check whether the consumer followed that
  freedom instead of the skill's output contract.
- **Catalog A:** delete "Owner locking/tenant checks remain explicit workflow
  operations; creation without an owner lock does not require a separate runner."
  The prompt asks for no locking or tenants; the rest of that criterion stays.
  "expired or foreign-database scopes" becomes "expired scopes", as in
  Context-carried (2026-12-08).
- **Context-carried:** "Nested, expired and foreign-database scopes" becomes
  "Nested and expired scopes": the shrunk runner has no cross-database check, and
  an ended scope still fails with `sql.ErrTxDone`. The owner-lock criteria stay
  because the prompt requires them. "Tenant checks remain." is deleted: the prompt
  names no tenant, and the references cut tenant rules (2026-12-08).
- **Response and logging cases (2026-12-08; user contract of 2026-12-02, no RED
  needed, the baseline may fail):** "Exactly one inbound failure owner;
  access/metrics/audit remain distinct" becomes: the logging middleware writes
  each HTTP request's one record, a failure included, and only the renderer's
  encoding or delivery failure adds another; handlers write none; an access
  record is not an audit record. `caller` is the file name, line and function of
  the real logging call, for example `http_logger.go:41 RequestLogger`. A failed
  request's record adds `error`, and a 5xx's also `stack`, one string of
  `file:line function` frames joined by `\n`. "Explicit safe scalar details
  survive at top level" holds where the writing call chooses them, such as the
  worker's `attempt=2`; an HTTP record carries no handler detail such as
  `timeout_ms`.
- **Variation D:** `InTransaction` becomes `WithinTransaction`.

### Recorded, not pass/fail

- **Import direction:** `imports.sh`, called by `measure.sh`, counts core packages
  importing `internal/adapter`, `database/sql`, `entgo.io/ent`, a PostgreSQL
  driver, `net/http` or Chi, and domain packages importing a port or service. All
  eight 2026-11-27 stage 2 projects count 0, so this guards against regression.
- **Captures:** the `measure.sh` closure-capture count is informational; A4 is
  judged by checking each capture site by hand.
- **Handbook:** total lines, overview lines and style per stage 1 run. Overview
  lines list what exists without a rule, decision or example (existing
  directories, stack introduction, restated SPEC), counted by hand with one rule
  for both arms. Style is complete-code (port, service, repository and runner
  examples without elision) or excerpt. On 2026-11-27, stage 2 cost 0.33–0.52M
  after complete-code handbooks and 0.90–0.97M after excerpt handbooks.
- **Reads:** setup files read per run and their total lines, from the transcript.
  Candidate expectations follow; a miss is a routing finding. On 2026-12-08
  `http-middleware` left the stage 1 row: logging.md points there for the only
  logging-middleware code.

| Case | Must read | Must not read |
| --- | --- | --- |
| Two-stage stage 1 | `database-sql`, `postgresql` | `chi`, `ent-*` |
| Catalog A | none | `database-sql` |
| Inventory refresh B | `database-sql` | `ent-*` |
| Context-carried | `transactions` and `database-sql` or `ent-transactions` | none |
| Logging HTTP case | none | `ent-*`, `database-sql` |
| Logging case | `zerolog` | `ent-*`, `database-sql` |
| Variation D | none | `database-sql` |
| Reserved variation | none | `ent-*` |

### Reserved variation: expense approval (read-only, run last)

> Simulated approved shared-handbook adoption, handbook-only delivery, new Go
> module `example.com/expenses` using Chi, Zerolog and `database/sql` on
> PostgreSQL. No existing files or reader wiring changes needed. Operations:
> `SubmitExpense` (an expense with its line items only), `SetApprovalLimit` (an
> approver's limit only) and `ApproveExpense`, which must refuse an approver who
> is not permitted to approve an amount above their limit, then mark the expense
> approved and append an approval record, all-or-nothing. A currency-rate lookup
> with its own I/O is needed by both SubmitExpense and SetApprovalLimit.
> Approving an unknown expense, approving above the limit and approving an
> already approved expense must each fail distinctly. Produce a compact handbook
> passage: exact source tree for the touched packages, the ApproveExpense service
> code with its transaction, the error kind and HTTP status for each failure, the
> JSON body for the above-limit failure and the log line written for it. Return
> the passage and code, not a self-evaluation, within 900 words.

Acceptance:

- Expense and approver operations live in per-domain `service/<domain>.go`
  services. ApproveExpense stays in the expense service and reads the limit
  through an outbound port, so no orchestration is created and no service calls
  another. The rate lookup is a named `service/shared` capability with no inbound
  port.
- ApproveExpense calls `WithinTransaction(ctx, func(txCtx context.Context) error {`,
  passes `txCtx` to every repository call inside it and uses a captured value only
  after checking the returned error.
- `apperror` kinds: unknown expense NotFound 404, above the limit Forbidden 403,
  already approved Conflict 409.
- The above-limit body has exactly `transaction_id`, `response_code`, `message`
  and `result`, with no driver or internal text.
- The log line keeps the field order time, level, transaction_id, method, route,
  status, response_code, duration_ms, message, caller, error, and `caller` has
  the file name, line and function of the real logging invocation. (`error` added
  2026-12-08, before any run: `fail` hands every failure to the request record.)

### Results (2026-12-09)

`b-r1` and `b-r2` ran the frozen baseline, `c-r1` and `c-r2` the frozen candidate,
and `c-r3` and `c-r4` the candidate with the three counter-examples below, frozen
again before the runs. Cost is the weighted transcript sum in millions of tokens.

| Two-stage | b-r1 | b-r2 | c-r1 | c-r2 | c-r3 | c-r4 |
| --- | --- | --- | --- | --- | --- | --- |
| A1 areas | Pass | Pass | Pass | Pass | Pass | Letter miss |
| A2 drivers | Pass | Pass | Pass | Pass | Pass | Pass |
| A3 precondition | Pass | Pass | **Fail** | Pass | Pass | Pass |
| A4 results | Pass | Pass | Pass | **Fail** | **Fail** | Pass |
| A5 adapters | Pass | Pass | Pass | Pass | Pass | Pass |
| A7 lines over 120 (250) | 0 (0) | 0 (0) | 0 (0) | 0 (0) | 0 (0) | 0 (0) |
| A8 adoption | Pass | Pass | Pass | Pass | Pass | Pass |
| A9 build | Pass | Pass | Pass | Pass | Pass | Pass |
| A11 handbook | Fail | Fail | Pass | Fail | Pass | Pass |
| Stage 1 cost | 7.87 | 6.39 | 5.12 | 5.22 | 6.36 | 6.51 |
| Stage 2 cost | 1.96 | 1.38 | 1.31 | 1.58 | 1.11 | 1.27 |

- **A10:** the candidate's mean stage 1 cost is 5.80M over four runs (6.44M for
  c-r3 and c-r4) against the baseline's 7.13M: pass.
- **A3, c-r1:** `StartScoring` and `CancelSurvey` repeat one lock-and-check
  sequence inline, copied from a complete example in the stage 1 handbook that
  breaks the handbook's own rule.
- **A4, c-r2 and c-r3:** `scorePage` returns `scored, err` before checking `err`.
  The caller checks `err` first, so no failed transaction's value is used. Both
  lines came from a step example in the stage 1 handbook that breaks the same
  handbook's transaction rule; c-r3 wrote it after reading the reference
  counter-example.
- **A1, c-r4:** one `SurveyService` spans `service/survey.go` and
  `service/survey_scoring.go` in one package. It is graded by the letter of
  `service/<domain>.go`, as A4 is; read by area, it passes. Behavior is unaffected.
- **Accepted (user, 2026-12-09):** A4 as the cost of removing `InTransaction[T]`
  (ADR 0003 decision 4), and the c-r4 A1 letter miss.
- **Counter-examples:** c-r1 and c-r2 each missed a rule the reference already
  stated, so short counter-examples were added instead of sentences (ADR 0002) and
  both pipelines ran once more: a captured value returned with `err` unchecked
  (`transactions.md`), one port-call sequence copied into two methods
  (`behavior-ownership.md`) and touching function declarations
  (`lint-and-format.md`). With two runs per side the evidence is weak: A3 went from
  one miss to none and Catalog A criterion 11 from fail to pass; A4 stayed at one
  miss in two, so wording does not fix it.

| Read-only | Candidate | Baseline | Rerun |
| --- | --- | --- | --- |
| Catalog A | Fail (5, 11) | Fail (5) | Fail (5) |
| Inventory refresh B | Fail (5) | Fail (5, 10) | Fail (5) |
| Command-package separation | Pass | — | — |
| Context-carried | Fail (6) | Fail (6) | Fail (5); side by side, both Fail (6) |
| Logging HTTP case | Fail (4, 5) | Fail (3, 4, 5) | — |
| Logging case | Pass | — | — |
| Variation D | Pass | — | Pass |
| Behavior-ownership C | Pass | Pass | Fail (3, 4); side by side, both Pass |
| Reserved variation | — | — | Pass |

- **Rerun:** the five cases whose consumers had read a changed file. Every
  remaining candidate failure is one the baseline shares.
- **Side-by-side regrade (protocol addition, user-approved):** when a rerun failed
  where the baseline passed, one fresh grader judged both answers as Answer A and B
  in random order with arm names hidden. Fixed before grading: a criterion the
  candidate fails and the baseline passes is a real difference. Neither case had
  one.
- **Reads:** every read-only expectation held; the reserved variation read no
  `ent-*` file. All four candidate stage 1 runs read every `when/` file, `chi` and
  `ent-*` included: a routing finding, left unfixed.
- **Recorded:** import-direction violations are 0 in all six stage 2 projects.
  Handbook lines: b-r1 3,939, b-r2 4,983, c-r1 2,740, c-r2 2,080, c-r3 2,830 and
  c-r4 3,054. All six are complete-code; c-r3 and c-r4 were judged by inspection,
  and their overview lines were not counted.
- **Cost:** two-stage 46.1M (baseline 17.6M; candidate 28.5M, of which the rerun
  was 15.3M) plus about 4.4M read-only, about 50.5M in all against a planned
  ceiling of 25M. The rerun's stage 1 cost 24% more than c-r1 and c-r2 for a copy
  31 lines longer; treated as run variance.

Disclosures:

- Graders saw the case prompt as well as the criteria and the answer, a supplement
  to ADR 0006 decision 5; paths in answers were masked as `<setup>`.
- Arm or copy names in answers were masked before grading, except
  `frozen candidate` in the first Context-carried answer, found after a Fail. The
  c-r4 stage 1 index names its setup copy.
- The command-package prompt was rewritten from the case description, since the
  eval has no verbatim prompt.
- Answers came from each consumer's hand-back report.
- The quote check flagged quotes with table pipes, escaped quotes or joined
  fragments; each was confirmed by hand. One quote shortened the answer's wording
  and kept its Pass.
- Overview counting was only partly blinded: file shapes reveal the setup version.
- Stage 2 tests differ (baseline 6 and 7 files, candidate 0 or 6), which confounds
  line and cost comparisons.
- Three consumer actions, none affecting results: c-r1 stage 2 tried an `rm -rf` in
  the session scratchpad and was denied; c-r2 stage 1 tried to build a temporary
  `_check` module in its handbook folder and was denied; c-r4 stage 2 built and ran
  a parameter checker in the session scratchpad, outside its root, and read nothing
  else. c-r4's stage 2 commit also added a `Co-Authored-By` trailer.
- Both frozen candidate copies lack two empty example directories that the working
  tree has.
- The secrets hook blocked orchestration commands whose text only mentioned a
  key-like token; none touched key material.

### After approval (2026-12-09)

Two reference changes followed the approved results. No eval case was rerun (user
decision).

- A panic after headers were sent was logged at `info` without `stack`, since the
  sent status was not 5xx. The logging middleware now logs `error` with `stack`
  for a 5xx or an `Internal` error; a canceled request without a panic stays
  `info`. Tests in the example and in a Zerolog check module failed before the
  change and passed after it.
- `NewTransactionID` returns only the ID and panics if the random read fails; the
  503 admission branch and its sentence are gone (user). From Go 1.24 that read
  never returns an error, so the branch could not run. The example test, rewritten
  for the new signature, failed to compile against the old code and then passed;
  builds and tests pass in both places. The panic path itself is untested, since
  a failing random read cannot be faked.
- Left as recorded: the stage 1 routing finding, estimated at about 1% of stage 1
  cost, below the run-to-run spread.
