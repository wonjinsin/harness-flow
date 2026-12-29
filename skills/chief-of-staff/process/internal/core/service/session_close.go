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
	ledger, screen, err := s.current(ctx)
	if err != nil {
		return err
	}
	ids, err := ledger.ResolveOurs(cmd.Targets, ledger.Seats(screen, cmd.Caller))
	if err != nil {
		return err
	}
	for i, id := range ids {
		if err := s.closeOne(ctx, id, screen.Panes.Find(id)); err != nil {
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

// resolve turns a number of the board or a pane ID into a pane ID.
func (s *SessionService) resolve(ctx context.Context, caller, target string) (string, error) {
	ledger, screen, err := s.current(ctx)
	if err != nil {
		return "", err
	}
	ids, err := ledger.Resolve([]string{target}, ledger.Seats(screen, caller))
	if err != nil {
		return "", err
	}
	return ids[0], nil
}

func (s *SessionService) Reopen(ctx context.Context, cmd command.ReopenCommand, opened inport.Opened) error {
	ledger, screen, err := s.current(ctx)
	if err != nil {
		return err
	}
	session, err := ledger.Closed(cmd.PaneID, screen.Panes)
	if err != nil {
		return err
	}
	if err := s.restoreWorktree(ctx, ledger, session); err != nil {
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
	if err == nil {
		return nil
	}
	if apperror.Has(err, outport.ShellBusy) {
		return apperror.Fail(outport.ShellBusy, "%s; Claude is not running in %s: close it and reopen it", err,
			session.PaneID)
	}
	return apperror.Fail("not_resumed", "%s; Claude may be asking how to resume: answer it in %s", err, session.PaneID)
}

func (s *SessionService) Focus(ctx context.Context, cmd command.FocusCommand) error {
	paneID, err := s.resolve(ctx, cmd.Caller, cmd.Target)
	if err != nil {
		return err
	}
	if cmd.IsReleased {
		if err := s.terminal.PressEscape(ctx, cmd.Caller); err != nil {
			return err
		}
	}
	return s.terminal.Focus(ctx, paneID)
}
