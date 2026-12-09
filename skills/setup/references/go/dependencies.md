# Dependencies and composition

## Import direction

Calls run handler, inbound port, service, outbound port, adapter, database; imports point inward:

```text
cmd/api ------------------> config, logger, adapters, service
HTTP router/handler ------> inbound port, command, DTOs, domain and result types as needed
worker -------------------> inbound port, command as needed
HTTP DTO mapper ----------> command, parent inbound result types, domain
service areas ------------> inbound and outbound ports, command, domain
inbound port -------------> command, domain, standard library
command ------------------> domain, standard library
outbound port ------------> domain, standard library
provider/repository ------> outbound port, domain, dao, driver or ORM; db mechanics as needed
dao ----------------------> domain, driver or ORM
db -----------------------> config, driver or ORM; never provider or repository
```

Any package may import `apperror`, which imports only the standard library. `internal/core` imports
no `internal/adapter`, `net/http`, Chi, Ent, `database/sql` or database driver. No inbound port
accepts an HTTP DTO; no outbound port returns an Ent entity or client, a SQL transaction or a query
builder. Domain imports neither port package: services depend on domain, not the reverse. `command`
imports neither parent `in` nor service, transport or ORM packages; parent `in` imports `command`,
never the reverse. Core owns small, consumer-driven ports that do not mirror concrete adapters.

The compiler rejects cycles, not every forbidden import, so inspect signatures and imports.
`internal/pkg` holds technical mechanics (constants, `apperror`, logger, `httpresponse`), never
business policy, SQL or DTO mapping, a generic `ExecuteUseCase(any)` or a validation bag. Core
imports no `pkg` package that reaches a framework or driver. Wrong, as core reaches the driver:

```go
import "example.com/app/internal/pkg/dbinfo" // in core; dbinfo imports pgx's pgconn
```

## Service areas and calls

- `service/<domain>.go` (package `service`) owns one domain's inbound operations: a concrete
  `UserService` with `NewUserService`, implementing `inport.UserUseCase`. No per-domain subpackages.
- `service/orchestration/<workflow>.go` only when an inbound operation composes two or more
  services: a named `<Workflow>Orchestrator` (`CheckoutOrchestrator`) with a constructor and its own
  inbound interface. An operation that calls one service stays in that service.
- `service/shared/<capability>.go` only for application coordination or I/O reused by two or more
  services or orchestrators: a named `<Capability>Service` with a constructor and no inbound port.
  Pure calculation, matching, eligibility, summaries and collection rules stay in domain.
- Calls point one way. Handlers and workers call a service or orchestrator through its inbound port,
  never shared. Orchestration calls services, shared, domain and outbound ports; a service calls
  shared, domain and outbound ports; shared calls only domain and outbound ports. No area calls its
  own area (service to service, orchestration to orchestration, shared to shared), including another
  inbound method of the same type, directly or through an interface, callback or forwarding facade.
  Imports follow the same direction. Move reusable pure behavior into domain and reusable
  application or I/O work into shared instead of chaining same-area operations.
- Every area reaches persistence and external I/O only through outbound ports, never adapters, `dao`
  or `db`. Callers hold services and shared capabilities through narrow interfaces they declare,
  wired by composition, never an orchestrator. No second forwarding service or DAO layer.

## Composition and lifecycle

`cmd/api/main.go` owns the concrete object graph and process lifecycle. Load typed config once,
validate it before serving and inject it; core never calls `os.Getenv`. Create logging and database
resources, then providers and repositories, shared capabilities, services, orchestrators, transports
and workers. Start workers after their dependencies; drain and join them before closing those
dependencies. Close each resource where it was opened. Constructors receive required dependencies
explicitly, never from globals, registries, DI containers or `context.Value`. Startup and bounded
shutdown contexts start here; a service or repository never swaps in `context.Background()`.

Build each shared service once from its providers and repositories and inject it into consumers:
compose `shared.NewPricingService(priceProvider, quoteRepository)` and call
`s.pricingService.Quote(txCtx, cmd)`, not `pricing.Quote(txCtx, provider, repository, cmd)`.
Operations receive context and business inputs, not dependency bundles. Long-lived instances may be
shared when concurrency-safe; request data and transaction handles never replace fields.

Inside a startup function with `startupCtx`, validated `cfg` and root `log` in scope:

```go
database, err := db.Open(startupCtx, cfg.Database)
if err != nil {
    return fmt.Errorf("open database: %w", err)
}
defer func() {
    if err := database.Close(); err != nil {
        log.Error().Err(err).Msg("close database")
    }
}()

userProvider := provider.NewUserProvider(database)
userRepository := repository.NewUserRepository(database)
auditRepository := repository.NewAuditRepository(database)
transactor := db.NewTransactor(database)
userService := service.NewUserService(userProvider, userRepository, auditRepository, transactor)
router := httpadapter.NewRouter(userService, log)
```

## Related files

- [source-tree.md](source-tree.md): where each package lives.
- [responsibilities.md](responsibilities.md): what each owner does and must not take.
- [naming-and-signatures.md](naming-and-signatures.md): command placement, ctx, constructor names.
- [transactions.md](transactions.md): who opens a transaction and how callers join it.
