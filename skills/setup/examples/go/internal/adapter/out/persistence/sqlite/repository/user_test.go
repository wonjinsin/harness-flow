package repository_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"example.com/architecture-handbook/internal/adapter/out/persistence/sqlite/db"
	"example.com/architecture-handbook/internal/adapter/out/persistence/sqlite/repository"
	"example.com/architecture-handbook/internal/core/domain"
	"example.com/architecture-handbook/internal/pkg/apperror"
	"example.com/architecture-handbook/migrations"
)

func openDatabase(t *testing.T) *sql.DB {
	t.Helper()
	database, err := db.Open(context.Background(), filepath.Join(t.TempDir(), "users.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := db.Migrate(context.Background(), database, migrations.FS); err != nil {
		t.Fatal(err)
	}
	return database
}

func newUser(t *testing.T, email string) *domain.User {
	t.Helper()
	user, err := domain.NewUser(0, "Alice", email, time.Date(2026, 11, 16, 11, 13, 53, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	return user
}

func code(err error) string {
	var appErr *apperror.Error
	if errors.As(err, &appErr) {
		return appErr.Code
	}
	return ""
}

func TestUserRepository_Insert(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	t.Run("returns a new value with the new ID", func(t *testing.T) {
		input := newUser(t, "alice@example.com")
		stored, err := repository.NewUserRepository(openDatabase(t)).Insert(ctx, input)
		if err != nil || stored.ID != 1 || input.ID != 0 || stored.Email != input.Email {
			t.Fatalf("Insert() = %+v, %v; input %+v", stored, err, input)
		}
	})
	t.Run("one of concurrent duplicate emails wins", func(t *testing.T) {
		userRepository := repository.NewUserRepository(openDatabase(t))
		const callers = 8
		start := make(chan struct{})
		errs := make(chan error, callers)
		for range callers {
			user := newUser(t, "alice@example.com")
			go func() {
				<-start // all start together; the UNIQUE constraint, not a lookup, picks the one winner
				_, err := userRepository.Insert(ctx, user)
				errs <- err
			}()
		}
		close(start)
		var wins, conflicts int
		for range callers {
			switch err := <-errs; {
			case err == nil:
				wins++
			case code(err) == "email_conflict":
				conflicts++
			default:
				t.Errorf("Insert() = %v", err)
			}
		}
		if wins != 1 || conflicts != callers-1 {
			t.Fatalf("wins/conflicts = %d/%d, want 1/%d", wins, conflicts, callers-1)
		}
	})
	t.Run("another constraint's violation is not a conflict", func(t *testing.T) {
		blank := &domain.User{Email: "alice@example.com", CreatedAt: time.Now()} // skips NewUser for the CHECK
		_, err := repository.NewUserRepository(openDatabase(t)).Insert(ctx, blank)
		if code(err) != "insert_user_failed" {
			t.Fatalf("Insert() = %v, want insert_user_failed", err)
		}
	})
}
