# HTTP handler

`internal/adapter/in/http/handler/user.go` turns each request into one inbound-port call and one
response. It parses syntax only, such as a path ID, query numbers and one JSON body; ranges belong
to the service and values to domain ([responsibilities.md](responsibilities.md)). It writes no log:
`fail` hands the error to the logging middleware ([logging.md](logging.md)). Imports: `cmp`,
`encoding/json`, `io`, `net/http`, `strconv`, Chi, `apperror`, `dto`, `inport`, `httpresponse`,
`appLog` (`internal/pkg/logger`).

```go
package handler

type UserController struct {
    userUseCase inport.UserUseCase
}

func NewUserController(userUseCase inport.UserUseCase) *UserController {
    return &UserController{userUseCase: userUseCase}
}

func (c *UserController) CreateUser(w http.ResponseWriter, r *http.Request) {
    var req dto.CreateUserRequest
    if err := decodeJSON(r.Body, &req); err != nil {
        fail(w, r, err)
        return
    }
    u, err := c.userUseCase.CreateUser(r.Context(), req.ToCommand())
    if err != nil {
        fail(w, r, err)
        return
    }
    w.Header().Set("Location", "/users/"+strconv.Itoa(u.ID))
    body := httpresponse.Body{Message: "User created", Result: dto.ToUserResponse(u)}
    httpresponse.Respond(w, r, http.StatusCreated, body)
}

func (c *UserController) GetUser(w http.ResponseWriter, r *http.Request) {
    id, err := strconv.Atoi(chi.URLParam(r, "id"))
    if err != nil {
        fail(w, r, apperror.Fail(apperror.Invalid, "invalid_user_id", "Invalid user ID"))
        return
    }
    u, err := c.userUseCase.GetUser(r.Context(), id)
    if err != nil {
        fail(w, r, err)
        return
    }
    body := httpresponse.Body{Message: "User retrieved", Result: dto.ToUserResponse(u)}
    httpresponse.Respond(w, r, http.StatusOK, body)
}

func (c *UserController) ListUsers(w http.ResponseWriter, r *http.Request) {
    offset, offsetErr := strconv.Atoi(cmp.Or(r.URL.Query().Get("offset"), "0"))
    limit, limitErr := strconv.Atoi(cmp.Or(r.URL.Query().Get("limit"), "0"))
    if offsetErr != nil || limitErr != nil {
        fail(w, r, apperror.Fail(apperror.Invalid, "invalid_page", "Invalid page"))
        return
    }
    q := inport.ListUsersQuery{Offset: offset, Limit: limit} // Normalize owns defaults and bounds
    page, err := c.userUseCase.ListUsers(r.Context(), q)
    if err != nil {
        fail(w, r, err)
        return
    }
    body := httpresponse.Body{Message: "Users retrieved", Result: dto.ToUserListResponse(page)}
    httpresponse.Respond(w, r, http.StatusOK, body)
}

func decodeJSON(body io.Reader, dst any) error {
    decoder := json.NewDecoder(body)
    decoder.DisallowUnknownFields()
    if decoder.Decode(dst) != nil || decoder.Decode(&struct{}{}) != io.EOF {
        return apperror.Fail(apperror.Invalid, "invalid_json", "Invalid JSON body")
    }
    return nil
}

func fail(w http.ResponseWriter, r *http.Request, err error) {
    if r.Context().Err() != nil {
        return // the request itself is canceled or expired: send no response
    }
    appLog.SetError(r.Context(), err) // the logging middleware writes it once
    status, message := httpStatus(err)
    httpresponse.Respond(w, r, status, httpresponse.Body{Message: message})
}
```

Wrong, as the decode ignores errors and unknown fields and the use case loses the request context:

```go
_ = json.NewDecoder(r.Body).Decode(&req)
u, err := c.userUseCase.CreateUser(context.Background(), req.ToCommand())
```

## Related files

- [errors.md](errors.md): `httpStatus`; [logging.md](logging.md): `SetError` and the failure log.
- [http-dto.md](http-dto.md): types and mappers; [http-contract.md](http-contract.md): `Respond`.
- [ports.md](ports.md): `Normalize`; [chi.md](when/chi.md), Chi only: routes to these methods.
- [http-middleware.md](when/http-middleware.md), Chi and Zerolog: writes each request's log.
