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

// Others returns the panes with a Claude that is neither on the board nor the main session.
func (l *Ledger) Others(panes Panes) Panes {
	others := Panes{}
	for _, p := range panes {
		if p.Agent == claude && p.ID != l.MainPane && l.Find(p.ID) == nil {
			others = append(others, p)
		}
	}
	return others
}

// CheckNew returns the pane of a session that can be added, or why it cannot be.
func (l *Ledger) CheckNew(paneID string, panes Panes) (*Pane, error) {
	if pane := l.Others(panes).Find(paneID); pane != nil {
		return pane, nil
	}
	switch {
	case paneID == l.MainPane:
		return nil, apperror.Fail("main_session", "%s is the main session", paneID)
	case l.Find(paneID) != nil:
		return nil, apperror.Fail("on_board", "%s is on the board already", paneID)
	}
	return nil, apperror.Fail("no_claude", "no Claude runs in %s", paneID)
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

// Dismiss takes an added session off the board and leaves its pane alone.
func (l *Ledger) Dismiss(paneID string) error {
	if s := l.Find(paneID); s != nil && !s.isGuest() {
		return apperror.Fail("opened_by_cos", "cos opened %s: close it instead", paneID)
	}
	l.Remove(paneID)
	return nil
}
