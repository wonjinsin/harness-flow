package middleware

import (
	"fmt"
	"net/http"

	"example.com/architecture-handbook/internal/pkg/apperror"
	"example.com/architecture-handbook/internal/pkg/httpresponse"
	appLog "example.com/architecture-handbook/internal/pkg/logger"
)

func Recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ww := &statusWriter{ResponseWriter: w}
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
			if ww.status != 0 || r.Context().Err() != nil {
				panic(http.ErrAbortHandler) // headers are sent: abort, never append JSON
			}
			body := httpresponse.Body{Message: "Internal server error"}
			httpresponse.Respond(ww, r, http.StatusInternalServerError, body)
		}()
		next.ServeHTTP(ww, r)
	})
}
