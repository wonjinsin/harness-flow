Read when: the HTTP router is Chi and the logger is Zerolog.

# HTTP middleware

`internal/adapter/in/http/middleware` holds `RequestLogger` in `http_logger.go` and `Recoverer` in
`recovery.go`, registered in that order ([chi.md](chi.md)). `RequestLogger` puts the logger,
`transaction_id` and an error slot in the context before the handler, so a failure that `fail` or
`Recoverer` hands over reaches the request's one record ([logging.md](../logging.md)). Imports:
`fmt`, `net/http`, `time`, Chi, Chi's `middleware` as `chimw`, Zerolog, `apperror`, `httpresponse`
and `appLog` (`internal/pkg/logger`).

```go
func RequestLogger(log zerolog.Logger) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            r = r.WithContext(log.WithContext(r.Context()))
            now := time.Now()
            id, err := appLog.NewTransactionID(now)
            if err != nil {
                log.Error().Err(err).Msg("transaction ID generation failed")
                body := httpresponse.Body{Message: "Service temporarily unavailable"}
                httpresponse.Respond(w, r, http.StatusServiceUnavailable, body)
                return
            }
            ctx, slotErr := appLog.WithErrorSlot(appLog.WithTransactionID(r.Context(), id))
            requestLog := log.With().Str("transaction_id", id).Logger()
            r = r.WithContext(requestLog.WithContext(ctx))
            ww := chimw.NewWrapResponseWriter(w, r.ProtoMajor)
            defer func() {
                status := ww.Status()
                if status == 0 && r.Context().Err() == nil {
                    status = http.StatusOK
                }
                event := requestLog.Info()
                if status >= http.StatusInternalServerError {
                    event = requestLog.Error().Stack()
                }
                event.Str("method", r.Method)
                if route := chi.RouteContext(r.Context()).RoutePattern(); route != "" {
                    event.Str("route", route)
                }
                if status != 0 {
                    event.Int("status", status).Str("response_code", fmt.Sprintf("%04d", status))
                }
                event.Int64("duration_ms", time.Since(now).Milliseconds()).Err(slotErr()).
                    Msg("http request completed")
            }()
            next.ServeHTTP(ww, r)
        })
    }
}
```

`Stack()` adds a 5xx error's frames through the marshaler in [zerolog.md](zerolog.md). Chi's wrapper
keeps the writer's `Flush`, `Hijack`, `ReadFrom` and HTTP/2 `Push`.

```go
func Recoverer(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        ww := chimw.NewWrapResponseWriter(w, r.ProtoMajor)
        defer func() {
            recovered := recover()
            if recovered == nil {
                return
            }
            if recovered == http.ErrAbortHandler {
                panic(recovered)
            }
            cause := fmt.Errorf("panic of type %T", recovered) // the value may hold secrets
            err := apperror.Wrap(apperror.Internal, "request_panic", "Internal server error", cause)
            appLog.SetError(r.Context(), err) // its stack: this function, then the panic line
            if ww.Status() != 0 || r.Context().Err() != nil {
                panic(http.ErrAbortHandler) // headers are sent: abort, never append JSON
            }
            body := httpresponse.Body{Message: "Internal server error"}
            httpresponse.Respond(ww, r, http.StatusInternalServerError, body)
        }()
        next.ServeHTTP(ww, r)
    })
}
```

Wrong, as the middleware writes business data on every request, drops the request context and
ignores the error:

```go
func CreateDefaultUser(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        userService.CreateUser(context.Background(), defaultUser)
        next.ServeHTTP(w, r)
    })
}
```

## Related files

- [http-contract.md](../http-contract.md): `Respond`; [errors.md](../errors.md): `apperror.Wrap`.
- [testing.md](../testing.md): checks of each record, its error and stack.
