package domain_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"example.com/architecture-handbook/internal/core/domain"
	"example.com/architecture-handbook/internal/pkg/apperror"
)

func TestNewUser(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 11, 16, 20, 13, 53, 0, time.FixedZone("KST", 9*60*60))
	t.Run("normalizes accepted input and stores time in UTC", func(t *testing.T) {
		user, err := domain.NewUser(0, "  Alice  ", "  ALICE@Example.COM  ", now)
		if err != nil {
			t.Fatal(err)
		}
		if user.Name != "Alice" || user.Email != "alice@example.com" || !user.CreatedAt.Equal(now) ||
			user.CreatedAt.Location() != time.UTC {
			t.Fatalf("NewUser() = %+v", user)
		}
	})
	longEmail := strings.Repeat("a", 64) + "@" + strings.Repeat("b", 186) + ".com" // 255 bytes
	for _, tc := range []struct {
		name, userName, email string
		id                    int
		now                   time.Time
	}{
		{name: "blank name", userName: " \t ", email: "alice@example.com", now: now},
		{name: "name over 100 runes", userName: strings.Repeat("a", 101), email: "alice@example.com", now: now},
		{name: "leading NUL in name", userName: "\x00Alice", email: "alice@example.com", now: now},
		{name: "embedded NUL in name", userName: "Al\x00ice", email: "alice@example.com", now: now},
		{name: "missing email", userName: "Alice", now: now},
		{name: "malformed email", userName: "Alice", email: "not-an-address", now: now},
		{name: "display name", userName: "Alice", email: "Alice <alice@example.com>", now: now},
		{name: "two addresses", userName: "Alice", email: "alice@example.com,bob@example.com", now: now},
		{name: "email over 254 bytes", userName: "Alice", email: longEmail, now: now},
		{name: "negative ID", userName: "Alice", email: "alice@example.com", id: -1, now: now},
		{name: "zero time", userName: "Alice", email: "alice@example.com"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			user, err := domain.NewUser(tc.id, tc.userName, tc.email, tc.now)
			var appErr *apperror.Error
			if user != nil || !errors.As(err, &appErr) || appErr.Code != "invalid_user" {
				t.Fatalf("NewUser() = %v, %v; want nil and invalid_user", user, err)
			}
		})
	}
}
