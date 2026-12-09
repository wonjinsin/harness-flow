package outport

import (
	"context"

	"example.com/architecture-handbook/internal/core/domain"
)

type UserProvider interface {
	FindByID(context.Context, int) (*domain.User, error)
	List(ctx context.Context, offset, limit int) (domain.Users, error)
}

type UserRepository interface {
	Insert(context.Context, *domain.User) (*domain.User, error)
}
