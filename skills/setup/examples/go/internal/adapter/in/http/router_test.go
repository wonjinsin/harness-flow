package httpadapter_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	httpadapter "example.com/architecture-handbook/internal/adapter/in/http"
	"example.com/architecture-handbook/internal/adapter/in/http/dto"
	"example.com/architecture-handbook/internal/adapter/out/persistence/sqlite/db"
	"example.com/architecture-handbook/internal/adapter/out/persistence/sqlite/provider"
	"example.com/architecture-handbook/internal/adapter/out/persistence/sqlite/repository"
	inport "example.com/architecture-handbook/internal/core/port/in"
	"example.com/architecture-handbook/internal/core/service"
	appLog "example.com/architecture-handbook/internal/pkg/logger"
	"example.com/architecture-handbook/migrations"
)

type api struct {
	handler  http.Handler
	database *sql.DB
	logs     *bytes.Buffer
}

func newAPI(t *testing.T, userUseCase inport.UserUseCase) api {
	t.Helper()
	a := api{logs: &bytes.Buffer{}}
	if userUseCase == nil {
		var err error
		if a.database, err = db.Open(context.Background(), filepath.Join(t.TempDir(), "users.db")); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = a.database.Close() })
		if err := db.Migrate(context.Background(), a.database, migrations.FS); err != nil {
			t.Fatal(err)
		}
		userUseCase = service.NewUserService(provider.NewUserProvider(a.database),
			repository.NewUserRepository(a.database), repository.NewAuditRepository(a.database),
			db.NewTransactor(a.database))
	}
	a.handler = httpadapter.NewRouter(userUseCase, slog.New(appLog.NewHandler(a.logs)))
	return a
}

type envelope struct {
	TransactionID string          `json:"transaction_id"`
	ResponseCode  string          `json:"response_code"`
	Message       string          `json:"message"`
	Result        json.RawMessage `json:"result"`
}

// do sends one request and fails unless the response is the four-field envelope of its status.
func (a api) do(t *testing.T, method, target, body string) (*httptest.ResponseRecorder, envelope) {
	t.Helper()
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, httptest.NewRequest(method, target, strings.NewReader(body)))
	var fields map[string]json.RawMessage
	var env envelope
	if json.Unmarshal(rec.Body.Bytes(), &fields) != nil || len(fields) != 4 ||
		json.Unmarshal(rec.Body.Bytes(), &env) != nil || len(env.TransactionID) != 22 ||
		env.ResponseCode != fmt.Sprintf("%04d", rec.Code) {
		t.Fatalf("%s %s = %d %s; want the envelope", method, target, rec.Code, rec.Body.String())
	}
	return rec, env
}

// records returns the log records written so far, one per line.
func (a api) records(t *testing.T) []map[string]any {
	t.Helper()
	var records []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(a.logs.String()), "\n") {
		var record map[string]any
		if err := json.Unmarshal([]byte(line), &record); err != nil {
			t.Fatalf("record %q: %v", line, err)
		}
		records = append(records, record)
	}
	return records
}

// decodeResult decodes raw into dst and fails on a field dst does not declare.
func decodeResult(t *testing.T, raw json.RawMessage, dst any) {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		t.Fatalf("result %s: %v", raw, err)
	}
}

type panickingUseCase struct {
	inport.UserUseCase // nil: only ListUsers is called
}

func (panickingUseCase) ListUsers(context.Context, inport.ListUsersQuery) (inport.UserPage, error) {
	panic("secret value")
}

