package domain

import (
	"cmp"
	"slices"
	"time"

	"cos/internal/pkg/apperror"
)

const claude = "claude"

// NewAdded makes a session of the Claude that the user opened in the pane.
func NewAdded(pane *Pane, repo, title string, now time.Time) *Session {
	s := NewSession(Added, repo, cmp.Or(title, pane.Title), now)
	s.Meet(pane)
	return s
}

func (s *Session) isGuest() bool { return kinds[s.Kind].isGuest }

// Others returns the panes of the sessions that can be added.
func (l *Ledger) Others(panes Panes) Panes {
	others := Panes{}
	for _, p := range panes {
		if _, err := l.CheckNew(p.ID, panes); err == nil {
			others = append(others, p)
		}
	}
	return others
}

// CheckNew returns the pane of a session that can be added, or why it cannot be.
func (l *Ledger) CheckNew(paneID string, panes Panes) (*Pane, error) {
	pane := panes.Find(paneID)
	switch {
	case paneID == l.MainPane:
		return nil, apperror.Fail("main_session", "%s is the main session", paneID)
	case l.Find(paneID) != nil:
		return nil, apperror.Fail("on_board", "%s is on the board already", paneID)
	case pane == nil || pane.Agent != claude:
		return nil, apperror.Fail("no_claude", "no Claude runs in %s", paneID)
	}
	return pane, nil
}

// CheckConversation refuses a conversation that cos can open again: Claude would then run on it twice.
func (l *Ledger) CheckConversation(pane *Pane, panes Panes, now time.Time) error {
	_, closed := l.last(panes, now, func(s *Session) bool { return s.SessionID == pane.SessionID })
	if closed == nil {
		return nil
	}
	return apperror.Fail("still_ours",
		"%s goes on with the session that cos closed in %s: end it there and run `cos reopen %s`",
		pane.ID, closed.PaneID, closed.PaneID)
}

// ResolveOurs is Resolve for what only a session that cos opened may go through.
func (l *Ledger) ResolveOurs(targets []string, seats Seats) ([]string, error) {
	ids, err := l.Resolve(targets, seats)
	if err != nil {
		return nil, err
	}
	if i := slices.IndexFunc(ids, func(id string) bool { return l.Find(id).isGuest() }); i >= 0 {
		return nil, notOurs(ids[i])
	}
	return ids, nil
}

func notOurs(paneID string) error {
	return apperror.Fail("not_ours", "cos did not open %s, it only follows it", paneID)
}

// BecomeMain makes the pane that of the main session, which is not on its own board.
func (l *Ledger) BecomeMain(paneID string) {
	l.MainPane = paneID
	if s := l.Find(paneID); s != nil && s.isGuest() {
		l.Remove(paneID)
	}
}

// Dismiss takes an added session off the board and leaves its pane alone.
func (l *Ledger) Dismiss(paneID string) error {
	if s := l.Find(paneID); s != nil && !s.isGuest() {
		return apperror.Fail("opened_by_cos", "cos opened %s: close it instead", paneID)
	}
	l.Remove(paneID)
	return nil
}
