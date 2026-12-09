package provider_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"example.com/architecture-handbook/internal/adapter/out/persistence/sqlite/db"
	"example.com/architecture-handbook/internal/adapter/out/persistence/sqlite/provider"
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

func newUser(t *testing.T, email string, now time.Time) *domain.User {
	t.Helper()
	user, err := domain.NewUser(0, "Alice", email, now)
	if err != nil {
		t.Fatal(err)
	}
	return user
}

func TestUserProvider_FindByID(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	database := openDatabase(t)
	userProvider := provider.NewUserProvider(database)
	t.Run("a missing row is user_not_found", func(t *testing.T) {
		user, err := userProvider.FindByID(ctx, 1)
		var appErr *apperror.Error
		if user != nil || !errors.As(err, &appErr) || appErr.Code != "user_not_found" {
			t.Fatalf("FindByID() = %v, %v; want nil and user_not_found", user, err)
		}
	})
	t.Run("reads an uncommitted write through txCtx, in UTC", func(t *testing.T) {
		now := time.Date(2026, 11, 16, 20, 13, 53, 123456789, time.FixedZone("KST", 9*60*60))
		input := newUser(t, "alice@example.com", now)
		err := db.NewTransactor(database).WithinTransaction(ctx, func(txCtx context.Context) error {
			inserted, err := repository.NewUserRepository(database).Insert(txCtx, input)
			if err != nil {
				return err
			}
			found, err := userProvider.FindByID(txCtx, inserted.ID) // waits until ctx ends on the pool
			if err != nil {
				return err
			}
			if found.ID != inserted.ID || found.Name != "Alice" || found.Email != "alice@example.com" ||
				!found.CreatedAt.Equal(now) || found.CreatedAt.Location() != time.UTC {
				t.Errorf("FindByID() = %+v, inserted %+v", found, inserted)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	})
}

func TestUserProvider_List(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	database := openDatabase(t)
	userProvider := provider.NewUserProvider(database)
	listIDs := func(t *testing.T, offset, limit int) []int {
		t.Helper()
		users, err := userProvider.List(ctx, offset, limit)
		if err != nil {
			t.Fatal(err)
		}
		ids := []int{}
		for _, user := range users {
			ids = append(ids, user.ID)
		}
		return ids
	}
	t.Run("no rows is an empty list", func(t *testing.T) {
		if ids := listIDs(t, 0, 10); len(ids) != 0 {
			t.Fatalf("List() = %v, want none", ids)
		}
	})
	t.Run("orders by created_at, then id, and pages", func(t *testing.T) {
		now := time.Date(2026, 11, 16, 11, 13, 53, 0, time.UTC)
		userRepository := repository.NewUserRepository(database)
		var ids []int
		for _, input := range []*domain.User{ // .1 s sorts after .0 s only in fixed-width text
			newUser(t, "later@example.com", now.Add(100*time.Millisecond)),
			newUser(t, "first@example.com", now),
			newUser(t, "second@example.com", now),
		} {
			stored, err := userRepository.Insert(ctx, input)
			if err != nil {
				t.Fatal(err)
			}
			ids = append(ids, stored.ID)
		}
		want := []int{ids[1], ids[2], ids[0]}
		if got := listIDs(t, 0, 10); !slices.Equal(got, want) {
			t.Fatalf("List(0, 10) = %v, want %v", got, want)
		}
		if got := listIDs(t, 1, 1); !slices.Equal(got, want[1:2]) {
			t.Fatalf("List(1, 1) = %v, want %v", got, want[1:2])
		}
	})
}
