Read when: the HTTP router is Chi.

# Chi

`internal/adapter/in/http/router.go` maps routes to controller methods and sets middleware order,
nothing more ([responsibilities.md](../responsibilities.md)). Imports: `net/http`, Chi, Zerolog,
`handler`, `inport`, `httpresponse` and the project's `middleware` package as `httpmw`.

```go
package httpadapter

func NewRouter(userUseCase inport.UserUseCase, log zerolog.Logger) *chi.Mux {
    r := chi.NewRouter()
    r.Use(httpmw.RequestLogger(log))
    r.Use(httpmw.Recoverer)
    r.NotFound(func(w http.ResponseWriter, req *http.Request) {
        body := httpresponse.Body{Message: "Route not found"}
        httpresponse.Respond(w, req, http.StatusNotFound, body)
    })
    r.MethodNotAllowed(func(w http.ResponseWriter, req *http.Request) {
        for _, method := range []string{"GET", "HEAD", "POST", "PUT", "PATCH", "DELETE"} {
            if r.Match(chi.NewRouteContext(), method, req.URL.Path) {
                w.Header().Add("Allow", method)
            }
        }
        body := httpresponse.Body{Message: "Method not allowed"}
        httpresponse.Respond(w, req, http.StatusMethodNotAllowed, body)
    })

    healthController := handler.NewHealthController()
    r.Get("/healthz", healthController.Check)

    userController := handler.NewUserController(userUseCase)
    r.Post("/users", userController.CreateUser)
    r.Get("/users", userController.ListUsers)
    r.Get("/users/{id}", userController.GetUser)
    return r
}
```

Register each route by its full path. A subrouter from `r.Route` or `Mount` also answers its `/`
route with a trailing slash, so `POST /users/` reaches `CreateUser`; middleware for some routes goes
in `r.Group`, which adds no path. `{id}` is the name `GetUser` reads with `chi.URLParam(r, "id")`
([http-handler.md](../http-handler.md)). A custom 405 handler gets no `Allow` list from Chi, so
`r.Match` rebuilds it; the list names every method the router registers.

Never add these from Chi's `middleware` package: `RequestID` takes the client's `X-Request-Id`,
`RealIP` trusts any client's forwarding headers, `Logger` writes a second access log, and
`Recoverer` prints panic values before an empty 500.

Wrong, as the route checks and saves the user through storage helpers instead of calling the use
case, and answers in plain text:

```go
r.Post("/users", func(w http.ResponseWriter, req *http.Request) {
    if emailExists(req.FormValue("email")) {
        http.Error(w, "duplicate", http.StatusConflict)
        return
    }
    saveUser(req.FormValue("name"), req.FormValue("email"))
})
```

## Related files

- [http-contract.md](../http-contract.md): routes, envelope and middleware order.
- [http-middleware.md](http-middleware.md), Chi and Zerolog: `RequestLogger` and `Recoverer`.
- [dependencies.md](../dependencies.md): `NewRouter` in the startup code.
