package outport

import (
	"context"

	"example.com/architecture-handbook/internal/core/domain"
)

type AuditRepository interface {
	Insert(context.Context, *domain.Audit) error
}
