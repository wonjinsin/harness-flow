package domain

import (
	"cmp"
	"slices"
	"strconv"
	"time"

	"cos/internal/pkg/apperror"
	"cos/internal/pkg/oneline"
)

// Ledger is every session that cos remembers, in the order they were opened.
type Ledger struct {
	Sessions Sessions
	// MainPane is where the newest main session was opened.
	MainPane string
}

// Find returns the session of the pane; nil means that the pane is not on the board.
func (l *Ledger) Find(paneID string) *Session {
	for _, s := range l.Sessions {
		if s.PaneID == paneID {
			return s
		}
	}
	return nil
}

// Add remembers the session of the pane as the newest one.
func (l *Ledger) Add(paneID string, session *Session) {
	session.PaneID = paneID
	l.Sessions = append(l.Sessions, session)
}

// Seat gives the session a new pane. A session that is opened again moves there and is closed no more.
func (l *Ledger) Seat(paneID string, session *Session, now time.Time) {
	l.Sessions = slices.DeleteFunc(l.Sessions, func(s *Session) bool { return s == session })
	for _, s := range l.Sessions {
		if s.Opener != "" && s.Opener == session.PaneID {
			s.Opener = paneID
		}
	}
	session.ClosedAt, session.State, session.Why, session.Since = time.Time{}, "", "", now
	l.Add(paneID, session)
}

// MarkOpener remembers which session asked for this one: the one in the pane of the caller, if cos knows one there.
// The main session can run in a pane where another one was before.
func (l *Ledger) MarkOpener(session *Session, caller string) {
	session.Opener = ""
	if caller != l.MainPane && l.Find(caller) != nil {
		session.Opener = caller
	}
}

func (l *Ledger) Remove(paneID string) {
	l.Sessions = slices.DeleteFunc(l.Sessions, func(s *Session) bool { return s.PaneID == paneID })
}

// Notice takes in which panes are there, and the conversations in them. The user can close a pane without cos, so a
// session counts as closed from when its pane is first found gone.
func (l *Ledger) Notice(panes Panes, now time.Time) {
	for _, s := range l.Sessions {
		if pane := panes.Find(s.PaneID); pane != nil {
			s.ClosedAt = time.Time{}
			s.Meet(pane)
		} else {
			s.Close(nil, now)
		}
	}
}

// Home returns the pane of the main session. A session that cos opened is not the main one: nil then.
func (l *Ledger) Home(panes Panes, caller string) *Pane {
	if l.Find(caller) != nil {
		return nil
	}
	return panes.Find(caller)
}

// Seats returns where the open sessions are, as the user of the calling pane sees them.
func (l *Ledger) Seats(screen *Screen, caller string) Seats {
	seats, home := Seats{}, l.Home(screen.Panes, caller)
	for _, s := range l.Sessions {
		pane := screen.Panes.Find(s.PaneID)
		if pane == nil {
			continue
		}
		if tab := screen.Tabs.Find(pane.TabID); tab != nil {
			seats[pane.ID] = NewSeat(pane, home, tab.Number)
		}
	}
	return seats
}

// Closed returns the session to resume in a new pane.
func (l *Ledger) Closed(paneID string, panes Panes) (*Session, error) {
	s := l.Find(paneID)
	if s != nil && panes.Find(paneID) != nil {
		return nil, apperror.Fail("still_open", "%s is still open", paneID)
	}
	if s != nil && s.isGuest() {
		return nil, notOurs(paneID)
	}
	if s == nil || s.SessionID == "" {
		return nil, apperror.Fail("no_saved_session", "no saved session for %s", paneID)
	}
	return s, nil
}

// last returns the newest open and the newest closed session that has the work. Claude may have dropped an older
// conversation, so only one that was closed within three days counts.
func (l *Ledger) last(panes Panes, now time.Time, hasWork func(*Session) bool) (open, closed *Session) {
	for _, s := range l.Sessions {
		switch {
		case !hasWork(s):
		case panes.Find(s.PaneID) != nil:
			open = s
		case s.canResume(now):
			closed = s
		}
	}
	return open, closed
}

// Resolve turns numbers of the board and pane IDs into pane IDs, each once. One wrong target fails them all.
func (l *Ledger) Resolve(targets []string, seats Seats) ([]string, error) {
	numbers := map[string]string{}
	for id, number := range l.Numbers(seats) {
		numbers[strconv.Itoa(number)] = id
	}
	var ids []string
	for _, target := range targets {
		id := target
		if _, err := strconv.Atoi(target); err == nil {
			if id = numbers[target]; id == "" {
				return nil, apperror.Fail("no_number", "no open session has the number %s", target)
			}
		} else if l.Find(target) == nil {
			return nil, apperror.Fail("not_ours", "cos did not open %s", target)
		}
		if !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

// CheckSeat refuses one more session of the kind when every seat is taken.
func (l *Ledger) CheckSeat(session *Session, panes Panes) error {
	if !session.TakesSeat() {
		return nil
	}
	taken := 0
	for _, s := range l.Sessions {
		if s.TakesSeat() && panes.Find(s.PaneID) != nil {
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
	Title   string
	State   string
	Why     string
	Session *Session
}

type Rows []*Row

// Observe takes in what the terminal shows and returns the board: open sessions by number, then the closed ones
// that can be resumed. A pane without Claude only takes its number while Claude starts. Later, Claude has ended there.
func (l *Ledger) Observe(panes Panes, seats Seats, now time.Time) Rows {
	l.Notice(panes, now)
	numbers := l.Numbers(seats)
	open, closed := Rows{}, Rows{}
	for _, s := range l.Sessions {
		number, isOpen := numbers[s.PaneID]
		if !isOpen {
			if s.canResume(now) {
				closed = append(closed, &Row{Title: s.Title, State: StateClosed, Session: s})
			}
			continue
		}
		pane := panes.Find(s.PaneID)
		switch {
		case pane.hasClaude():
			s.Observe(pane, now)
		case s.State != "" || now.Sub(s.Since) >= comesUp:
			s.enter(stateExited, "", now)
		default:
			continue
		}
		open = append(open, &Row{
			Number:  number,
			Emoji:   pane.Emoji,
			Title:   cmp.Or(s.Title, oneline.Of(pane.Title)),
			State:   s.State,
			Why:     s.Why,
			Session: s,
		})
	}
	slices.SortFunc(open, func(a, b *Row) int { return a.Number - b.Number })
	return append(open, closed...)
}
