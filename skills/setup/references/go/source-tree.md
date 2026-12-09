# Source tree

The default stack is Go, Chi, Ent, PostgreSQL and Zerolog unless the user or project chose another;
another stack is an explicit adaptation. Keep an existing database and compatible stack under its
real `persistence/<engine>/` name and module dependency versions; adoption authorizes no migration.

Core does not depend on delivery or storage frameworks. HTTP requests and storage rows are adapter
representations, so a CLI, worker or other store can replace them without rewriting domain rules.
This needs neither an interface per function nor a service per table.

## Canonical tree

This is an ownership map, not a folder checklist. Add `orchestration`, `shared` and `worker` only
for implemented behavior, never as empty forwarding scaffolds. Service areas are packages; their
domain, capability and workflow owners are files, not per-type subpackages. Tests normally sit
beside their owners; root `test/` holds integration fixtures.

```text
cmd/
  api/
    main.go                         # Process composition and lifecycle
  migrate/
    main.go                         # Existing migration entry point
internal/
  core/
    domain/
      user.go                       # User state, construction, domain rules
    port/
      in/
        user.go                     # UserUseCase, user queries and results
        command/
          user.go                   # CreateUserCommand and other user write inputs
      out/
        user.go                     # Read-only UserProvider; write-only UserRepository
    service/
      user.go                       # UserService implements inport.UserUseCase
      orchestration/
        <workflow>.go               # Conditional <Workflow>Orchestrator over two or more services
      shared/
        <capability>.go             # Conditional named <Capability>Service
  adapter/
    in/
      http/
        router.go                   # Routes and middleware registration
        handler/
          user.go                   # HTTP controller; invokes inbound port
          health.go                 # HTTP health endpoint
        dto/
          user.go                   # HTTP request/response representations
          user_mapper.go            # Request -> command; domain/result -> response
          response.go               # Endpoint-specific response DTOs, when needed
        middleware/
          http_logger.go            # Execution ID/context and access log
          recovery.go               # Safe JSON recovery before response commitment
          cors.go                   # Transport policy
      grpc/                         # Only when gRPC is an implemented transport
      worker/
        <job>.go                    # Background loop: schedule, then call an inbound port
    out/
      persistence/
        postgres/                   # Real engine name; adapt for an existing engine
          provider/
            user.go                 # Read-only queries; implements UserProvider
          repository/
            user.go                 # Writes; implements UserRepository
          db/
            client.go               # Pool/client lifecycle and generic tx mechanics
          dao/
            user_mapper.go          # Mapping shared by provider and repository
            user_error.go           # Driver error -> apperror classification
      ai/<vendor>/                  # e.g. claude/, jev/, only when used
      auth/<vendor>/                # e.g. supabase/
      storage/<vendor>/             # e.g. supabase/
      document/<format>/            # e.g. pdf/, xls/, xlsx/
  config/
    config.go                       # Environment/config loading and validation
  pkg/
    constants/                      # Genuinely shared constants, not all business policy
    apperror/                       # Application error type; standard library only
    logger/                         # Logging construction/context integration
    httpresponse/                   # Shared HTTP envelope renderer; transport-only
  mock/                             # Existing generated core-contract mocks
test/
  integration/                      # Database/transport integration tests and fixtures
  mocks/                            # Existing test-support location
```

Partition every inbound and outbound adapter by its concrete protocol, engine, vendor or format.
Even a single implementation sits under its real name; add no unused alternatives or redundant
`http/http` level. Keep handlers, DTOs, mappings and client details inside that implementation.
Common contracts stay implementation-neutral; a multi-format dispatcher may compose readers without
parent/child import cycles. `core/port` holds capability contracts, not vendor or format packages.

## Related files

- [dependencies.md](dependencies.md): import direction and service-area call rules.
- [responsibilities.md](responsibilities.md): what each owner does and must not take, file layout.
- [naming-and-signatures.md](naming-and-signatures.md): what belongs in `command` and parent `in`.
- [errors.md](errors.md): the `apperror` type and its HTTP mapping.
- [ent-repository.md](when/ent-repository.md), Ent only: schema and generated code under `dao/`.
