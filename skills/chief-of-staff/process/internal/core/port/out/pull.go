package outport

import (
	"context"

	"cos/internal/core/domain"
)

// PullProvider reads pull requests from GitHub.
type PullProvider interface {
	// Look returns the pull requests at the links. One that cannot be read is left out.
	Look(ctx context.Context, urls []string) (domain.Pulls, error)
}
