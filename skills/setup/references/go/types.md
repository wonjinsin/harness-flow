# Types

## Entities and values

A type is an entity when it has identity and a lifecycle, whatever its package or name. Entity
inputs, entity results and entity-valued fields are pointers in domain constructors, ports, services
and handwritten adapters. Methods that change an entity use pointer receivers; value calculations
need not.

Small immutable values such as `Money` or `Quantity`, commands, queries, result structs, summaries
and projections may stay values as single fields and parameters, as `CreateUserCommand`,
`ListUsersQuery` and `UserPage` do in [ports.md](ports.md). A collection of them is still a named
pointer slice.

## Collections

Every collection of a handwritten struct type, entity or value alike, is a named plural pointer
slice in every layer: domain types, commands, queries and results, DTOs, DAO and scan rows.
`domain.Users` is `[]*User` ([domain.md](domain.md)), `dto.UserResponses` is `[]*UserResponse`
([http-dto.md](http-dto.md)), and a page result holds the named collection, as `UserPage.Users`
does. Within a file, a type's constructors and methods sit directly below it, before the next type:
`User`, then `NewUser`, then `Users`.

Never a raw `[]domain.User` or `[]*domain.User`, a value slice `type Users []User`, a pointer
`*domain.Users`, a pointer to an interface or an alias with `=`. Slices of built-in or named scalar
types (`[]string`, `[]int64`, `[]MemberID`) and of generated or third-party element types stay as
they are.

## Nil and empty

- A collection holds no nil elements.
- A required lookup returns a non-nil entity or a `NotFound` apperror, as in
  [persistence.md](persistence.md), never `(nil, nil)`.
- An optional result, such as a next job that may not exist, says at its declaration that nil means
  none; an optional field says what nil means the same way. Never fabricate an empty entity instead.
- An empty collection is success. For a result, nil and empty mean the same and callers check `len`;
  an input where they differ, as in a partial update, says so where it is declared.
- The transport owns how an empty list renders: an existing API keeps its `[]` or `null`, and `make`
  gives `[]` in [http-dto.md](http-dto.md).

## Ownership

Pointers promise neither speed nor immutability. Each caller owns the instances it loaded: never
share a mutable graph across concurrent requests or leak aggregate state, and copy only at a real
ownership boundary. A shape change moves every field, constructor, mapper, port, caller and test in
one change, with no alias or shim
([naming-and-signatures.md](naming-and-signatures.md#changing-a-contract)).

## Related files

- [domain.md](domain.md): `User` and `Users`; [http-dto.md](http-dto.md): `UserResponses`.
- [errors.md](errors.md): the `NotFound` kind.
