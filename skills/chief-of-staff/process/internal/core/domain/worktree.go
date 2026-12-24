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
func (s *Session) Worktree(repoFolder string) Worktree {
	return Worktree{RepoFolder: repoFolder, Folder: s.Folder, Branch: s.Branch}
}

// MadeWorktree reports whether cos made the worktree in the folder.
func (l *Ledger) MadeWorktree(folder string) bool {
	return slices.ContainsFunc(l.Sessions, func(s *Session) bool { return s.HasWorktree() && s.Folder == folder })
}

// WorkOn returns the closed session that goes on with the branch; nil means that a new one starts.
func (l *Ledger) WorkOn(repo, branch string, panes Panes, now time.Time) (*Session, error) {
	open, closed := l.last(panes, now, func(s *Session) bool { return s.Repo == repo && s.Branch == branch })
	if open != nil {
		return nil, apperror.Fail("already_works", "%s already works on %s in %s", open.PaneID, branch, repo)
	}
	return closed, nil
}

// StaleWork returns the sessions whose worktree can go: closed for three days, and no newer session uses it.
func (l *Ledger) StaleWork(panes Panes, now time.Time) Sessions {
	used := map[string]bool{}
	for _, s := range l.Sessions {
		if panes.Find(s.PaneID) != nil || s.isRecent(now) {
			used[s.Folder] = true
		}
	}
	stale := Sessions{}
	for _, s := range l.Sessions {
		if s.HasWorktree() && !used[s.Folder] {
			stale = append(stale, s)
		}
	}
	return stale
}
