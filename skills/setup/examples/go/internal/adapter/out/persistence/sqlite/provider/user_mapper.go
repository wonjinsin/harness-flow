package provider

import (
	"time"

	"example.com/architecture-handbook/internal/adapter/out/persistence/sqlite/db"
	"example.com/architecture-handbook/internal/core/domain"
)

type rowScanner interface {
	Scan(dest ...any) error
}

type userRow struct {
	ID        int
	Name      string
	Email     string
	CreatedAt string
}

// scanUser restores a stored user. It returns Scan's or Parse's error as it is, so the caller can
// find sql.ErrNoRows and SafeCause names the error's own type.
func scanUser(row rowScanner) (*domain.User, error) {
	var stored userRow
	if err := row.Scan(&stored.ID, &stored.Name, &stored.Email, &stored.CreatedAt); err != nil {
		return nil, err
	}
	createdAt, err := time.Parse(db.TimeLayout, stored.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &domain.User{ID: stored.ID, Name: stored.Name, Email: stored.Email, CreatedAt: createdAt}, nil
}
