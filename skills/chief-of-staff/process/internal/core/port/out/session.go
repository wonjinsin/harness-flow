// Package outport holds what cos needs from the world around it.
package outport

import (
	"context"

	"cos/internal/core/domain"
)

// SessionProvider reads what cos remembers.
type SessionProvider interface {
	Load(context.Context) (*domain.Ledger, error)
}

// SessionRepository changes what cos remembers, one process at a time. When change fails, nothing is kept.
// Change runs under the lock: of the outside world it may call the Terminal only.
type SessionRepository interface {
	Update(ctx context.Context, change func(*domain.Ledger) error) error
}
