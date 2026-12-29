package outport

import (
	"context"

	"cos/internal/core/domain"
)

// Checkouts is git, on the repositories of the user.
type Checkouts interface {
	// Find returns the folder of a repository.
	Find(ctx context.Context, repo string) (string, error)
	// FindOwn returns the main checkout of the repository that cos itself is in.
	FindOwn(ctx context.Context) (string, error)
	// RepoOf returns the name of the repository that holds the folder. A folder that is in none stands for itself.
	RepoOf(ctx context.Context, folder string) (string, error)
	// IsWithin reports whether the folder is the top or below it, whatever links the two paths go through.
	IsWithin(ctx context.Context, folder, top string) bool
	HasCheckout(ctx context.Context, folder string) bool
	// IsOurs reports whether cos made the worktree that is in the folder now, and nobody made it anew since.
	IsOurs(ctx context.Context, folder string) (bool, error)
	// AddWorktree checks out the branch in a folder that is not there yet. A branch that is new starts at the newest
	// commit of the default branch.
	AddWorktree(ctx context.Context, tree domain.Worktree) error
	// CountUncommitted returns how many files of a worktree are changed or new.
	CountUncommitted(ctx context.Context, folder string) (int, error)
	// RemovableBranch returns the branch of a worktree, or "" when files or commits would be lost with the worktree.
	RemovableBranch(ctx context.Context, folder string) (string, error)
	// RemoveWorktree never forces, and keeps the branch.
	RemoveWorktree(ctx context.Context, folder string) error
}
