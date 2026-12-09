package httpresponse_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"example.com/architecture-handbook/internal/pkg/httpresponse"
	appLog "example.com/architecture-handbook/internal/pkg/logger"
)

func TestRespond(t *testing.T) {
	t.Parallel()
	const id = "20261116201353364a7K2m"
	respond := func(method string, body httpresponse.Body) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "/users", nil)
		rec := httptest.NewRecorder()
		rec.Header().Set("Location", "/users/1")
		httpresponse.Respond(rec, r.WithContext(appLog.WithTransactionID(r.Context(), id)), http.StatusCreated, body)
		return rec
	}
	for _, tc := range []struct {
		name   string
		result any
		status int
		want   map[string]any
	}{
		{name: "writes the four-field envelope", result: map[string]int{"id": 1}, status: http.StatusCreated,
			want: map[string]any{"transaction_id": id, "response_code": "0201", "message": "User created",
				"result": map[string]any{"id": 1.0}}},
		{name: "a result it cannot encode becomes a 500 that keeps the ID", result: make(chan int),
			status: http.StatusInternalServerError,
			want: map[string]any{"transaction_id": id, "response_code": "0500",
				"message": "Internal server error", "result": nil}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := respond(http.MethodPost, httpresponse.Body{Message: "User created", Result: tc.result})
			var got map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || rec.Code != tc.status ||
				!reflect.DeepEqual(got, tc.want) || rec.Header().Get("Content-Type") != "application/json" {
				t.Fatalf("Respond() = %d %s", rec.Code, rec.Body.String())
			}
			if tc.status == http.StatusInternalServerError && rec.Header().Get("Location") != "" {
				t.Fatalf("the 500 kept Location %q", rec.Header().Get("Location"))
			}
		})
	}
	t.Run("HEAD gets the status without a body", func(t *testing.T) {
		rec := respond(http.MethodHead, httpresponse.Body{Message: "User created"})
		if rec.Code != http.StatusCreated || rec.Body.Len() != 0 {
			t.Fatalf("Respond() = %d %q", rec.Code, rec.Body.String())
		}
	})
}
