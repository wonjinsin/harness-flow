# Behavior ownership

Each decision lives with the values whose meaning it defines, read models and collections included,
so service and orchestrator code reads top to bottom at one level of abstraction, without making
readers rebuild predicates, collection algorithms or conversions. This is ownership, not a length
limit: rich aggregates, private fields and a type per rule stay optional.

## Choose the owner by meaning

- Domain entity, value, collection or read model, or a cohesive pure domain function: eligibility,
  composed validation, transitions, business totals and canonical matching. Never HTTP or ORM
  types, port calls, clocks or transactions ([domain.md](domain.md)).
- Application command, query or result, or a cohesive application function: normalization,
  use-case input bounds and defaults, and page shaping, as `ListUsersQuery.Normalize` and
  `NewUserPage` in [ports.md](ports.md). Never HTTP parsing or a copied domain rule.
- Transport DTO, decoder or adapter-local mapper: wire syntax, field presence (omitted, null or set,
  as in a partial update), field allowlists and response formatting ([http-dto.md](http-dto.md)).
  Never business eligibility, port calls or use-case execution.
- Handwritten persistence mapper: stored nulls, restoring, write fields, already-loaded shapes and
  driver error classification. Never business decisions, lazy queries or generated-code edits.
- Service or orchestrator: authorization, loads, calls, saves, transaction scope, deadlines and
  external effects, plus a lone scalar bound such as a positive ID. Handlers and adapters keep their
  protocol and I/O branches. Never the work above rewritten inline.

Use a receiver method or a named pure function over supplied values. Never create a DTO or wrapper
only to hold a receiver, or edit generated models; change their mappers or generation inputs.

## Call the owner

A layer calls the owner of work below it instead of rewriting that work: a service calls domain
rules and query helpers such as `Normalize`, and providers and repositories call `dao` mappers and
classifiers instead of repeating conversions inline. This never moves a mapper used by one adapter
into `dao` ([responsibilities.md](responsibilities.md)).

Suppose a project adds `UpdateUser` and a rule that a verified email cannot change; neither is in
the example code. The service loads the user, calls `user.Update(name, email)`, then saves the whole
user with `userRepository.Update(ctx, user)` ([persistence.md](persistence.md#concurrent-updates)).
`CreateUser` and `UpdateUser` both need the email format rule, so both reach it through domain,
`NewUser` and `user.Update`. A copy of the parsing and lowercasing in the service drifts when the
rule changes, and the unique key then disagrees with lookups.

Wrong, as the repository decides whether a verified email may change, a business rule:

```go
if stored.EmailVerified && stored.Email != user.Email { // inside UserRepository.Update
    return apperror.Fail(apperror.Conflict, "email_locked", "Verified email cannot change")
}
```

The fault is the comparison, not the `apperror`: `user.Update` refuses a verified email before the
service saves. The repository still maps a recognized driver error, such as a `users_email_key`
violation, to `Conflict` ([errors.md](errors.md)).

## Write the service as a story

To place a behavior, trace a real service, handler and repository: actual code, its meaning, its
owner, the service call and a direct check, keeping current gaps apart from targets. Show the
resulting service as target-language code, not only prose or an owner list: each call names its
input, result and mutation, with its failure guard beside it, so a reader follows the flow without
opening helpers.

- Keep every load, authorization, domain check and save in its error and transaction order. Under a
  word limit, cut explanation, never a protected step.
- Name a repeated sequence of port calls as a private service method. Never a one-call forwarder,
  a vague `process` or `handle` helper, or one that hides a business decision.
- Calling domain checks one by one still misplaces ownership when the service composes their
  predicate, counts invalid rows or matches values; that composition belongs in domain, not in
  service helpers, repositories, DTOs or `pkg`.
- Adapters may branch while decoding or querying: no `if` or `for` ban, no line quota, and no
  Manager, Facade or interface for simple CRUD or direct mapping.

Wrong, as the transaction callbacks of `AddOrderLine` and `CancelOrder` both open with this same
sequence of port calls, so a step later added to one is missed by the other:

```go
order, err := s.orderProvider.FindByID(txCtx, cmd.OrderID)
if err != nil {
    return err
}
user, err := s.userProvider.FindByID(txCtx, order.UserID)
if err != nil {
    return err
}
```

## Verify at the owner and the boundary

- Test each owner directly, with no server or database: acceptance and rejection, and for
  collections empty input, existing totals and IDs, order and repeats.
- Transport cases cover field presence and allowlists; persistence mapper cases cover stored nulls
  and restoring. A pure check proves neither wire compatibility nor atomicity.
- Service and real-adapter cases cover denied, failed and scoped reads, cancellation, transactions,
  rollbacks, constraints and concurrency, never helper-call counts ([testing.md](testing.md)).

## Related files

- [behavior-example.md](behavior-example.md): a composed review rule moved into domain.
- [service.md](service.md): a service that reads as a story; [dependencies.md](dependencies.md):
  which area may call which.
- [responsibilities.md](responsibilities.md): owners by path.
