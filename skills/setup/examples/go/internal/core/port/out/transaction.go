package outport

import "context"

// Transactor commits only when fn returns nil and returns any commit error. An error from fn,
// a panic or a canceled ctx attempts rollback.
type Transactor interface {
	WithinTransaction(ctx context.Context, fn func(txCtx context.Context) error) error
}