func TestNewRouter(t *testing.T) {
	t.Parallel()
	const alice = `{"name":" Alice ","email":"ALICE@example.com"}`
	t.Run("creates and reads a user, one record per request", func(t *testing.T) {
		a := newAPI(t, nil)
		rec, created := a.do(t, http.MethodPost, "/users", alice)
		var user dto.UserResponse
		decodeResult(t, created.Result, &user)
		if rec.Code != http.StatusCreated || created.Message != "User created" || user.ID != 1 ||
			user.Name != "Alice" || user.Email != "alice@example.com" || user.CreatedAt.Location() != time.UTC ||
			rec.Header().Get("Location") != "/users/1" {
			t.Fatalf("POST /users = %d %s", rec.Code, rec.Body.String())
		}
		rec, found := a.do(t, http.MethodGet, "/users/1", "")
		if rec.Code != http.StatusOK || found.Message != "User retrieved" || !bytes.Equal(found.Result, created.Result) {
			t.Fatalf("GET /users/1 = %d %s", rec.Code, rec.Body.String())
		}
		records := a.records(t)
		if len(records) != 2 {
			t.Fatalf("records = %v; want one per request", records)
		}
		for i, want := range []struct{ route, id string }{
			{"/users", created.TransactionID}, {"/users/{id}", found.TransactionID},
		} {
			record := records[i]
			caller, _ := record["caller"].(string)
			if record["route"] != want.route || record["transaction_id"] != want.id ||
				record["level"] != "info" || record["message"] != "http request completed" ||
				record["duration_ms"] == nil || !strings.HasPrefix(caller, "http_logger.go:") ||
				!strings.HasSuffix(caller, " RequestLogger") {
				t.Fatalf("records = %v", records)
			}
		}
	})
	t.Run("lists users in pages", func(t *testing.T) {
		a := newAPI(t, nil)
		list := func(target string) dto.UserListResponse {
			rec, env := a.do(t, http.MethodGet, target, "")
			var page dto.UserListResponse
			decodeResult(t, env.Result, &page)
			if rec.Code != http.StatusOK || env.Message != "Users retrieved" || page.Users == nil {
				t.Fatalf("GET %s = %d %s", target, rec.Code, rec.Body.String())
			}
			return page
		}
		if page := list("/users"); len(page.Users) != 0 || page.Limit != 50 || page.HasMore {
			t.Fatalf("empty page = %+v", page)
		}
		a.do(t, http.MethodPost, "/users", alice)
		a.do(t, http.MethodPost, "/users", `{"name":"Bob","email":"bob@example.com"}`)
		if page := list("/users?limit=1"); len(page.Users) != 1 || page.Users[0].ID != 1 || !page.HasMore {
			t.Fatalf("first page = %+v", page)
		}
		if page := list("/users?offset=1&limit=1"); len(page.Users) != 1 || page.Users[0].ID != 2 || page.HasMore {
			t.Fatalf("second page = %+v", page)
		}
	})
	t.Run("rejects bad input with 400 and writes nothing", func(t *testing.T) {
		a := newAPI(t, nil)
		for _, tc := range []struct{ method, target, body, message string }{
			{http.MethodPost, "/users", "", "Invalid JSON body"},
			{http.MethodPost, "/users", "[]", "Invalid JSON body"},
			{http.MethodPost, "/users", `{"name":"Alice","email":"alice@example.com","admin":true}`, "Invalid JSON body"},
			{http.MethodPost, "/users", alice + " {}", "Invalid JSON body"},
			{http.MethodPost, "/users", strings.Repeat(" ", 1<<20+1), "Invalid JSON body"},
			{http.MethodPost, "/users", "null", "Invalid user"},
			{http.MethodPost, "/users", `{"name":" ","email":"alice@example.com"}`, "Invalid user"},
			{http.MethodGet, "/users/abc", "", "Invalid user ID"},
			{http.MethodGet, "/users/0", "", "Invalid user ID"},
			{http.MethodGet, "/users?limit=abc", "", "Invalid page"},
			{http.MethodGet, "/users?limit=101", "", "Invalid page"},
		} {
			rec, env := a.do(t, tc.method, tc.target, tc.body)
			if rec.Code != http.StatusBadRequest || env.Message != tc.message || string(env.Result) != "null" {
				t.Errorf("%s %s %.40q = %d %s", tc.method, tc.target, tc.body, rec.Code, rec.Body.String())
			}
		}
		var users int
		if err := a.database.QueryRow("SELECT COUNT(*) FROM users").Scan(&users); err != nil || users != 0 {
			t.Fatalf("users = %d, %v; want none", users, err)
		}
	})
	t.Run("maps store failures and keeps driver text out", func(t *testing.T) {
		a := newAPI(t, nil)
		a.do(t, http.MethodPost, "/users", alice)
		for _, tc := range []struct {
			method, target, body, message, logged string
			status                                int
		}{
			{http.MethodPost, "/users", `{"name":"Another","email":"alice@example.com"}`, "Email already exists",
				"create user: email_conflict: sqlite3.Error", http.StatusConflict},
			{http.MethodGet, "/users/9", "", "User not found", "get user: user_not_found", http.StatusNotFound},
		} {
			rec, env := a.do(t, tc.method, tc.target, tc.body)
			record := a.records(t)[len(a.records(t))-1]
			if rec.Code != tc.status || env.Message != tc.message || record["error"] != tc.logged ||
				record["stack"] != nil {
				t.Fatalf("%s %s = %d %s, logged %v", tc.method, tc.target, rec.Code, rec.Body.String(), record)
			}
		}
		if _, err := a.database.Exec(`CREATE TRIGGER reject_audit
BEFORE INSERT ON audit_events
BEGIN SELECT RAISE(ABORT, 'private database trigger detail'); END`); err != nil {
			t.Fatal(err)
		}
		rec, env := a.do(t, http.MethodPost, "/users", `{"name":"Bob","email":"bob@example.com"}`)
		record := a.records(t)[len(a.records(t))-1]
		stack, _ := record["stack"].(string)
		if rec.Code != http.StatusInternalServerError || env.Message != "Internal server error" ||
			record["level"] != "error" || record["error"] != "create user: insert_audit_failed: sqlite3.Error" ||
			!strings.HasPrefix(stack, "audit.go:") || !strings.Contains(stack, "\nuser.go:") ||
			strings.Contains(a.logs.String()+rec.Body.String(), "private") {
			t.Fatalf("POST /users = %d %s, logged %v", rec.Code, rec.Body.String(), record)
		}
	})
	t.Run("answers unknown routes and methods with the envelope", func(t *testing.T) {
		a := newAPI(t, nil)
		for _, tc := range []struct {
			method, target, message, allow string
			status                         int
		}{
			{http.MethodGet, "/healthz", "OK", "", http.StatusOK},
			{http.MethodGet, "/nope", "Route not found", "", http.StatusNotFound},
			{http.MethodGet, "/users/./1", "Route not found", "", http.StatusNotFound},
			{http.MethodDelete, "/users/1", "Method not allowed", "GET, HEAD", http.StatusMethodNotAllowed},
			{http.MethodPut, "/users", "Method not allowed", "GET, HEAD, POST", http.StatusMethodNotAllowed},
		} {
			rec, env := a.do(t, tc.method, tc.target, "")
			if rec.Code != tc.status || env.Message != tc.message || rec.Header().Get("Allow") != tc.allow ||
				rec.Header().Get("Location") != "" {
				t.Errorf("%s %s = %d %v %s", tc.method, tc.target, rec.Code, rec.Header(), rec.Body.String())
			}
		}
		if records := a.records(t); records[0]["route"] != "/healthz" || records[1]["route"] != nil {
			t.Fatalf("records = %v", records)
		}
		rec := httptest.NewRecorder()
		a.handler.ServeHTTP(rec, httptest.NewRequest(http.MethodHead, "/healthz", nil))
		if rec.Code != http.StatusOK || rec.Body.Len() != 0 {
			t.Fatalf("HEAD /healthz = %d %q", rec.Code, rec.Body.String())
		}
	})
	t.Run("a panic becomes a logged 500", func(t *testing.T) {
		a := newAPI(t, panickingUseCase{})
		rec, env := a.do(t, http.MethodGet, "/users", "")
		record := a.records(t)[0]
		stack, _ := record["stack"].(string)
		if rec.Code != http.StatusInternalServerError || env.Message != "Internal server error" ||
			record["error"] != "request_panic: panic of type string" ||
			!strings.HasPrefix(stack, "recovery.go:") || !strings.Contains(stack, "panickingUseCase.ListUsers") ||
			strings.Contains(a.logs.String()+rec.Body.String(), "secret") {
			t.Fatalf("GET /users = %d %s, logged %v", rec.Code, rec.Body.String(), record)
		}
	})
	t.Run("a canceled request gets no response", func(t *testing.T) {
		a := newAPI(t, nil)
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		rec := httptest.NewRecorder()
		a.handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/users/1", nil).WithContext(ctx))
		record := a.records(t)[0]
		if rec.Body.Len() != 0 || rec.Header().Get("Content-Type") != "" || record["status"] != nil ||
			record["error"] != nil {
			t.Fatalf("canceled GET = %q %v, logged %v", rec.Body.String(), rec.Header(), record)
		}
	})
}
