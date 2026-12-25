package service

import (
	"context"
	"slices"
	"strings"
	"time"

	"cos/internal/core/domain"
	"cos/internal/pkg/apperror"
)

func (s *SessionService) Clean(ctx context.Context) error {
	ledger, screen, err := s.current(ctx)
	if err != nil {
		return err
	}
	var kept []string
	for _, session := range ledger.StaleWork(screen.Panes, time.Now()) {
		if err := s.cleanWorktree(ctx, session, screen.Panes); err != nil {
			kept = append(kept, session.Folder+": "+err.Error())
		}
	}
	if len(kept) > 0 {
		return apperror.Fail("worktrees_kept", "cannot remove %s", strings.Join(kept, "; "))
	}
	return nil
}

// cleanWorktree removes the worktree of a session that closed long ago, unless files would be lost with it. The
// branch is remembered first, as the session may have changed it.
func (s *SessionService) cleanWorktree(ctx context.Context, stale *domain.Session, panes domain.Panes) error {
	if isOurs, err := s.checkouts.IsOurs(ctx, stale.Folder); err != nil || !isOurs {
		return err
	}
	branch, err := s.checkouts.RemovableBranch(ctx, stale.Folder)
	if err != nil || branch == "" {
		return err
	}
	isStale := false
	err = s.sessionRepository.Update(ctx, func(ledger *domain.Ledger) error {
		// The session may have been opened again since.
		still := ledger.StaleWork(panes, time.Now())
		i := slices.IndexFunc(still, func(session *domain.Session) bool { return session.PaneID == stale.PaneID })
		if i >= 0 {
			still[i].Branch, isStale = branch, true
		}
		return nil
	})
	if err != nil || !isStale {
		return err
	}
	return s.checkouts.RemoveWorktree(ctx, stale.Folder)
}
