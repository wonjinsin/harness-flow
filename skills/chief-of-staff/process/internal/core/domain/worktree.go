package domain

import (
	"path"
	"slices"
	"strings"
	"time"

	"cos/internal/pkg/apperror"
)

// WorktreesFolder is where a repository keeps its worktrees.
const WorktreesFolder = ".worktrees"

// Worktree is a checkout of one branch for one session, inside the repository.
type Worktree struct {
	RepoFolder string
	Folder     string
	Branch     string
}

func NewWorktree(repoFolder, branch string) Worktree {
	folder := path.Join(repoFolder, WorktreesFolder, strings.ReplaceAll(branch, "/", "-"))
	return Worktree{RepoFolder: repoFolder, Folder: folder, Branch: branch}
}

// NewWork makes a session that works in a worktree of its own.
func NewWork(repo, title string, tree Worktree, now time.Time) *Session {
	s := NewSession(Work, repo, title, now)
	s.Folder, s.Branch, s.Stage = tree.Folder, tree.Branch, Design
	return s
}

// HasWorktree reports whether the session works in a worktree of its own, which can be gone while it is closed.
func (s *Session) HasWorktree() bool { return s.Branch != "" }

// Worktree returns the checkout to make again when it is gone.
func (s *Session) Worktree() Worktree {
	return Worktree{RepoFolder: path.Dir(path.Dir(s.Folder)), Folder: s.Folder, Branch: s.Branch}
}

// WorktreeOf returns the newest session that has the worktree in the folder; nil means that none has.
func (l *Ledger) WorktreeOf(folder string) *Session {
	for _, s := range slices.Backward(l.Sessions) {
		if s.HasWorktree() && s.Folder == folder {
			return s
		}
	}
	return nil
}

// CheckWorktree refuses a folder that is there already, unless cos made it, for the branch. The names of two branches
// can lead to one folder, and the newest session that has it says whose it is.
func (l *Ledger) CheckWorktree(tree Worktree, isOurs bool) error {
	session := l.WorktreeOf(tree.Folder)
	if !isOurs || session == nil {
		return apperror.Fail("not_ours", "%s is there already and cos did not make it", tree.Folder)
	}
	if session.Branch != tree.Branch {
		return apperror.Fail("other_branch", "%s is the worktree of %s", tree.Folder, session.Branch)
	}
	return nil
}

// WorkOn returns the closed session that goes on with the branch; nil means that a new one starts.
func (l *Ledger) WorkOn(repo, branch string, panes Panes, now time.Time) (*Session, error) {
	open, closed := l.last(panes, now, func(s *Session) bool { return s.Repo == repo && s.Branch == branch })
	if open != nil {
		return nil, apperror.Fail("already_works", "%s already works on %s in %s", open.PaneID, branch, repo)
	}
	return closed, nil
}

// StaleWork returns the sessions whose worktree can go: closed for three days, and no newer session has it.
func (l *Ledger) StaleWork(panes Panes, now time.Time) Sessions {
	used := map[string]bool{}
	for _, s := range l.Sessions {
		if panes.Find(s.PaneID) != nil || s.isRecent(now) {
			used[s.Folder] = true
		}
	}
	stale := Sessions{}
	for _, s := range slices.Backward(l.Sessions) {
		if s.HasWorktree() && !used[s.Folder] {
			stale = append(stale, s)
			used[s.Folder] = true
		}
	}
	return stale
}
