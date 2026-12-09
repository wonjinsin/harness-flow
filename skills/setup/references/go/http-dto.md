# HTTP DTO

`internal/adapter/in/http/dto` holds the HTTP request and response shapes and their conversion; core
types carry no JSON tags ([domain.md](domain.md)). `user.go` imports `time`:

```go
package dto

type CreateUserRequest struct {
    Name  string `json:"name"`
    Email string `json:"email"`
}

type UserResponse struct {
    ID        int       `json:"id"`
    Name      string    `json:"name"`
    Email     string    `json:"email"`
    CreatedAt time.Time `json:"created_at"`
}

type UserResponses []*UserResponse

type UserListResponse struct {
    Users   UserResponses `json:"users"`
    Offset  int           `json:"offset"`
    Limit   int           `json:"limit"`
    HasMore bool          `json:"has_more"`
}
```

`user_mapper.go` converts in both directions and imports `domain`, `inport` and `command`:

```go
package dto

func (r CreateUserRequest) ToCommand() command.CreateUserCommand {
    return command.CreateUserCommand{Name: r.Name, Email: r.Email}
}

func ToUserResponse(u *domain.User) *UserResponse {
    return &UserResponse{ID: u.ID, Name: u.Name, Email: u.Email, CreatedAt: u.CreatedAt}
}

func ToUserListResponse(page inport.UserPage) UserListResponse {
    users := make(UserResponses, len(page.Users))
    for i, u := range page.Users {
        users[i] = ToUserResponse(u)
    }
    return UserListResponse{
        Users: users, Offset: page.Offset, Limit: page.Limit, HasMore: page.HasMore,
    }
}
```

- Each DTO is a field allowlist ([responsibilities.md](responsibilities.md)). A request DTO has no
  role or tenant field, since those come from the authenticated caller, never the body.
- A response DTO shows only the fields its endpoint may expose, never a whole domain or ORM object,
  so a field domain gains later, such as a password hash, stays hidden until a mapper adds it.
- `make` sizes the list, so an empty page renders `"users":[]`, never `null`. A successful page
  holds non-nil users; a nil one is a provider bug to fix, not a zero user to invent.
- Failures need no DTO: they render the envelope's `message` with `result: null`
  ([http-contract.md](http-contract.md)).
- **Needs project decision**: which fields each endpoint and caller may see, such as `Email`; a
  public or protected list may need a narrower DTO in `response.go`.

Wrong, as the request is the domain type, the response embeds it and the mapper calls a port:

```go
type CreateUserRequest = domain.User

type UserResponse struct{ *domain.User }

func ToCommand(r CreateUserRequest, repository outport.UserRepository) command.CreateUserCommand {
    repository.Insert(context.Background(), &r)
    return command.CreateUserCommand{Name: r.Name, Email: r.Email}
}
```

## Related files

- [http-handler.md](http-handler.md): decodes the body and calls these mappers.
- [types.md](types.md): pointer entities and named collections such as `UserResponses`.
- [http-contract.md](http-contract.md): the envelope whose `result` these DTOs fill.
