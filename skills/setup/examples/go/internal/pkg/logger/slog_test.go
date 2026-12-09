package logger_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"regexp"
	"slices"
	"strings"
	"testing"

	"example.com/architecture-handbook/internal/pkg/logger"
)

// keysOf returns the keys of one JSON line in order, with their values.
func keysOf(t *testing.T, line []byte) ([]string, map[string]any) {
	t.Helper()
	if bytes.Count(line, []byte("\n")) != 1 || !bytes.HasSuffix(line, []byte("\n")) {
		t.Fatalf("want one line, got %q", line)
	}
	decoder := json.NewDecoder(bytes.NewReader(line))
	if _, err := decoder.Token(); err != nil { // {
		t.Fatal(err)
	}
	var keys []string
	values := map[string]any{}
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			t.Fatal(err)
		}
		var value any
		if err := decoder.Decode(&value); err != nil {
			t.Fatal(err)
		}
		keys = append(keys, token.(string))
		values[token.(string)] = value
	}
	return keys, values
}

func TestHandler_Handle(t *testing.T) {
	t.Parallel()
	t.Run("writes one line in the key order", func(t *testing.T) {
		var out bytes.Buffer
		log := slog.New(logger.NewHandler(&out)).With("transaction_id", "20261116201353364a7K2m")
		log.Error("http request completed", "row", 17, "stack", "user.go:40 UserService.CreateUser",
			"error", errors.New("create user: insert_user_failed"), "duration_ms", 3,
			"response_code", "0500", "status", 500, "route", "/users", "method", "POST")
		keys, values := keysOf(t, out.Bytes())
		want := []string{"time", "level", "transaction_id", "method", "route", "status", "response_code",
			"duration_ms", "message", "caller", "error", "stack", "row"}
		timeFormat := regexp.MustCompile(`^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d\.\d{3}\+09:00$`)
		caller, _ := values["caller"].(string)
		if !slices.Equal(keys, want) || !timeFormat.MatchString(values["time"].(string)) ||
			values["level"] != "error" || values["error"] != "create user: insert_user_failed" ||
			!strings.HasPrefix(caller, "slog_test.go:") || !strings.HasSuffix(caller, " TestHandler_Handle") {
			t.Fatalf("record = %s", out.String())
		}
	})
	t.Run("writes nothing for a repeated, overriding, nested or non-scalar detail", func(t *testing.T) {
		for _, write := range []func(*slog.Logger){
			func(log *slog.Logger) { log.With("route", "/users").Info("m", "route", "/healthz") },
			func(log *slog.Logger) { log.Info("m", "message", "other") },
			func(log *slog.Logger) { log.Info("m", slog.Group("user", "id", 1)) },
			func(log *slog.Logger) { log.WithGroup("user").Info("m", "id", 1) },
			func(log *slog.Logger) { log.Info("m", "user", struct{ ID int }{ID: 1}) },
		} {
			var out bytes.Buffer
			write(slog.New(logger.NewHandler(&out)))
			if out.Len() != 0 {
				t.Errorf("wrote %s", out.String())
			}
		}
	})
}
