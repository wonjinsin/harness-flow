package service

import (
	"context"
	"time"

	"cos/internal/core/domain"
	inport "cos/internal/core/port/in"
	"cos/internal/core/port/in/command"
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
		s.dropWorktree(context.WithoutCancel(ctx), tree)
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
	ledger, screen, err := s.current(ctx)
	if err != nil {
		return tree, false, err
	}
	closed, err := ledger.WorkOn(cmd.Repo, cmd.Branch, screen.Panes, time.Now())
	if err != nil {
		return tree, false, err
	}
	if closed != nil {
		tree = closed.Worktree(repoFolder)
	}
	isMade, err := s.useWorktree(ctx, ledger, tree)
	return tree, isMade, err
}

// useWorktree makes the worktree, or takes the one that cos made for the branch before. It reports which.
func (s *SessionService) useWorktree(ctx context.Context, ledger *domain.Ledger, tree domain.Worktree) (bool, error) {
	if !s.checkouts.HasCheckout(ctx, tree.Folder) {
		return true, s.checkouts.AddWorktree(ctx, tree)
	}
	isOurs, err := s.checkouts.IsOurs(ctx, tree.Folder)
	if err != nil {
		return false, err
	}
	return false, ledger.CheckWorktree(tree, isOurs)
}

// dropWorktree removes a new worktree that no session came to use. One that cannot go stays, as its files matter more.
func (s *SessionService) dropWorktree(ctx context.Context, tree domain.Worktree) {
	ledger, err := s.sessionProvider.Load(ctx)
	if err == nil && !ledger.MadeWorktree(tree.Folder) {
		_ = s.checkouts.RemoveWorktree(ctx, tree.Folder)
	}
}

// restoreWorktree brings back the worktree of a closed session.
func (s *SessionService) restoreWorktree(ctx context.Context, ledger *domain.Ledger, session *domain.Session) error {
	if !session.HasWorktree() {
		return nil
	}
	repoFolder, err := s.checkouts.Find(ctx, session.Repo)
	if err != nil {
		return err
	}
	_, err = s.useWorktree(ctx, ledger, session.Worktree(repoFolder))
	return err
}

// cleanWorktree removes the worktree of a session that closed long ago, unless files would be lost with it. The
// branch is remembered first, as the session may have changed it. What fails is tried again at the next check.
func (s *SessionService) cleanWorktree(ctx context.Context, stale *domain.Session, panes domain.Panes) error {
	if isOurs, err := s.checkouts.IsOurs(ctx, stale.Folder); err != nil || !isOurs {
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
