package middleware

import (
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"example.com/architecture-handbook/internal/pkg/httpresponse"
	appLog "example.com/architecture-handbook/internal/pkg/logger"
)

func RequestLogger(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r = r.WithContext(appLog.WithLogger(r.Context(), logger))
			now := time.Now()
			id, err := appLog.NewTransactionID(now)
			if err != nil {
				logger.Error("transaction ID generation failed", "error", err)
				body := httpresponse.Body{Message: "Service temporarily unavailable"}
				httpresponse.Respond(w, r, http.StatusServiceUnavailable, body)
				return
			}
			ctx, slotErr := appLog.WithErrorSlot(appLog.WithTransactionID(r.Context(), id))
			requestLog := logger.With("transaction_id", id)
			r = r.WithContext(appLog.WithLogger(ctx, requestLog))
			ww := &statusWriter{ResponseWriter: w}
			defer func() {
				status := ww.status
				if status == 0 && r.Context().Err() == nil {
					status = http.StatusOK
				}
				level, stack := slog.LevelInfo, ""
				if status >= http.StatusInternalServerError {
					level, stack = slog.LevelError, appLog.Stack(slotErr())
				}
				args := []any{"method", r.Method}
				// ServeMux sets this request's Pattern, such as "GET /users/{id}"; a 404 or 405 has none.
				if route := r.Pattern[strings.IndexByte(r.Pattern, ' ')+1:]; route != "" {
					args = append(args, "route", route)
				}
				if status != 0 {
					args = append(args, "status", status, "response_code", fmt.Sprintf("%04d", status))
				}
				args = append(args, "duration_ms", time.Since(now).Milliseconds())
				if err := slotErr(); err != nil {
					args = append(args, "error", err)
				}
				if stack != "" {
					args = append(args, "stack", stack)
				}
				requestLog.Log(r.Context(), level, "http request completed", args...)
			}()
			next.ServeHTTP(ww, r)
		})
	}
}

// statusWriter keeps the first status written, or 0 while nothing is.
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(b)
}

// Unwrap lets http.ResponseController reach the wrapped writer's Flush and Hijack.
func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
