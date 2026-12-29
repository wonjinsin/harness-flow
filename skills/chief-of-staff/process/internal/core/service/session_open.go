package service

import (
	"context"
	"time"

	"cos/internal/core/domain"
	inport "cos/internal/core/port/in"
	"cos/internal/core/port/in/command"
	"cos/internal/pkg/apperror"
)

func (s *SessionService) Ask(ctx context.Context, cmd command.AskCommand, opened inport.Opened) error {
	folder, err := s.checkouts.Find(ctx, cmd.Repo)
	if err != nil {
		return err
	}
	session := domain.NewSession(domain.Ask, cmd.Repo, cmd.Title, time.Now())
	session.Folder = folder
	return s.open(ctx, opening{
		caller:  cmd.Caller,
		choose:  func(*domain.Ledger, domain.Panes) (*domain.Session, error) { return session, nil },
		choice:  cmd.Choice,
		request: cmd.Request,
	}, opened)
}

// opening is one request that needs a session: who asks, which session gets it, and what that is told.
type opening struct {
	caller  string
	choose  choose
	choice  domain.Choice
	request string
}

// choose returns a new session, or a closed one to go on with, from what is remembered at that moment.
type choose func(*domain.Ledger, domain.Panes) (*domain.Session, error)

func (s *SessionService) open(ctx context.Context, o opening, opened inport.Opened) error {
	session, resumed, err := s.place(ctx, o.caller,
		func(ledger *domain.Ledger, panes domain.Panes) (*domain.Session, error) {
			session, err := o.choose(ledger, panes)
			if err == nil {
				ledger.MarkOpener(session, o.caller)
			}
			return session, err
		})
	if err != nil {
		return err
	}
	opened(session.PaneID, resumed)
	if resumed != "" {
		if err := s.resume(ctx, session, o.choice); err != nil {
			return notSent(session, err)
		}
	} else if err := s.start(ctx, session, o.choice); err != nil {
		// The start may have failed because cos was interrupted. The pane has to go all the same.
		return s.takeBack(context.WithoutCancel(ctx), session, err)
	}
	if err := s.terminal.Prompt(ctx, session.PaneID, o.request); err != nil {
		return notSent(session, err)
	}
	return nil
}

func notSent(session *domain.Session, why error) error {
	return apperror.Wrap(why, "not_sent", "%s is open, but the request was not sent", session.PaneID)
}

var errNoPane = apperror.Fail("no_pane", "run it in a herdr pane")

// place makes a pane for the chosen session and returns the pane it had before, if any. The session is remembered
// before the lock is let go, so no pane is ever unknown.
func (s *SessionService) place(ctx context.Context, caller string, choose choose) (*domain.Session, string, error) {
	if caller == "" {
		return nil, "", errNoPane
	}
	var session *domain.Session
	var before string
	err := s.sessionRepository.Update(ctx, func(ledger *domain.Ledger) error {
		screen, err := s.terminal.Screen(ctx)
		if err != nil {
			return err
		}
		from := screen.Panes.Find(caller)
		if from == nil {
			return errNoPane
		}
		if session, err = choose(ledger, screen.Panes); err != nil {
			return err
		}
		if err := session.CheckResume(screen.Panes); err != nil {
			return err
		}
		if err := ledger.CheckSeat(session, screen.Panes); err != nil {
			return err
		}
		paneID, err := s.newPane(ctx, screen, from.WorkspaceID, ledger.Home(screen.Panes, caller))
		if err != nil {
			return err
		}
		before = session.PaneID
		ledger.Seat(paneID, session, time.Now())
		return nil
	})
	return session, before, err
}

// newPane splits a tab of cos that has room, or makes the next tab.
func (s *SessionService) newPane(ctx context.Context, screen *domain.Screen, workspaceID string,
	home *domain.Pane) (string, error) {
	if slot, ok := screen.FreeSlot(workspaceID, home); ok {
		return s.terminal.Split(ctx, slot)
	}
	return s.terminal.NewTab(ctx, workspaceID, screen.NewLabel(workspaceID))
}

func (s *SessionService) start(ctx context.Context, session *domain.Session, choice domain.Choice) error {
	rulesPath, err := s.ruleProvider.Path(ctx, session.Kind)
	if err != nil {
		return err
	}
	return s.terminal.Start(ctx, session.Launch(rulesPath, choice))
}

// takeBack undoes a session whose Claude did not start, and returns why it did not.
func (s *SessionService) takeBack(ctx context.Context, session *domain.Session, why error) error {
	if err := s.terminal.ClosePane(ctx, session.PaneID); err != nil {
		return apperror.Fail("still_open", "%s; still open: %s", why, session.PaneID)
	}
	err := s.sessionRepository.Update(ctx, func(ledger *domain.Ledger) error {
		ledger.Remove(session.PaneID)
		return nil
	})
	if err != nil {
		return err
	}
	return why
}
