# Naming and signatures

Names follow [Google Go naming](https://google.github.io/styleguide/go/decisions.html#naming):
MixedCaps, initialisms in one case (`userID`, `httpStatus`), short receivers that stay the same on
every method and short lowercase package names. Use-case, service, orchestrator, provider and
repository type names are set in [ports.md](ports.md) and [dependencies.md](dependencies.md). A
project's accepted names stay; report conflicts with these rules.

## Names

- Operations say what they do: `CreateUser`, `ArchiveCategory`, `ConfirmImport`. No vague `common`,
  `util` or `helper` packages, `Process` or `Handle` operations, or `Manager`, `Facade` or alias
  types that only rename.
- Providers read with `FindByID` and `List`; repositories write with `Insert`, `Update` and
  `Delete`. A method does not repeat its owner's role, as `InsertRepository` would.
- Accessors take no `Get` prefix; `GetUser` is an inbound operation, not an accessor to rename.
- An inbound write input is `<Verb><Noun>Command` (`CreateUserCommand`) and an inbound selection
  input `<Verb><Noun>Query` (`ListUsersQuery`); a result gets a descriptive name (`UserPage`).
  Sentinel errors start with `Err` (`ErrTransactionRollbackOnly`) and error types end with `Error`
  (`apperror.Error`).
- Fields, parameters and composition variables keep the dependency role: `userProvider`,
  `userRepository`, `transactor`, `aiProvider`, never one `repo` for everything. Ports to external
  systems keep their roles, such as `AIProvider` or `PaymentProvider`.
- `Transactor` names a role; no `UnitOfWork` type or suffix is required
  ([transactions.md](transactions.md)).
- Constructors start with `New` and name what they build: `service.NewUserService`,
  `orchestration.NewCheckoutOrchestrator`, `shared.NewPricingService`. If a constructor takes a
  dependency struct, name it for its owner, as `CheckoutDependencies` for `NewCheckoutOrchestrator`,
  never a package-wide `Dependencies`.
- A command variable is `cmd`, so it never shadows the `command` package.

## Signatures

Inbound use cases and every outbound I/O function take `ctx context.Context` first and pass it down
to the driver or client call; `ctx` never goes inside an input struct, a field or a registry.

At application and outbound I/O boundaries (inbound port, shared service and outbound port methods),
count every parameter, including `ctx` and each name in a shared-type list, but not the receiver or
results. Four may stay scalar; five or more take a named input struct. A struct earlier is fine when
same-typed arguments are easy to swap. Outside these boundaries, lint still caps a declaration at
four ([lint-and-format.md](lint-and-format.md)).

- `GetUser(ctx, id)` counts two and needs no wrapper.
- `List(ctx context.Context, offset, limit int)` counts three, since `offset, limit int` is two.
- `ReserveStock(ctx, actorID, sku, quantity, requestID)` counts five, so its inbound port takes
  `ReserveStock(ctx, cmd)` with a `command.ReserveStockCommand`, and its repository the
  `*domain.Reservation` the service builds from `cmd`.

## Commands stop at the service layer

- An inbound port takes a command from `core/port/in/command` for a write or a query from
  `core/port/in` for a selection ([ports.md](ports.md)). Handlers and workers build it; it may
  travel between service areas but never into an outbound port. Each is a plain struct: no CQRS bus
  or generic parameter package.
- Outbound ports take only domain values and standard-library values such as IDs, never a command or
  query. The service turns a command into domain values through domain constructors:
  `UserRepository.Insert` takes the `*domain.User` that `domain.NewUser` built from `cmd`
  ([service.md](service.md)). A read selection that needs five or more parameters becomes a domain
  value too.

Wrong, as the command leaks past the service layer into an outbound port:

```go
type UserRepository interface {
    Insert(context.Context, command.CreateUserCommand) (*domain.User, error)
}
```

## Changing a contract

Moving a command changes only its package and references: every field, pointer and collection shape,
nil versus empty, false versus omitted, version, validation and behavior stays. Moving a command or
changing a port updates its implementations, mocks, mappers, callers and tests in the same change;
no alias, re-export or mixed read-write repository stays for compatibility.

## Related files

- [types.md](types.md): entity pointers and named collections.
- [lint-and-format.md](lint-and-format.md): `argument-limit` 4 flags five parameters.
