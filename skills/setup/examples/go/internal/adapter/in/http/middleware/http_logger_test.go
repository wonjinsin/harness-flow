package middleware_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/architecture-handbook/internal/adapter/in/http/middleware"
	appLog "example.com/architecture-handbook/internal/pkg/logger"
)

func TestRequestLogger_PanicAfterResponseStarted(t *testing.T) {
	var logs bytes.Buffer
	handler := middleware.RequestLogger(slog.New(appLog.NewHandler(&logs)))(middleware.Recoverer(
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
			panic("secret value")
		})))
	func() {
		defer func() {
			if recovered := recover(); recovered != http.ErrAbortHandler {
				t.Fatalf("panic = %v; want http.ErrAbortHandler", recovered)
			}
		}()
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/download", nil))
	}()
	var record map[string]any
	if err := json.Unmarshal(logs.Bytes(), &record); err != nil {
		t.Fatalf("want one record, got %q: %v", logs.String(), err)
	}
	stack, _ := record["stack"].(string)
	if record["level"] != "error" || record["status"] != float64(http.StatusOK) ||
		record["error"] != "request_panic: panic of type string" || !strings.HasPrefix(stack, "recovery.go:") ||
		strings.Contains(logs.String(), "secret") {
		t.Fatalf("logged %s", logs.String())
	}
}
