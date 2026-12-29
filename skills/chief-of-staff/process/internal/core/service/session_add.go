package service

import (
	"context"
	"time"

	"cos/internal/core/domain"
	"cos/internal/core/port/in/command"
)

func (s *SessionService) Add(ctx context.Context, cmd command.AddCommand) error {
	ledger, screen, err := s.current(ctx)
	if err != nil {
		return err
	}
	pane, err := ledger.CheckNew(cmd.PaneID, screen.Panes)
	if err != nil {
		return err
	}
	repo, folder := s.checkouts.Locate(ctx, pane.Folder)
	return s.sessionRepository.Update(ctx, func(ledger *domain.Ledger) error {
		// It may have been added since.
		if _, err := ledger.CheckNew(cmd.PaneID, screen.Panes); err != nil {
			return err
		}
		now := time.Now()
		if err := ledger.CheckConversation(pane, screen.Panes, now); err != nil {
			return err
		}
		session := domain.NewAdded(pane, repo, cmd.Title, now)
		session.Folder = folder
		ledger.Add(cmd.PaneID, session)
		return nil
	})
}

func (s *SessionService) Remove(ctx context.Context, cmd command.RemoveCommand) error {
	paneID, err := s.resolve(ctx, cmd.Caller, cmd.Target)
	if err != nil {
		return err
	}
	return s.sessionRepository.Update(ctx, func(ledger *domain.Ledger) error { return ledger.Dismiss(paneID) })
}

func (s *SessionService) Others(ctx context.Context) (domain.Panes, error) {
	ledger, screen, err := s.current(ctx)
	if err != nil {
		return nil, err
	}
	return ledger.Others(screen.Panes), nil
}
