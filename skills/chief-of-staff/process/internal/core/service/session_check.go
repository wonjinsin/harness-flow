package service

import (
	"context"
	"time"

	"cos/internal/core/domain"
	"cos/internal/core/port/in/command"
	"cos/internal/pkg/apperror"
)

func (s *SessionService) Check(ctx context.Context) (news, late domain.NewsList, err error) {
	ledger, err := s.sessionProvider.Load(ctx)
	if err != nil {
		return nil, nil, err
	}
	panes, err := s.terminal.Panes(ctx)
	if err != nil {
		return nil, nil, err
	}
	var found domain.Pulls
	if urls := ledger.PullsToAsk(panes, time.Now()); len(urls) > 0 {
		if found, err = s.pullProvider.Look(ctx, urls); err != nil {
			return nil, nil, err
		}
	}
	uncommitted := s.countUncommitted(ctx, ledger, panes)
	err = s.sessionRepository.Update(ctx, func(ledger *domain.Ledger) error {
		// Sessions may have opened or closed while GitHub was asked.
		if panes, err = s.terminal.Panes(ctx); err != nil {
			return err
		}
		now := time.Now()
		for _, session := range ledger.Sessions {
			if pane := panes.Find(session.PaneID); pane != nil {
				session.Meet(pane)
			}
			session.Look(found, now)
			if count, isCounted := uncommitted[session.PaneID]; isCounted {
				session.Uncommitted = count
			}
		}
		news, late = ledger.News(panes, now), ledger.Late(panes, now)
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	for _, session := range ledger.StaleWork(panes, time.Now()) {
		if err := s.cleanWorktree(ctx, session, panes); err != nil {
			return nil, nil, err
		}
	}
	return news, late, nil
}

// countUncommitted returns the files that open sessions have not committed, by pane. A worktree that cannot be read
// is left out.
func (s *SessionService) countUncommitted(ctx context.Context, ledger *domain.Ledger,
	panes domain.Panes) map[string]int {
	counts := map[string]int{}
	for _, session := range ledger.Sessions {
		if !session.HasWorktree() || panes.Find(session.PaneID) == nil {
			continue
		}
		if count, err := s.checkouts.CountUncommitted(ctx, session.Folder); err == nil {
			counts[session.PaneID] = count
		}
	}
	return counts
}

func (s *SessionService) Told(ctx context.Context, cmd command.ToldCommand) error {
	return s.sessionRepository.Update(ctx, func(ledger *domain.Ledger) error {
		session := ledger.Find(cmd.PaneID)
		if session == nil {
			return apperror.Fail("not_ours", "cos did not open %s", cmd.PaneID)
		}
		session.MarkTold(cmd.NeedIDs, time.Now())
		return nil
	})
}
