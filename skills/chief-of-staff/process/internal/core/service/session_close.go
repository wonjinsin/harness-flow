package service

import (
	"context"
	"strings"
	"time"

	"cos/internal/core/domain"
	inport "cos/internal/core/port/in"
	"cos/internal/core/port/in/command"
	outport "cos/internal/core/port/out"
	"cos/internal/pkg/apperror"
)

func (s *SessionService) Close(ctx context.Context, cmd command.CloseCommand, closed inport.Closed) error {
	ids, panes, err := s.resolve(ctx, cmd.Caller, cmd.Targets)
	if err != nil {
		return err
	}
	for i, id := range ids {
		if err := s.closeOne(ctx, id, panes.Find(id)); err != nil {
			return apperror.Fail("still_open", "%s; still open: %s", err, strings.Join(ids[i:], " "))
		}
		closed(id)
	}
	return nil
}

// closeOne remembers what it takes to resume the session before its pane is gone.
func (s *SessionService) closeOne(ctx context.Context, paneID string, pane *domain.Pane) error {
	err := s.sessionRepository.Update(ctx, func(ledger *domain.Ledger) error {
		if session := ledger.Find(paneID); session != nil {
			session.Close(pane, time.Now())
		}
		return nil
	})
	if err != nil || pane == nil {
		return err
	}
	return s.terminal.ClosePane(ctx, paneID)
}

// resolve turns numbers of the board and pane IDs into pane IDs, with the panes as they are now.
func (s *SessionService) resolve(ctx context.Context, caller string,
	targets []string) ([]string, domain.Panes, error) {
	ledger, err := s.sessionProvider.Load(ctx)
	if err != nil {
		return nil, nil, err
	}
	panes, err := s.terminal.Panes(ctx)
	if err != nil {
		return nil, nil, err
	}
	seats, err := s.seats(ctx, ledger, panes, caller)
	if err != nil {
		return nil, nil, err
	}
	ids, err := ledger.Resolve(targets, seats)
	return ids, panes, err
}

func (s *SessionService) Reopen(ctx context.Context, cmd command.ReopenCommand, opened inport.Opened) error {
	ledger, err := s.sessionProvider.Load(ctx)
	if err != nil {
		return err
	}
	panes, err := s.terminal.Panes(ctx)
	if err != nil {
		return err
	}
	session, err := ledger.Closed(cmd.PaneID, panes)
	if err != nil {
		return err
	}
	if err := s.restoreWorktree(ctx, session); err != nil {
		return err
	}
	session, _, err = s.place(ctx, cmd.Caller, func(ledger *domain.Ledger, panes domain.Panes) (*domain.Session, error) {
		return ledger.Closed(cmd.PaneID, panes)
	})
	if err != nil {
		return err
	}
	opened(session.PaneID, "")
	return s.resume(ctx, session, domain.Choice{})
}

// resume starts the conversation again. When it does not start the pane stays: Claude may be asking there.
func (s *SessionService) resume(ctx context.Context, session *domain.Session, choice domain.Choice) error {
	err := s.start(ctx, session, choice)
	if err == nil || apperror.Has(err, outport.ShellBusy) {
		return err
	}
	return apperror.Fail("not_resumed", "%s; Claude may be asking how to resume: answer it in %s", err, session.PaneID)
}

func (s *SessionService) Focus(ctx context.Context, cmd command.FocusCommand) error {
	ids, _, err := s.resolve(ctx, cmd.Caller, []string{cmd.Target})
	if err != nil {
		return err
	}
	if cmd.IsReleased {
		if err := s.terminal.PressEscape(ctx, cmd.Caller); err != nil {
			return err
		}
	}
	return s.terminal.Focus(ctx, ids[0])
}
