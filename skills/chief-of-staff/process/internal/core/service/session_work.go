package service

import (
	"context"
	"time"

	"cos/internal/core/domain"
	inport "cos/internal/core/port/in"
	"cos/internal/core/port/in/command"
	"cos/internal/pkg/apperror"
)

func (s *SessionService) Work(ctx context.Context, cmd command.WorkCommand, opened inport.Opened) error {
	tree, isMade, err := s.prepareWorktree(ctx, cmd)
	if err != nil {
		return err
	}
	err = s.open(ctx, opening{
		caller: cmd.Caller,
		choose: func(ledger *domain.Ledger, panes domain.Panes) (*domain.Session, error) {
			now := time.Now()
			session, err := ledger.WorkOn(cmd.Repo, cmd.Branch, panes, now)
			if session == nil && err == nil {
				session = domain.NewWork(cmd.Repo, cmd.Title, tree, now)
			}
			return session, err
		},
		choice:  cmd.Choice,
		request: cmd.Request,
	}, opened)
	if err != nil && isMade {
		s.dropWorktree(ctx, tree)
	}
	return err
}

// prepareWorktree makes the worktree before a pane is taken, as it can take a minute and can fail.
func (s *SessionService) prepareWorktree(ctx context.Context, cmd command.WorkCommand) (domain.Worktree, bool, error) {
	repoFolder, err := s.checkouts.Find(ctx, cmd.Repo)
	if err != nil {
		return domain.Worktree{}, false, err
	}
	tree := domain.NewWorktree(repoFolder, cmd.Branch)
	ledger, err := s.sessionProvider.Load(ctx)
	if err != nil {
		return tree, false, err
	}
	panes, err := s.terminal.Panes(ctx)
	if err != nil {
		return tree, false, err
	}
	closed, err := ledger.WorkOn(cmd.Repo, cmd.Branch, panes, time.Now())
	if err != nil {
		return tree, false, err
	}
	if closed != nil {
		tree = closed.Worktree(repoFolder)
	}
	if !s.checkouts.HasCheckout(ctx, tree.Folder) {
		return tree, true, s.checkouts.AddWorktree(ctx, tree)
	}
	if !ledger.MadeWorktree(tree.Folder) {
		return tree, false, apperror.Fail("not_ours", "%s is there already and cos did not make it", tree.Folder)
	}
	return tree, false, nil
}

// dropWorktree removes a new worktree that no session came to use. One that cannot go stays, as its files matter more.
func (s *SessionService) dropWorktree(ctx context.Context, tree domain.Worktree) {
	ledger, err := s.sessionProvider.Load(ctx)
	if err == nil && !ledger.MadeWorktree(tree.Folder) {
		_ = s.checkouts.RemoveWorktree(ctx, tree.Folder)
	}
}

// restoreWorktree brings back the worktree of a closed session.
func (s *SessionService) restoreWorktree(ctx context.Context, session *domain.Session) error {
	if !session.HasWorktree() || s.checkouts.HasCheckout(ctx, session.Folder) {
		return nil
	}
	repoFolder, err := s.checkouts.Find(ctx, session.Repo)
	if err != nil {
		return err
	}
	return s.checkouts.AddWorktree(ctx, session.Worktree(repoFolder))
}

// cleanWorktree removes the worktree of a session that closed long ago, unless files would be lost with it. The
// branch is remembered first, as the session may have changed it. What fails is tried again at the next check.
func (s *SessionService) cleanWorktree(ctx context.Context, stale *domain.Session, panes domain.Panes) error {
	if !s.checkouts.HasCheckout(ctx, stale.Folder) {
		return nil
	}
	branch, err := s.checkouts.RemovableBranch(ctx, stale.Folder)
	if err != nil || branch == "" {
		return nil
	}
	isStale := false
	err = s.sessionRepository.Update(ctx, func(ledger *domain.Ledger) error {
		for _, session := range ledger.StaleWork(panes, time.Now()) {
			if session.PaneID == stale.PaneID {
				session.Branch, isStale = branch, true
			}
		}
		return nil
	})
	if err == nil && isStale {
		_ = s.checkouts.RemoveWorktree(ctx, stale.Folder)
	}
	return err
}
