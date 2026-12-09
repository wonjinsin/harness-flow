package repository

import (
	"context"
	"database/sql"

	"example.com/architecture-handbook/internal/adapter/out/persistence/sqlite/db"
	"example.com/architecture-handbook/internal/core/domain"
	outport "example.com/architecture-handbook/internal/core/port/out"
	"example.com/architecture-handbook/internal/pkg/apperror"
)

type AuditRepository struct {
	database *sql.DB
}

var _ outport.AuditRepository = (*AuditRepository)(nil)

func NewAuditRepository(database *sql.DB) *AuditRepository {
	return &AuditRepository{database: database}
}

const insertAudit = `INSERT INTO audit_events (user_id, action, occurred_at)
VALUES (?, ?, ?)`

func (r *AuditRepository) Insert(ctx context.Context, audit *domain.Audit) error {
	_, err := db.Executor(ctx, r.database).ExecContext(ctx, insertAudit,
		audit.UserID, audit.Action, audit.OccurredAt.UTC().Format(db.TimeLayout))
	if err != nil {
		return apperror.Wrap(apperror.Internal, "insert_audit_failed", "Internal server error",
			db.SafeCause(ctx, err))
	}
	return nil
}
