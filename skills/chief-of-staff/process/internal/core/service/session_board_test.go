package service_test

import (
	"context"
	"testing"
	"time"

	"cos/internal/core/domain"
	"cos/internal/core/port/in/command"
)

func list(t *testing.T, w *world) domain.Rows {
	t.Helper()
	rows, err := w.service().List(context.Background(), mainPane)
	if err != nil {
		t.Fatalf("List() = %v", err)
	}
	return rows
}

func TestSessionService_List(t *testing.T) {
	t.Parallel()
	t.Run("numbers follow the seats and a session without one comes last", func(t *testing.T) {
		w := newWorld(t)
		var opened []string
		for range 4 {
			opened = append(opened, ask(t, w, askFrom(mainPane)))
		}
		w.add("w9:p9", domain.Ask, func(s *domain.Session) { s.SessionID = "old" })
		// The third pane opened under the first one, the fourth under the second.
		for i, row := range list(t, w) {
			if i < 4 && (row.Session.PaneID != opened[i] || row.Number != i+1) || i == 4 && row.Number != 0 {
				t.Errorf("row %d is %s with number %d", i, row.Session.PaneID, row.Number)
			}
		}
	})
	t.Run("open sessions come first and a starting one only takes its number", func(t *testing.T) {
		w := newWorld(t)
		w.add("w9:p9", domain.Ask, func(s *domain.Session) { s.SessionID = "old" })
		ask(t, w, askFrom(mainPane))
		starting := ask(t, w, askFrom(mainPane))
		ask(t, w, askFrom(mainPane))
		delete(w.agents, starting)
		rows := list(t, w)
		if len(rows) != 3 || rows[0].Number != 1 || rows[1].Number != 3 || rows[2].State != "closed" {
			t.Errorf("rows %+v", rows)
		}
	})
	t.Run("a closed session is shown for three days when it can be resumed", func(t *testing.T) {
		w := newWorld(t)
		threeDays := 3 * 24 * time.Hour
		at := func(id string, age time.Duration) func(*domain.Session) {
			return func(s *domain.Session) { s.SessionID, s.ActiveAt = id, time.Now().Add(-age) }
		}
		w.add("w9:p1", domain.Ask, at("a", threeDays-time.Minute))
		w.add("w9:p2", domain.Ask, at("", 0))
		w.add("w9:p3", domain.Ask, at("c", threeDays+time.Minute))
		if rows := list(t, w); len(rows) != 1 || rows[0].Session.PaneID != "w9:p1" || rows[0].State != "closed" {
			t.Errorf("rows %+v", rows)
		}
	})
	t.Run("nothing remembered asks herdr for no layout", func(t *testing.T) {
		w := newWorld(t)
		w.noLayouts = true
		if rows := list(t, w); len(rows) != 0 {
			t.Errorf("rows %+v", rows)
		}
	})
}

func TestSessionService_Report(t *testing.T) {
	t.Parallel()
	report := func(t *testing.T, w *world, caller string) domain.Kind {
		cmd := command.ReportCommand{Caller: caller, Phase: domain.Waiting, Note: "A or B?"}
		kind, err := w.service().Report(context.Background(), cmd)
		if err != nil {
			t.Fatal(err)
		}
		return kind
	}
	t.Run("the report of a session is shown", func(t *testing.T) {
		w := newWorld(t)
		if kind := report(t, w, ask(t, w, askFrom(mainPane))); kind != domain.Ask {
			t.Errorf("kind = %q; want ask", kind)
		}
		if rows := list(t, w); rows[0].State != "waiting" || rows[0].Session.Note != "A or B?" {
			t.Errorf("state %q, note %q", rows[0].State, rows[0].Session.Note)
		}
	})
	t.Run("a pane cos did not open records nothing", func(t *testing.T) {
		w := newWorld(t)
		if kind := report(t, w, mainPane); kind != "" || len(w.ledger.Sessions) != 0 {
			t.Errorf("kind = %q, remembered %v", kind, w.ledger.Sessions)
		}
	})
}
