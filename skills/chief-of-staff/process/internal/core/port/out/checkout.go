package outport

import "context"

// Checkouts is git, on the repositories of the user.
type Checkouts interface {
	// Find returns the folder of a repository.
	Find(ctx context.Context, repo string) (string, error)
}
