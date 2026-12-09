package repository_test

import (
	"context"
	"testing"
	"time"

	"example.com/architecture-handbook/internal/adapter/out/persistence/sqlite/repository"
	"example.com/architecture-handbook/internal/core/domain"
)

const selectAudit = `SELECT user_id, action, occurred_at
  FROM audit_events`

func TestAuditRepository_Insert(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	database := openDatabase(t)
	auditRepository := repository.NewAuditRepository(database)
	t.Run("an unknown user is insert_audit_failed without driver text", func(t *testing.T) {
		err := auditRepository.Insert(ctx, domain.NewUserCreatedAudit(999, time.Now()))
		if code(err) != "insert_audit_failed" || err.Error() != "insert_audit_failed: sqlite3.Error" {
			t.Fatalf("Insert() = %v, want insert_audit_failed: sqlite3.Error", err)
		}
	})
	t.Run("stores the audit as fixed-width UTC text", func(t *testing.T) {
		user, err := repository.NewUserRepository(database).Insert(ctx, newUser(t, "alice@example.com"))
		if err != nil {
			t.Fatal(err)
		}
		occurredAt := time.Date(2026, 11, 16, 20, 13, 53, 0, time.FixedZone("KST", 9*60*60))
		if err := auditRepository.Insert(ctx, domain.NewUserCreatedAudit(user.ID, occurredAt)); err != nil {
			t.Fatal(err)
		}
		var userID int
		var action, stored string
		if err := database.QueryRow(selectAudit).Scan(&userID, &action, &stored); err != nil {
			t.Fatal(err)
		}
		if userID != user.ID || action != "user.created" || stored != "2026-11-16T11:13:53.000000000Z" {
			t.Fatalf("stored audit = %d, %q, %q", userID, action, stored)
		}
	})
}
