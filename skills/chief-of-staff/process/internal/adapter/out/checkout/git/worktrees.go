package git

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"

	"cos/internal/core/domain"
	"cos/internal/pkg/apperror"
	"cos/internal/pkg/program"
	"cos/internal/pkg/wholefile"
)

const (
	networkLimit = 60 * time.Second
	addLimit     = 110 * time.Second
	excluded     = "/" + domain.WorktreesFolder + "/"
)

func (c *Checkouts) HasCheckout(_ context.Context, folder string) bool {
	_, err := os.Stat(filepath.Join(folder, ".git"))
	return err == nil
}

func (c *Checkouts) AddWorktree(ctx context.Context, tree domain.Worktree) error {
	if isName, err := answers(ctx, tree.RepoFolder, "check-ref-format", "refs/heads/"+tree.Branch); err != nil {
		return err
	} else if !isName || strings.HasPrefix(tree.Branch, "-") {
		return apperror.Fail("bad_branch", "%q cannot be the name of a branch", tree.Branch)
	}
	if err := exclude(ctx, tree); err != nil {
		return err
	}
	isThere, err := answers(ctx, tree.RepoFolder, "show-ref", "--verify", "--quiet", "refs/heads/"+tree.Branch)
	if err != nil {
		return err
	}
	args := []string{"worktree", "add", tree.Folder, tree.Branch}
	if !isThere {
		start, err := fetchStart(ctx, tree)
		if err != nil {
			return err
		}
		args = []string{"worktree", "add", "--no-track", "-b", tree.Branch, tree.Folder, start}
	}
	_, err = program.Output(ctx, inside(tree.RepoFolder, addLimit, args...))
	return err
}

// exclude keeps the worktrees out of the status of the repository, unless something does so already.
func exclude(ctx context.Context, tree domain.Worktree) error {
	isIgnored, err := answers(ctx, tree.RepoFolder, "check-ignore", "--quiet", tree.Folder)
	if err != nil || isIgnored {
		return err
	}
	path, err := run(ctx, tree.RepoFolder, "rev-parse", "--path-format=absolute", "--git-path", "info/exclude")
	if err != nil {
		return err
	}
	text, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return apperror.Wrap(err, "exclude_not_read", "cannot read %s", path)
	}
	kept := string(text)
	if kept != "" && !strings.HasSuffix(kept, "\n") {
		kept += "\n"
	}
	return wholefile.Replace(path, kept+excluded+"\n")
}

// fetchStart gets the commit for a branch that is new here: the same branch of the origin, or its default branch.
func fetchStart(ctx context.Context, tree domain.Worktree) (string, error) {
	own := "refs/heads/" + tree.Branch
	ask := inside(tree.RepoFolder, networkLimit, "ls-remote", "--symref", "origin", "HEAD", own)
	listed, err := program.Output(ctx, ask)
	if err != nil {
		return "", err
	}
	branch := ""
	for line := range strings.Lines(listed) {
		value, name, _ := strings.Cut(strings.TrimSpace(line), "\t")
		if target, isHead := strings.CutPrefix(value, "ref: refs/heads/"); isHead && branch == "" {
			branch = target
		}
		if name == own {
			branch = tree.Branch
		}
	}
	if branch == "" {
		return "", apperror.Fail("no_default_branch", "the origin of %s names no default branch", tree.RepoFolder)
	}
	remote := "refs/remotes/origin/" + branch
	refspec := "+refs/heads/" + branch + ":" + remote
	_, err = program.Output(ctx, inside(tree.RepoFolder, networkLimit, "fetch", "--quiet", "origin", refspec))
	return remote, err
}

func (c *Checkouts) CountUncommitted(ctx context.Context, folder string) (int, error) {
	files, err := run(ctx, folder, "--no-optional-locks", "status", "--porcelain")
	if err != nil || files == "" {
		return 0, err
	}
	return strings.Count(files, "\n") + 1, nil
}

// RemovableBranch counts ignored files too: git removes them with the worktree without a word. Commits without a
// branch would be lost as well.
func (c *Checkouts) RemovableBranch(ctx context.Context, folder string) (string, error) {
	files, err := run(ctx, folder, "--no-optional-locks", "status", "--porcelain", "--ignored")
	if err != nil || files != "" {
		return "", err
	}
	return run(ctx, folder, "branch", "--show-current")
}

func (c *Checkouts) RemoveWorktree(ctx context.Context, folder string) error {
	main, err := mainCheckout(ctx, folder)
	if err != nil {
		return err
	}
	_, err = program.Output(ctx, inside(main, addLimit, "worktree", "remove", folder))
	return err
}

// answers runs a git command that says yes or no with its exit code.
func answers(ctx context.Context, folder string, args ...string) (bool, error) {
	call := inside(folder, localLimit, args...)
	result, err := program.Run(ctx, call)
	if err != nil {
		return false, err
	}
	if result.ExitCode > 1 {
		return false, program.Failure(call, result)
	}
	return result.ExitCode == 0, nil
}
