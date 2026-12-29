package domain_test

import (
	"slices"
	"testing"
	"time"

	"cos/internal/core/domain"
	"cos/internal/pkg/apperror"
)

// ledgerOf remembers one session per pane.
func ledgerOf(paneIDs ...string) *domain.Ledger {
	l := &domain.Ledger{}
	for _, id := range paneIDs {
		l.Add(id, newSession(domain.Ask))
	}
	return l
}

func checkCode(t *testing.T, err error, code string) {
	t.Helper()
	if !apperror.Has(err, code) {
		t.Errorf("error = %v; want %s", err, code)
	}
}

func TestLedger_Resolve(t *testing.T) {
	t.Parallel()
	seats := domain.Seats{"w1:p2": {0, 1, 2, 0, 0}, "w1:p3": {0, 1, 2, 0, 100}, "w1:p4": {0, 0, 1, 0, 0}}
	t.Run("a number names the session in that seat", func(t *testing.T) {
		got, err := ledgerOf("w1:p2", "w1:p3", "w1:p4").Resolve([]string{"1", "3"}, seats)
		if err != nil || !slices.Equal(got, []string{"w1:p4", "w1:p3"}) {
			t.Errorf("Resolve() = %v, %v", got, err)
		}
	})
	t.Run("numbers and panes name open sessions", func(t *testing.T) {
		got, err := ledgerOf("w1:p2", "w1:p3", "w1:p4").Resolve([]string{"2", "w1:p2", "w1:p3"}, seats)
		if err != nil || !slices.Equal(got, []string{"w1:p2", "w1:p3"}) {
			t.Errorf("Resolve() = %v, %v", got, err)
		}
	})
	t.Run("one wrong target is a failure", func(t *testing.T) {
		for target, code := range map[string]string{"9": "no_number", "0": "no_number", "w1:p9": "not_ours"} {
			_, err := ledgerOf("w1:p2").Resolve([]string{"w1:p2", target}, seats)
			checkCode(t, err, code)
		}
	})
}

func TestLedger_Closed(t *testing.T) {
	t.Parallel()
	withID := func(id string) *domain.Ledger {
		l := ledgerOf("w1:p2")
		l.Sessions[0].SessionID = id
		return l
	}
	t.Run("a closed session with an id can be opened again", func(t *testing.T) {
		if s, err := withID("abc").Closed("w1:p2", domain.Panes{}); err != nil || s.SessionID != "abc" {
			t.Errorf("Closed() = %+v, %v", s, err)
		}
	})
	t.Run("reopen refuses a session that is still starting", func(t *testing.T) {
		_, err := withID("").Closed("w1:p2", domain.Panes{{ID: "w1:p2"}})
		checkCode(t, err, "still_open")
	})
	t.Run("a session without an id cannot be resumed", func(t *testing.T) {
		_, err := withID("").Closed("w1:p2", domain.Panes{})
		checkCode(t, err, "no_saved_session")
		_, err = withID("abc").Closed("w1:p9", domain.Panes{})
		checkCode(t, err, "no_saved_session")
	})
}

func TestLedger_Seat(t *testing.T) {
	t.Parallel()
	t.Run("reopen moves the entry and restarts its three days", func(t *testing.T) {
		l := ledgerOf("w1:p2", "w1:p3")
		moved := l.Find("w1:p2")
		moved.ClosedAt = now
		l.Seat("w1:p9", moved, now.Add(time.Hour))
		if len(l.Sessions) != 2 || l.Find("w1:p2") != nil || l.Sessions[1] != moved || moved.PaneID != "w1:p9" ||
			!moved.ClosedAt.IsZero() {
			t.Errorf("sessions %+v", l.Sessions)
		}
	})
	t.Run("the sessions it opened follow it to the new pane", func(t *testing.T) {
		l := ledgerOf("w1:p2", "w1:p3", "w1:p4")
		l.Find("w1:p3").Opener = "w1:p2"
		l.Seat("w1:p9", l.Find("w1:p2"), now)
		if got := l.Find("w1:p3").Opener + l.Find("w1:p4").Opener; got != "w1:p9" {
			t.Errorf("opened by %q; want w1:p9", got)
		}
	})
	t.Run("the main session is no opener, also in a pane where another session was", func(t *testing.T) {
		l := ledgerOf("w1:p2")
		l.BecomeMain("w1:p2")
		s := newSession(domain.Ask)
		if l.MarkOpener(s, "w1:p2"); s.Opener != "" {
			t.Errorf("opened by %q; want nobody", s.Opener)
		}
	})
	t.Run("a new session takes over no session that main opened", func(t *testing.T) {
		l := ledgerOf("w1:p2")
		l.Seat("w1:p9", newSession(domain.Ask), now)
		if got := l.Find("w1:p2").Opener; got != "" {
			t.Errorf("opened by %q; want nobody", got)
		}
	})
}

func TestSession_Close(t *testing.T) {
	t.Parallel()
	later := now.Add(time.Hour)
	t.Run("the id is kept and the three days start", func(t *testing.T) {
		s := newSession(domain.Ask)
		s.Close(&domain.Pane{SessionID: "abc"}, later)
		if s.SessionID != "abc" || !s.ClosedAt.Equal(later) {
			t.Errorf("closed as %+v", s)
		}
	})
	t.Run("a session whose pane is gone keeps its three days", func(t *testing.T) {
		s := newSession(domain.Ask)
		s.ClosedAt = now
		s.Close(nil, later)
		if !s.ClosedAt.Equal(now) {
			t.Errorf("closed at %v; want %v", s.ClosedAt, now)
		}
	})
}

func TestLedger_Notice(t *testing.T) {
	t.Parallel()
	later, open := now.Add(10*24*time.Hour), domain.Panes{{ID: "w1:p2"}}
	t.Run("the three days start when a pane that the user closed is found gone", func(t *testing.T) {
		l := &domain.Ledger{}
		l.Add("w1:p2", workOn("fix", "abc"))
		l.Notice(open, now)
		l.Notice(domain.Panes{}, later)
		l.Notice(domain.Panes{}, later.Add(time.Hour))
		if s := l.Sessions[0]; !s.ClosedAt.Equal(later) {
			t.Errorf("closed at %v; want %v", s.ClosedAt, later)
		}
		if stale := l.StaleWork(domain.Panes{}, later.Add(threeDays-1)); len(stale) != 0 {
			t.Errorf("the worktree goes too early: %+v", stale)
		}
	})
	t.Run("a pane that could not be closed is open again", func(t *testing.T) {
		l := ledgerOf("w1:p2")
		l.Sessions[0].Close(open[0], now)
		l.Notice(open, later)
		if s := l.Sessions[0]; !s.ClosedAt.IsZero() {
			t.Errorf("closed at %v", s.ClosedAt)
		}
	})
	t.Run("the session id is kept when herdr does not say", func(t *testing.T) {
		l := ledgerOf("w1:p2")
		l.Notice(domain.Panes{{ID: "w1:p2", SessionID: "xyz"}}, now)
		l.Notice(open, later)
		if s := l.Sessions[0]; s.SessionID != "xyz" {
			t.Errorf("session id = %q; want xyz", s.SessionID)
		}
	})
}
