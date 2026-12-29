package git_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"cos/internal/adapter/out/checkout/git"
	"cos/internal/core/domain"
	"cos/internal/pkg/apperror"
)

var ctx = context.Background()

func run(t *testing.T, folder string, args ...string) string {
	t.Helper()
	identity := []string{"-C", folder, "-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"}
	output, err := exec.Command("git", append(identity, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %s", args, output)
	}
	return strings.TrimSpace(string(output))
}

func commit(t *testing.T, folder, name string) string {
	t.Helper()
	if err := os.WriteFile(filepath.Join(folder, name), []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	run(t, folder, "add", name)
	run(t, folder, "commit", "-q", "-m", name)
	return run(t, folder, "rev-parse", "HEAD")
}

// clone returns a repository whose origin is a second one, both on the branch trunk.
func clone(t *testing.T) (origin, repo string) {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	origin, repo = root+"/origin", root+"/api"
	run(t, root, "init", "-q", "-b", "trunk", origin)
	commit(t, origin, "first")
	run(t, root, "clone", "-q", origin, repo)
	return origin, repo
}

func TestCheckouts_CountUncommitted(t *testing.T) {
	t.Parallel()
	_, repo := clone(t)
	for _, name := range []string{"new", "first"} {
		if err := os.WriteFile(filepath.Join(repo, name), []byte("changed\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if count, err := newCheckouts(repo).CountUncommitted(ctx, repo); err != nil || count != 2 {
		t.Errorf("CountUncommitted() = %d, %v; want 2", count, err)
	}
}

func newCheckouts(repo string) *git.Checkouts { return git.NewCheckouts(filepath.Dir(repo), repo) }

func addWorktree(t *testing.T, repo, branch string) domain.Worktree {
	t.Helper()
	tree := domain.NewWorktree(repo, branch)
	if err := newCheckouts(repo).AddWorktree(ctx, tree); err != nil {
		t.Fatal(err)
	}
	return tree
}

func TestCheckouts_AddWorktree(t *testing.T) {
	t.Parallel()
	t.Run("ticket works in a worktree of its own from the newest commit", func(t *testing.T) {
		origin, repo := clone(t)
		newest := commit(t, origin, "second")
		tree := addWorktree(t, repo, "fix/login")
		if got := run(t, tree.Folder, "rev-parse", "HEAD"); got != newest {
			t.Errorf("starts at %s; want %s", got, newest)
		}
		if got := run(t, tree.Folder, "branch", "--show-current"); got != "fix/login" {
			t.Errorf("on branch %s", got)
		}
		if got := run(t, repo, "config", "--default", "none", "branch.fix/login.merge"); got != "none" {
			t.Errorf("a push would go to %s", got)
		}
	})
	t.Run("ticket keeps its worktree out of the status of the checkout", func(t *testing.T) {
		_, repo := clone(t)
		addWorktree(t, repo, "a")
		addWorktree(t, repo, "b")
		if got := run(t, repo, "status", "--porcelain"); got != "" {
			t.Errorf("status %q", got)
		}
		text, _ := os.ReadFile(repo + "/.git/info/exclude")
		if got := strings.Count(string(text), "/.worktrees/"); got != 1 {
			t.Errorf("excluded %d times", got)
		}
	})
	t.Run("a branch that is there already is checked out as it is", func(t *testing.T) {
		_, repo := clone(t)
		tree := addWorktree(t, repo, "fix")
		own := commit(t, tree.Folder, "own")
		run(t, repo, "worktree", "remove", tree.Folder)
		addWorktree(t, repo, "fix")
		if got := run(t, tree.Folder, "rev-parse", "HEAD"); got != own {
			t.Errorf("at %s; want %s", got, own)
		}
	})
	t.Run("a branch that only the origin has goes on from there", func(t *testing.T) {
		origin, repo := clone(t)
		run(t, origin, "switch", "-q", "-c", "fix")
		own := commit(t, origin, "own")
		run(t, origin, "switch", "-q", "trunk")
		tree := addWorktree(t, repo, "fix")
		if got := run(t, tree.Folder, "rev-parse", "HEAD"); got != own {
			t.Errorf("at %s; want %s", got, own)
		}
	})
	t.Run("what is no branch name is refused", func(t *testing.T) {
		_, repo := clone(t)
		for _, branch := range []string{"", "a..b", "-d", "a b", "@{-1}"} {
			err := newCheckouts(repo).AddWorktree(ctx, domain.NewWorktree(repo, branch))
			if !apperror.Has(err, "bad_branch") {
				t.Errorf("%q: error %v", branch, err)
			}
		}
	})
	t.Run("a branch that is checked out elsewhere is told", func(t *testing.T) {
		_, repo := clone(t)
		err := newCheckouts(repo).AddWorktree(ctx, domain.NewWorktree(repo, "trunk"))
		if err == nil || !strings.Contains(err.Error(), "fatal: 'trunk' is already") {
			t.Errorf("error %v", err)
		}
	})
	t.Run("a worktree whose folder was deleted by hand is made again", func(t *testing.T) {
		_, repo := clone(t)
		tree := addWorktree(t, repo, "fix")
		if err := os.RemoveAll(tree.Folder); err != nil {
			t.Fatal(err)
		}
		addWorktree(t, repo, "fix")
		if got := run(t, tree.Folder, "branch", "--show-current"); got != "fix" {
			t.Errorf("on branch %s", got)
		}
	})
	t.Run("a worktree that fails halfway is not left behind", func(t *testing.T) {
		_, repo := clone(t)
		hooks := t.TempDir()
		if err := os.WriteFile(hooks+"/post-checkout", []byte("#!/bin/sh\nexit 3\n"), 0o700); err != nil {
			t.Fatal(err)
		}
		run(t, repo, "config", "core.hooksPath", hooks)
		tree := domain.NewWorktree(repo, "fix")
		if err := newCheckouts(repo).AddWorktree(ctx, tree); err == nil || newCheckouts(repo).HasCheckout(ctx, tree.Folder) {
			t.Errorf("error %v; the worktree is there", err)
		}
	})
	t.Run("a worktree that is there already stays", func(t *testing.T) {
		_, repo := clone(t)
		tree := addWorktree(t, repo, "fix")
		if err := newCheckouts(repo).AddWorktree(ctx, tree); err == nil || !newCheckouts(repo).HasCheckout(ctx, tree.Folder) {
			t.Errorf("error %v; the worktree is gone", err)
		}
	})
	t.Run("a worktree that another cos makes while the origin is asked stays", func(t *testing.T) {
		_, repo := clone(t)
		tree := domain.NewWorktree(repo, "fix")
		// git runs this for every question to the origin, which is when the other one is faster.
		faster := filepath.Join(t.TempDir(), "upload-pack")
		script := "#!/bin/sh\n[ -e " + tree.Folder + " ] || env -u GIT_DIR git -C " + repo +
			" worktree add --quiet --no-track -b fix " + tree.Folder + " trunk >&2\nexec git-upload-pack \"$@\"\n"
		if err := os.WriteFile(faster, []byte(script), 0o700); err != nil {
			t.Fatal(err)
		}
		run(t, repo, "config", "remote.origin.uploadpack", faster)
		err := newCheckouts(repo).AddWorktree(ctx, tree)
		if !apperror.Has(err, "worktree_there") || !newCheckouts(repo).HasCheckout(ctx, tree.Folder) {
			t.Errorf("error %v; the worktree of the other one is gone", err)
		}
	})
	t.Run("an origin that cannot be reached is a failure", func(t *testing.T) {
		origin, repo := clone(t)
		if err := os.RemoveAll(origin); err != nil {
			t.Fatal(err)
		}
		tree := domain.NewWorktree(repo, "fix")
		if err := newCheckouts(repo).AddWorktree(ctx, tree); err == nil || newCheckouts(repo).HasCheckout(ctx, tree.Folder) {
			t.Errorf("error %v", err)
		}
	})
}

func TestCheckouts_IsOurs(t *testing.T) {
	t.Parallel()
	isOurs := func(t *testing.T, repo, folder string) bool {
		t.Helper()
		is, err := newCheckouts(repo).IsOurs(ctx, folder)
		if err != nil {
			t.Fatal(err)
		}
		return is
	}
	_, repo := clone(t)
	tree := addWorktree(t, repo, "fix")
	if !isOurs(t, repo, tree.Folder) {
		t.Error("a worktree that cos made is not ours")
	}
	if got := run(t, tree.Folder, "status", "--porcelain", "--ignored"); got != "" {
		t.Errorf("the mark shows in the status: %q", got)
	}
	run(t, repo, "worktree", "remove", tree.Folder)
	if isOurs(t, repo, tree.Folder) {
		t.Error("a worktree that is gone is ours")
	}
	run(t, repo, "worktree", "add", "--quiet", tree.Folder, "fix")
	if isOurs(t, repo, tree.Folder) {
		t.Error("a worktree that someone made anew in the same place is ours")
	}
	if isOurs(t, repo, repo) {
		t.Error("the main checkout is ours")
	}
}

func TestCheckouts_RemoveWorktree(t *testing.T) {
	t.Parallel()
	branchOf := func(t *testing.T, repo string, tree domain.Worktree) string {
		t.Helper()
		branch, err := newCheckouts(repo).RemovableBranch(ctx, tree.Folder)
		if err != nil {
			t.Fatal(err)
		}
		return branch
	}
	t.Run("a clean worktree goes and its branch stays", func(t *testing.T) {
		_, repo := clone(t)
		tree := addWorktree(t, repo, "fix")
		run(t, tree.Folder, "switch", "-q", "-c", "renamed")
		if got := branchOf(t, repo, tree); got != "renamed" {
			t.Errorf("branch %q", got)
		}
		if err := newCheckouts(repo).RemoveWorktree(ctx, tree.Folder); err != nil {
			t.Fatal(err)
		}
		if newCheckouts(repo).HasCheckout(ctx, tree.Folder) || run(t, repo, "branch", "--list", "renamed") == "" {
			t.Error("the folder stayed or the branch went")
		}
	})
	t.Run("a worktree that would lose work is kept", func(t *testing.T) {
		_, repo := clone(t)
		untracked, ignored, detached := addWorktree(t, repo, "a"), addWorktree(t, repo, "b"), addWorktree(t, repo, "c")
		if err := os.WriteFile(untracked.Folder+"/new", nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(repo+"/.git/info/exclude", []byte("/.worktrees/\nplan.md\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(ignored.Folder+"/plan.md", nil, 0o600); err != nil {
			t.Fatal(err)
		}
		run(t, detached.Folder, "switch", "-q", "--detach")
		for _, tree := range []domain.Worktree{untracked, ignored, detached} {
			if got := branchOf(t, repo, tree); got != "" {
				t.Errorf("%s can go with its branch %q", tree.Folder, got)
			}
		}
		if err := newCheckouts(repo).RemoveWorktree(ctx, untracked.Folder); err == nil {
			t.Error("the removal was forced")
		}
	})
	t.Run("new files count also where git is told not to show them", func(t *testing.T) {
		_, repo := clone(t)
		run(t, repo, "config", "status.showUntrackedFiles", "no")
		tree := addWorktree(t, repo, "fix")
		if err := os.WriteFile(tree.Folder+"/new", nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if got := branchOf(t, repo, tree); got != "" {
			t.Errorf("it can go with its branch %q", got)
		}
		if count, err := newCheckouts(repo).CountUncommitted(ctx, tree.Folder); err != nil || count != 1 {
			t.Errorf("CountUncommitted() = %d, %v; want 1", count, err)
		}
		if err := newCheckouts(repo).RemoveWorktree(ctx, tree.Folder); err == nil {
			t.Error("the new file is gone")
		}
	})
}

func TestCheckouts_RepoOf(t *testing.T) {
	t.Parallel()
	origin, repo := clone(t)
	checkRepo := func(t *testing.T, folder, want string) {
		t.Helper()
		if err := os.MkdirAll(folder, 0o700); err != nil {
			t.Fatal(err)
		}
		if name, err := newCheckouts(repo).RepoOf(ctx, folder); err != nil || name != want {
			t.Errorf("RepoOf(%s) = %s, %v; want %s", folder, name, err, want)
		}
	}
	t.Run("a folder below the top belongs to the repository", func(t *testing.T) {
		checkRepo(t, repo+"/docs", "api")
	})
	t.Run("a worktree belongs to the repository that it is of", func(t *testing.T) {
		checkRepo(t, addWorktree(t, repo, "fix").Folder+"/docs", "api")
	})
	t.Run("a submodule is a repository of its own", func(t *testing.T) {
		run(t, repo, "-c", "protocol.file.allow=always", "submodule", "add", "-q", origin, "libs/shared")
		checkRepo(t, repo+"/libs/shared", "shared")
	})
	t.Run("a folder in no repository stands for itself", func(t *testing.T) {
		checkRepo(t, filepath.Dir(repo)+"/notes", "notes")
	})
	t.Run("a git that does not answer is no folder without a repository", func(t *testing.T) {
		stopped, cancel := context.WithCancel(ctx)
		cancel()
		if name, err := newCheckouts(repo).RepoOf(stopped, repo); err == nil {
			t.Errorf("RepoOf() = %s", name)
		}
	})
}

func TestCheckouts_IsWithin(t *testing.T) {
	t.Parallel()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(root+"/api/fix/docs", 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(root+"/api", root+"/link"); err != nil {
		t.Fatal(err)
	}
	for name, one := range map[string]struct {
		folder, top string
		want        bool
	}{
		"the top itself is within":                     {"/api/fix", "/api/fix", true},
		"a folder below the top is within":             {"/api/fix/docs", "/api/fix", true},
		"a top behind a link is the same place":        {"/api/fix/docs", "/link/fix", true},
		"a folder behind a link is the same place":     {"/link/fix", "/api/fix", true},
		"a folder above the top is outside":            {"/api", "/api/fix", false},
		"a folder whose name goes on is outside":       {"/api/fix-2", "/api/fix", false},
		"a folder that is gone is where its name says": {"/api/fix/gone", "/api/fix", true},
	} {
		t.Run(name, func(t *testing.T) {
			if got := newCheckouts(root).IsWithin(ctx, root+one.folder, root+one.top); got != one.want {
				t.Errorf("IsWithin(%s, %s) = %v", one.folder, one.top, got)
			}
		})
	}
	t.Run("a pane without a folder is nowhere", func(t *testing.T) {
		if newCheckouts(root).IsWithin(ctx, "", root) {
			t.Error("it is within")
		}
	})
}
