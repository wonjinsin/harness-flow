package domain

import (
	"slices"
	"time"

	"cos/internal/pkg/apperror"
)

// Ledger is every session that cos remembers, in the order they were opened.
type Ledger struct {
	Sessions Sessions
}

// Find returns the session of the pane; nil means that cos did not open the pane.
func (l *Ledger) Find(paneID string) *Session {
	for _, s := range l.Sessions {
		if s.PaneID == paneID {
			return s
		}
	}
	return nil
}

// Add gives the session its pane and remembers it as the newest one.
func (l *Ledger) Add(paneID string, session *Session) {
	session.PaneID = paneID
	l.Sessions = append(l.Sessions, session)
}

func (l *Ledger) Remove(paneID string) {
	l.Sessions = slices.DeleteFunc(l.Sessions, func(s *Session) bool { return s.PaneID == paneID })
}

// Open returns the panes of the sessions that are still there.
func (l *Ledger) Open(panes Panes) Panes {
	open := Panes{}
	for _, s := range l.Sessions {
		if pane := panes.Find(s.PaneID); pane != nil {
			open = append(open, pane)
		}
	}
	return open
}

// Home returns the pane of the main session. A session that cos opened is not the main one: nil then.
func (l *Ledger) Home(panes Panes, caller string) *Pane {
	if l.Find(caller) != nil {
		return nil
	}
	return panes.Find(caller)
}

// CheckSeat refuses one more session of the kind when every seat is taken.
func (l *Ledger) CheckSeat(session *Session, panes Panes) error {
	if !session.TakesSeat() {
		return nil
	}
	taken := 0
	for _, pane := range l.Open(panes) {
		if l.Find(pane.ID).TakesSeat() {
			taken++
		}
	}
	if taken >= seatLimit {
		return apperror.Fail("no_seat", "every slot is taken (%d), close a session first", seatLimit)
	}
	return nil
}

// Numbers gives every open session its place on the screen, so that a number names what the user sees there.
func (l *Ledger) Numbers(seats Seats) map[string]int {
	var ids []string
	for _, s := range l.Sessions {
		if _, isOpen := seats[s.PaneID]; isOpen {
			ids = append(ids, s.PaneID)
		}
	}
	slices.SortFunc(ids, func(a, b string) int {
		seatA, seatB := seats[a], seats[b]
		return slices.Compare(seatA[:], seatB[:])
	})
	numbers := make(map[string]int, len(ids))
	for i, id := range ids {
		numbers[id] = i + 1
	}
	return numbers
}

// Row is one line of the board. Number is 0 for a closed session.
type Row struct {
	Number  int
	Emoji   string
	State   string
	Session *Session
}

type Rows []*Row

// Observe takes in what the terminal shows and returns the board: open sessions by number, then the closed ones
// that can be resumed. A pane whose Claude is still starting only takes its number.
func (l *Ledger) Observe(panes Panes, seats Seats, now time.Time) Rows {
	numbers := l.Numbers(seats)
	open, closed := Rows{}, Rows{}
	for _, s := range l.Sessions {
		number, isOpen := numbers[s.PaneID]
		if !isOpen {
			if s.SessionID != "" && s.isRecent(now) {
				closed = append(closed, &Row{State: StateClosed, Session: s})
			}
			continue
		}
		if pane := panes.Find(s.PaneID); pane.Agent != "" {
			s.Observe(pane, now)
			open = append(open, &Row{Number: number, Emoji: pane.Emoji, State: s.State, Session: s})
		}
	}
	slices.SortFunc(open, func(a, b *Row) int { return a.Number - b.Number })
	return append(open, closed...)
}
