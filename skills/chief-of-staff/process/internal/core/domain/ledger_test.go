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
		l.Seat("w1:p9", moved, now.Add(time.Hour))
		if len(l.Sessions) != 2 || l.Find("w1:p2") != nil || l.Sessions[1] != moved || moved.PaneID != "w1:p9" ||
			!moved.ActiveAt.Equal(now.Add(time.Hour)) {
			t.Errorf("sessions %+v", l.Sessions)
		}
	})
}

func TestSession_Close(t *testing.T) {
	t.Parallel()
	later := now.Add(time.Hour)
	t.Run("the id is kept and the three days start", func(t *testing.T) {
		s := newSession(domain.Ask)
		s.Close(&domain.Pane{SessionID: "abc"}, later)
		if s.SessionID != "abc" || !s.ActiveAt.Equal(later) {
			t.Errorf("closed as %+v", s)
		}
	})
	t.Run("a session whose pane is gone keeps its three days", func(t *testing.T) {
		s := newSession(domain.Ask)
		s.Close(nil, later)
		if !s.ActiveAt.Equal(now) {
			t.Errorf("active at %v; want %v", s.ActiveAt, now)
		}
	})
}
