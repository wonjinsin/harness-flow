# HTTP contract

A new HTTP API defaults to `GET /healthz`, `POST /users/`, `GET /users/` and `GET /users/{id}`,
without implicit redirects or slash normalization. An existing published contract stays until an
approved migration changes it; setup never renames it or adds a competing envelope.

## Response envelope

Every ordinary JSON API response has exactly four top-level fields:

- `transaction_id`: ID of this inbound execution, shared with its logs ([logging.md](logging.md)).
- `response_code`: four-digit **string** zero-padded from the real HTTP status (`"0200"`, `"0201"`,
  `"0400"`, `"0404"`, `"0409"`, `"0500"`, `"0503"`); never an always-200 response.
- `message`: safe, human-readable text for success or failure; never raw private causes.
- `result`: any JSON value, always present even when empty, false, zero or null; no `omitempty`.
  Nested application data is allowed here, unlike flat log fields.

```json
{"transaction_id":"20261116201353364a7K2m","response_code":"0201","message":"User created",
 "result":{"id":123}}
{"transaction_id":"20261116201353364a7K2m","response_code":"0503",
 "message":"Service temporarily unavailable","result":null}
```

These are alternative outcomes of one execution, not two executions sharing an ID. Validation,
authentication and authorization errors, router 404/405, the health handler, recovery and
serialization failure before headers use the same renderer and keep the original ID, never framework
default text. No legacy `trid` or `code` aliases and no nested `result.msg` error wrapper.

**Protocol exceptions:** HEAD and HTTP 204/304 cannot carry this body; new empty-success endpoints
return 200 with `result:null`, not 204. File, download, stream, SSE and existing bodyless endpoints
stay separate and documented; never wrap their bytes or buffer an unbounded stream.

## Renderer

`internal/pkg/httpresponse/http.go` holds the renderer, imported only by transport code. Imports:
`encoding/json`, `fmt`, `net/http`, `strconv`, Zerolog, `appLog` (`internal/pkg/logger`).

```go
type Body struct {
    Message string `json:"message"`
    Result  any    `json:"result"`
}

type StandardResponse struct {
    TransactionID string `json:"transaction_id"`
    ResponseCode  string `json:"response_code"`
    Body
}

func Respond(w http.ResponseWriter, r *http.Request, status int, body Body) {
    id := appLog.TransactionID(r.Context())
    envelope := StandardResponse{
        TransactionID: id, ResponseCode: fmt.Sprintf("%04d", status), Body: body,
    }
    data, err := json.Marshal(envelope)
    if err != nil {
        zerolog.Ctx(r.Context()).Error().Str("error_type", fmt.Sprintf("%T", err)).
            Msg("response encoding failed")
        status = http.StatusInternalServerError
        data = []byte(`{"transaction_id":` + strconv.Quote(id) +
            `,"response_code":"0500","message":"Internal server error","result":null}`)
        w.Header().Del("Location")
    }
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    if r.Method == http.MethodHead {
        return
    }
    if _, err := w.Write(data); err != nil {
        zerolog.Ctx(r.Context()).Debug().Str("error_type", fmt.Sprintf("%T", err)).
            Msg("response delivery failed")
    }
}
```

Marshal before writing headers. The fallback quotes the original ID and holds only strings and null,
so a failing marshaler cannot erase correlation or recurse; its error may hold secrets, so only the
type is logged. Once headers are sent, nothing appends a response or retries business work.

**Middleware order:** the execution-ID and logger middleware admits each request, stores
`transaction_id` for the typed accessor and wraps recovery, which wraps authentication and handlers.
Never add a second request-ID middleware; handlers and renderers never generate IDs.

Wrong, as the handler answers with raw error text and a bare domain value instead of the envelope:

```go
u, err := c.userUseCase.CreateUser(r.Context(), req.ToCommand())
if err != nil {
    http.Error(w, err.Error(), http.StatusInternalServerError)
    return
}
json.NewEncoder(w).Encode(u)
```

## Related files

- [http-handler.md](http-handler.md): decode and `fail`; [errors.md](errors.md): status per kind.
- [logging.md](logging.md): ID format and log owners; [http-dto.md](http-dto.md): response DTOs.
- [chi.md](when/chi.md), Chi only; [http-middleware.md](when/http-middleware.md), Chi and Zerolog.
