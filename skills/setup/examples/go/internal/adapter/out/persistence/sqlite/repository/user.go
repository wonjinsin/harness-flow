package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/mattn/go-sqlite3"

	"example.com/architecture-handbook/internal/adapter/out/persistence/sqlite/db"
	"example.com/architecture-handbook/internal/core/domain"
	outport "example.com/architecture-handbook/internal/core/port/out"
	"example.com/architecture-handbook/internal/pkg/apperror"
)

type UserRepository struct {
	database *sql.DB
}

var _ outport.UserRepository = (*UserRepository)(nil)

func NewUserRepository(database *sql.DB) *UserRepository {
	return &UserRepository{database: database}
}

const insertUser = `INSERT INTO users (name, email, created_at)
VALUES (?, ?, ?)`

func (r *UserRepository) Insert(ctx context.Context, user *domain.User) (*domain.User, error) {
	result, err := db.Executor(ctx, r.database).ExecContext(ctx, insertUser,
		user.Name, user.Email, user.CreatedAt.UTC().Format(db.TimeLayout))
	var sqliteErr sqlite3.Error
	if err != nil && ctx.Err() == nil && errors.As(err, &sqliteErr) &&
		sqliteErr.ExtendedCode == sqlite3.ErrConstraintUnique {
		// SQLite names the column only in message text, which classification never reads, so
		// this holds only while email is the one unique column.
		return nil, apperror.Wrap(apperror.Conflict, "email_conflict", "Email already exists",
			db.SafeCause(ctx, err))
	}
	if err != nil {
		return nil, apperror.Wrap(apperror.Internal, "insert_user_failed", "Internal server error",
			db.SafeCause(ctx, err))
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, apperror.Wrap(apperror.Internal, "insert_user_failed", "Internal server error",
			db.SafeCause(ctx, err))
	}
	if int64(int(id)) != id { // int has 32 bits on some platforms
		return nil, apperror.Fail(apperror.Internal, "insert_user_failed", "Internal server error")
	}
	stored := *user
	stored.ID = int(id)
	return &stored, nil
}
