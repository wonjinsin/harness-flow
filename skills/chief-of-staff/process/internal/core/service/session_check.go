package service

import (
	"cmp"
	"context"
	"time"

	"cos/internal/core/domain"
	"cos/internal/core/port/in/command"
	"cos/internal/pkg/apperror"
)

func (s *SessionService) Check(ctx context.Context) (*domain.Checkup, error) {
	ledger, screen, err := s.current(ctx)
	if err != nil {
		return nil, err
	}
	howToReport, err := s.ruleProvider.Text(ctx, domain.Added)
	if err != nil {
		return nil, err
	}
	checkup, found := &domain.Checkup{}, domain.Pulls{}
	if urls := ledger.PullsToAsk(screen.Panes, time.Now()); len(urls) > 0 {
		found, checkup.Failure = s.pullProvider.Look(ctx, urls)
	}
	uncommitted := s.countUncommitted(ctx, ledger, screen.Panes)
	repos := s.locateGuests(ctx, ledger, screen.Panes)
	err = s.sessionRepository.Update(ctx, func(ledger *domain.Ledger) error {
		// Sessions may have opened or closed while GitHub was asked.
		if screen, err = s.terminal.Screen(ctx); err != nil {
			return err
		}
		now := time.Now()
		ledger.Notice(screen.Panes, now)
		for _, session := range ledger.Sessions {
			session.Look(found, now)
			if count, isCounted := uncommitted[session.PaneID]; isCounted {
				session.Uncommitted = count
			}
			session.Repo = cmp.Or(repos[session.PaneID], session.Repo)
		}
		checkup.News = ledger.Reports(screen.Panes, howToReport)
		if checkup.Failure == nil {
			checkup.News = append(checkup.News, ledger.News(screen.Panes, now)...)
			checkup.Late = ledger.Late(screen.Panes, now)
		}
		return nil
	})
	return checkup, err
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

// locateGuests returns the repositories that added sessions are in, by pane: the user can start Claude in another one
// there. One that cannot be read is left out.
func (s *SessionService) locateGuests(ctx context.Context, ledger *domain.Ledger,
	panes domain.Panes) map[string]string {
	repos := map[string]string{}
	for _, pane := range ledger.Guests(panes) {
		if repo, err := s.checkouts.RepoOf(ctx, pane.Folder); err == nil {
			repos[pane.ID] = repo
		}
	}
	return repos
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
