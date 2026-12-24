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
	session, resumed, err := s.place(ctx, o.caller, o.choose)
	if err != nil {
		return err
	}
	opened(session.PaneID, resumed)
	if resumed != "" {
		err = s.resume(ctx, session, o.choice)
	} else if err = s.start(ctx, session, o.choice); err != nil {
		err = s.takeBack(ctx, session, err)
	}
	if err != nil {
		return err
	}
	return s.send(ctx, session, o.request)
}

// place makes a pane for the chosen session and returns the pane it had before, if any. The session is remembered
// before the lock is let go, so no pane is ever unknown.
func (s *SessionService) place(ctx context.Context, caller string, choose choose) (*domain.Session, string, error) {
	if caller == "" {
		return nil, "", apperror.Fail("no_pane", "run it in a herdr pane")
	}
	var session *domain.Session
	var before string
	err := s.sessionRepository.Update(ctx, func(ledger *domain.Ledger) error {
		panes, err := s.terminal.Panes(ctx)
		if err != nil {
			return err
		}
		if session, err = choose(ledger, panes); err != nil {
			return err
		}
		if err := ledger.CheckSeat(session, panes); err != nil {
			return err
		}
		mainID := ""
		if home := ledger.Home(panes, caller); home != nil {
			mainID = home.ID
		}
		paneID, err := s.newPane(ctx, panes, caller, mainID)
		if err != nil {
			return err
		}
		before = session.PaneID
		ledger.Seat(paneID, session, time.Now())
		return nil
	})
	return session, before, err
}

// newPane splits a tab of cos that has room, or makes the next tab, in the workspace of the caller.
func (s *SessionService) newPane(ctx context.Context, panes domain.Panes, caller, mainID string) (string, error) {
	home, err := s.terminal.Layout(ctx, caller)
	if err != nil {
		return "", err
	}
	tabs, err := s.terminal.Tabs(ctx, home.WorkspaceID)
	if err != nil {
		return "", err
	}
	for _, tab := range tabs {
		pane := panes.FirstIn(tab.ID)
		if !tab.IsOurs() || pane == nil {
			continue
		}
		layout, err := s.terminal.Layout(ctx, pane.ID)
		if err != nil {
			return "", err
		}
		if slot, ok := layout.FreeSlot(mainID); ok {
			return s.terminal.Split(ctx, slot)
		}
	}
	return s.terminal.NewTab(ctx, home.WorkspaceID, tabs.NewLabel())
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

func (s *SessionService) send(ctx context.Context, session *domain.Session, request string) error {
	if err := s.terminal.Prompt(ctx, session.PaneID, request); err != nil {
		return apperror.Wrap(err, "not_sent", "%s is open, but the request was not sent", session.PaneID)
	}
	return nil
}
