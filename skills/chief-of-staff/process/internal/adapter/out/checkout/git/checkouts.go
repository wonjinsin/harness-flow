// Package git finds and prepares the repositories of the user.
package git

import (
	"context"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	outport "cos/internal/core/port/out"
	"cos/internal/pkg/apperror"
	"cos/internal/pkg/program"
)

const localLimit = 5 * time.Second

var repoName = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// Checkouts looks for repositories in root. Without a root it uses the folder that holds the main checkout of the
// tool, also when the tool runs from a worktree.
type Checkouts struct {
	root       string
	toolFolder string
}

var _ outport.Checkouts = (*Checkouts)(nil)

func NewCheckouts(root, toolFolder string) *Checkouts {
	return &Checkouts{root: root, toolFolder: toolFolder}
}

func (c *Checkouts) Find(ctx context.Context, repo string) (string, error) {
	root := c.root
	if root == "" {
		main, err := c.FindOwn(ctx)
		if err != nil {
			return "", err
		}
		root = filepath.Dir(main)
	}
	folder := filepath.Join(root, repo)
	if !repoName.MatchString(repo) || !c.HasCheckout(ctx, folder) {
		return "", apperror.Fail("no_repository", "%s is not a repository in %s", repo, root)
	}
	return folder, nil
}

func (c *Checkouts) FindOwn(ctx context.Context) (string, error) {
	return mainCheckout(ctx, c.toolFolder)
}

func (c *Checkouts) RepoOf(ctx context.Context, folder string) (string, error) {
	ask := inside(folder, localLimit, "rev-parse", "--path-format=absolute", "--git-common-dir", "--show-toplevel")
	result, err := program.Run(ctx, ask)
	if err != nil {
		return "", err
	}
	if result.ExitCode != 0 {
		return filepath.Base(folder), nil
	}
	shared, top, _ := strings.Cut(strings.TrimSpace(result.Stdout), "\n")
	if filepath.Base(shared) != ".git" {
		// A submodule keeps its files inside the repository around it.
		return filepath.Base(top), nil
	}
	return filepath.Base(filepath.Dir(shared)), nil
}

func (c *Checkouts) IsWithin(_ context.Context, folder, top string) bool {
	path, err := filepath.Rel(realOf(top), realOf(folder))
	return err == nil && filepath.IsLocal(path)
}

// realOf follows the links of a path. One that cannot be followed stays as it is written.
func realOf(folder string) string {
	if real, err := filepath.EvalSymlinks(folder); err == nil {
		return real
	}
	return folder
}

// mainCheckout returns the main checkout of the repository that holds the folder.
func mainCheckout(ctx context.Context, folder string) (string, error) {
	shared, err := run(ctx, folder, "rev-parse", "--path-format=absolute", "--git-common-dir")
	return filepath.Dir(shared), err
}

func run(ctx context.Context, folder string, args ...string) (string, error) {
	text, err := program.Output(ctx, inside(folder, localLimit, args...))
	return strings.TrimSpace(text), err
}

// inside is a git call in a folder. It never waits for a password: nobody would see the question.
func inside(folder string, limit time.Duration, args ...string) program.Call {
	return program.Call{
		Args:  append([]string{"git", "-C", folder}, args...),
		Limit: limit,
		Env:   []string{"GIT_TERMINAL_PROMPT=0"},
	}
}
