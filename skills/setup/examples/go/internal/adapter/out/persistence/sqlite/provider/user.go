package provider

import (
	"context"
	"database/sql"
	"errors"

	"example.com/architecture-handbook/internal/adapter/out/persistence/sqlite/db"
	"example.com/architecture-handbook/internal/core/domain"
	outport "example.com/architecture-handbook/internal/core/port/out"
	"example.com/architecture-handbook/internal/pkg/apperror"
)

type UserProvider struct {
	database *sql.DB
}

var _ outport.UserProvider = (*UserProvider)(nil)

func NewUserProvider(database *sql.DB) *UserProvider {
	return &UserProvider{database: database}
}

const findUser = `SELECT id, name, email, created_at
  FROM users
 WHERE id = ?`

func (p *UserProvider) FindByID(ctx context.Context, id int) (*domain.User, error) {
	user, err := scanUser(db.Executor(ctx, p.database).QueryRowContext(ctx, findUser, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperror.Fail(apperror.NotFound, "user_not_found", "User not found")
	}
	if err != nil {
		return nil, apperror.Wrap(apperror.Internal, "find_user_failed", "Internal server error",
			db.SafeCause(ctx, err))
	}
	return user, nil
}

const listUsers = `SELECT id, name, email, created_at
  FROM users
 ORDER BY created_at, id
 LIMIT ?
OFFSET ?`

func (p *UserProvider) List(ctx context.Context, offset, limit int) (domain.Users, error) {
	rows, err := db.Executor(ctx, p.database).QueryContext(ctx, listUsers, limit, offset)
	if err != nil {
		return nil, apperror.Wrap(apperror.Internal, "list_users_failed", "Internal server error",
			db.SafeCause(ctx, err))
	}
	defer func() { _ = rows.Close() }()
	users := domain.Users{}
	for rows.Next() {
		user, err := scanUser(rows)
		if err != nil {
			return nil, apperror.Wrap(apperror.Internal, "list_users_failed", "Internal server error",
				db.SafeCause(ctx, err))
		}
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		return nil, apperror.Wrap(apperror.Internal, "list_users_failed", "Internal server error",
			db.SafeCause(ctx, err))
	}
	return users, nil
}
