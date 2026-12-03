# Responsibilities

## Owners

Each entry names an owner, what it decides and what must not move there. Service areas and their
call rules are in [dependencies.md](dependencies.md).

- `adapter/in/http/router.go`: routes, route groups and middleware order. Not SQL, domain
  transitions or use-case orchestration.
- `adapter/in/http/middleware/`: execution ID, access log, CORS and authentication extraction. Not
  creating users, committing transactions or deciding domain eligibility.
- `adapter/in/http/handler/user.go`: parse ID, body and query; choose HTTP status and headers. Not
  query builders, duplicated domain rules or environment loading.
- `adapter/in/http/dto/user.go`, `response.go`: JSON fields, compatibility envelope and transport
  validation. Not persistence constraints or use-case execution.
- `adapter/in/http/dto/user_mapper.go`: request to command, result to response. Not repository calls
  or business side effects.
- `adapter/in/worker/<job>.go`: schedules, outbox publishers and consumers that call an inbound
  port, with shutdown drain. Not business decisions, SQL or provider and repository calls.
- `core/port/in/user.go`: `UserUseCase` and HTTP-independent queries and results. Not command
  declarations, JSON tags, HTTP status or framework request and context types.
- `core/port/in/command/user.go`: inbound write intent as `*Command` structs. Not queries, results,
  interfaces, generic parameters or HTTP DTOs.
- `core/service/user.go` (`UserService`): operation order, clock reads, authorization and the atomic
  unit. Not HTTP, SQL or ORM code or inline business calculations.
- `core/domain/`: entity behavior, composed rules, business summaries and matching over values and
  collections. Not database clients, network calls or response envelopes.
- `core/port/out/user.go`: `UserProvider` reads and `UserRepository` writes, received separately by
  services. Not a mixed read-write repository, ORM predicates or vendor response types.
- `adapter/out/persistence/postgres/provider/` and `repository/`: one aggregate's reads and one
  aggregate's writes. Not cross-aggregate JOINs or subqueries, transactions or a `Transactor`, peer
  forwarding or business transitions.
- `postgres/repository/outbox.go`, when committed changes must emit events: the outbox record,
  written with `txCtx` in the business transaction. Not broker or HTTP calls inside it.
- Integration events: versioned contracts mapped from committed intent, exposing only permitted
  fields. Not whole domain or ORM objects.
- `postgres/dao/user_mapper.go`, `user_error.go`: shared row mapping and driver error
  classification. Not HTTP mapping, hidden association queries or a second forwarding DAO.
- `postgres/db/`: connection, pool, dialect, client options, transaction lifecycle and
  context-handle resolution. Not business SQL, domain mapping or imports of provider and repository.
- `adapter/out/<capability>/<vendor>/`, such as `ai/claude/`: one external system's calls and
  mapping. Not calls to another capability's adapter or port; service areas compose them.
- Reviewed migration files: columns, indexes, uniqueness and relationships. Not domain workflow.
- `internal/config/config.go`: parse and validate configuration. Not a hidden global repository.
- `cmd/api/main.go`: select implementations, build the graph, start and drain workers, shut down.
  Not request-specific decisions or schema changes on ordinary startup.

## Owner files

To add orders, add the matching domain file, inbound port and command, outbound port,
`service/order.go` with `OrderService`, and adapter files under the real implementation. Group
inbound operations by domain; more files may share that type and package, without universal facade,
manager or business layers.

Each provider or repository owner file holds, after its imports, its concrete struct, an assertion
such as `var _ outport.UserProvider = (*UserProvider)(nil)` and a constructor returning the concrete
pointer, then its methods. `provider/account.go` owns `AccountProvider` and `provider/category.go`
owns `CategoryProvider`; repository files own their write types the same way. Do not collect
unrelated structs or constructors in `types.go` or `dependencies.go`, or invent an embedded base to
share fields. Store only the dependencies each owner uses. A query helper used by several owner
files lives in a file named for its concern, such as `provider/scope.go`.

A handler and a controller are one transport responsibility (`UserController` here). Providers and
repositories are already adapters; DAO means conversion, schema and generated access, not another
forwarding service. A mapper used by one adapter stays beside it; mapping shared by provider and
repository goes in `dao/`, never in generated output or `db`.

## Data flow

```text
router -> handler (decode) -> DTO mapper -> command.CreateUserCommand
    -> UserService -> domain.NewUser -> WithinTransaction(UserRepository.Insert, audit record)
    -> persistence mapping -> database
    -> persistence mapping -> domain result -> DTO mapper -> safe HTTP response
```

Each mapper is an explicit field allowlist at its own boundary, not a reflection converter; clients
cannot set generated IDs or timestamps. The database enforces concurrent uniqueness, and the
classified `apperror` returns to the HTTP boundary.

## Authentication and authorization

- Router and middleware own public and protected route groups and authentication; trust forwarding
  headers only from configured proxies. Handlers and DTOs parse, map and render, not decide.
- Inbound ports carry explicit, trusted actor input. Services authorize the action on the target
  object for every caller, HTTP or worker. Domain owns business invariants, never JWT, HTTP or ORM
  types.
- Apply the trusted scope to reads and writes alike; a transaction is not authorization.
  `cmd/api/main.go` composes clients, pools and lifecycle, not authorization.

## Related files

- [source-tree.md](source-tree.md): where these owners sit.
- [behavior-ownership.md](behavior-ownership.md): which owner decides a compound behavior.
- [domain.md](domain.md): aggregates; [persistence.md](persistence.md): provider and repository
  rules.
- [ent-repository.md](when/ent-repository.md), Ent only: schema and generated code under `dao/`.
