package domain_test

import (
	"slices"
	"testing"
	"time"

	"cos/internal/core/domain"
)

// withAdded remembers one session that cos opened and one that the user added, both with a conversation to resume.
func withAdded() *domain.Ledger {
	l := ledgerOf("w1:p2")
	l.Add("w1:p5", newSession(domain.Added))
	for _, s := range l.Sessions {
		s.SessionID = "id-" + s.PaneID
	}
	return l
}

func TestLedger_Others(t *testing.T) {
	t.Parallel()
	l := withAdded()
	l.MainPane = "w1:p1"
	panes := domain.Panes{
		{ID: "w1:p1", Agent: "claude"}, {ID: "w1:p2", Agent: "claude"}, {ID: "w1:p5", Agent: "claude"},
		{ID: "w1:p6", Agent: "claude"}, {ID: "w1:p7", Agent: "codex"}, {ID: "w1:p8"},
	}
	t.Run("a claude that is neither on the board nor the main session is another one", func(t *testing.T) {
		if got := l.Others(panes); len(got) != 1 || got[0].ID != "w1:p6" {
			t.Errorf("Others() = %+v", got)
		}
	})
	t.Run("only another one can be added", func(t *testing.T) {
		if pane, err := l.CheckNew("w1:p6", panes); err != nil || pane == nil || pane.ID != "w1:p6" {
			t.Errorf("CheckNew() = %+v, %v", pane, err)
		}
		for paneID, code := range map[string]string{
			"w1:p1": "main_session", "w1:p2": "on_board", "w1:p5": "on_board", "w1:p7": "no_claude", "w1:p8": "no_claude",
			"w1:p9": "no_claude",
		} {
			_, err := l.CheckNew(paneID, panes)
			checkCode(t, err, code)
		}
	})
}

func TestNewAdded(t *testing.T) {
	t.Parallel()
	titleOf := func(title string, pane *domain.Pane) string {
		l := &domain.Ledger{}
		l.Add(pane.ID, domain.NewAdded(pane, "ovis", title, now))
		return l.Observe(domain.Panes{pane}, domain.Seats{pane.ID: {}}, now)[0].Title
	}
	t.Run("without a title it is named as the terminal names it now", func(t *testing.T) {
		pane := &domain.Pane{ID: "w1:p6", Agent: "claude", SessionID: "abc", Title: "탭 닫기"}
		if got := titleOf("", pane); got != "탭 닫기" {
			t.Errorf("title %q", got)
		}
	})
	t.Run("after claude ended the terminal names something else", func(t *testing.T) {
		l, pane := &domain.Ledger{}, &domain.Pane{ID: "w1:p6", Agent: "claude", SessionID: "abc", Title: "탭 닫기"}
		l.Add(pane.ID, domain.NewAdded(pane, "ovis", "", now))
		l.Observe(domain.Panes{pane}, domain.Seats{pane.ID: {}}, now)
		pane.Agent, pane.Title = "", "~/repos/ovis"
		if row := l.Observe(domain.Panes{pane}, domain.Seats{pane.ID: {}}, now)[0]; row.State != "exited" || row.Title != "" {
			t.Errorf("Observe() = %+v", row)
		}
	})
	t.Run("the title of the user comes first, also before the conversation has an id", func(t *testing.T) {
		pane := &domain.Pane{ID: "w1:p6", Agent: "claude", Title: "탭 닫기"}
		s := domain.NewAdded(pane, "ovis", "왼쪽 탭", now)
		pane.SessionID = "abc"
		s.Meet(pane)
		if s.Title != "왼쪽 탭" || s.Repo != "ovis" || s.SessionID != "abc" {
			t.Errorf("it is %+v", s)
		}
	})
}

func TestLedger_ResolveOurs(t *testing.T) {
	t.Parallel()
	seats := domain.Seats{"w1:p2": {0, 1, 2, 0, 0}, "w1:p5": {0, 1, 3, 0, 0}}
	t.Run("a session that cos opened is ours", func(t *testing.T) {
		if got, err := withAdded().ResolveOurs([]string{"1"}, seats); err != nil || !slices.Equal(got, []string{"w1:p2"}) {
			t.Errorf("ResolveOurs() = %v, %v", got, err)
		}
	})
	t.Run("one added session among the targets fails them all", func(t *testing.T) {
		for _, target := range []string{"2", "w1:p5"} {
			got, err := withAdded().ResolveOurs([]string{"w1:p2", target}, seats)
			checkCode(t, err, "not_ours")
			if len(got) != 0 {
				t.Errorf("ResolveOurs() = %v", got)
			}
		}
	})
}

func TestLedger_Dismiss(t *testing.T) {
	t.Parallel()
	t.Run("an added session goes off the board", func(t *testing.T) {
		l := withAdded()
		if err := l.Dismiss("w1:p5"); err != nil || l.Find("w1:p5") != nil || l.Find("w1:p2") == nil {
			t.Errorf("Dismiss() = %v; left %+v", err, l.Sessions)
		}
	})
	t.Run("a session that cos opened stays", func(t *testing.T) {
		l := withAdded()
		checkCode(t, l.Dismiss("w1:p2"), "opened_by_cos")
		if l.Find("w1:p2") == nil {
			t.Error("it is forgotten")
		}
	})
}

func TestLedger_added(t *testing.T) {
	t.Parallel()
	t.Run("an added session whose pane is gone is not opened again", func(t *testing.T) {
		l := withAdded()
		_, err := l.Closed("w1:p5", domain.Panes{})
		checkCode(t, err, "not_ours")
		rows := l.Observe(domain.Panes{}, domain.Seats{}, now)
		if len(rows) != 1 || rows[0].Session.PaneID != "w1:p2" {
			t.Errorf("Observe() = %+v", rows)
		}
	})
	t.Run("an added session takes no slot", func(t *testing.T) {
		l, panes := &domain.Ledger{}, domain.Panes{}
		for i := range 13 {
			id := string(rune('a' + i))
			l.Add(id, newSession(domain.Added))
			panes = append(panes, &domain.Pane{ID: id})
		}
		if err := l.CheckSeat(newSession(domain.Ask), panes); err != nil {
			t.Errorf("CheckSeat() = %v", err)
		}
	})
	t.Run("an added session is told once how to report", func(t *testing.T) {
		l, open := withAdded(), domain.Panes{{ID: "w1:p5", Agent: "claude"}}
		news := l.Reports(open, "how")
		if len(news) != 1 || news[0].SessionID != "id-w1:p5" || news[0].Text != "how" || news[0].Needs[0].Kind != "report" {
			t.Fatalf("Reports() = %+v", news)
		}
		s := l.Find("w1:p5")
		s.MarkTold([]string{news[0].Needs[0].ID}, now)
		// Each look at GitHub makes anew what was told of the pull requests.
		s.Look(domain.Pulls{}, now)
		if news := l.Reports(open, "how"); len(news) != 0 {
			t.Errorf("Reports() = %+v again", news)
		}
	})
	t.Run("an added session that could not be told yet is not shown as working", func(t *testing.T) {
		s := withAdded().Find("w1:p5")
		s.Observe(&domain.Pane{ID: "w1:p5", Agent: "claude"}, now)
		if s.State != "idle" {
			t.Errorf("state %s; want idle", s.State)
		}
	})
	t.Run("a new conversation in the pane of an added session starts afresh", func(t *testing.T) {
		l, open := withAdded(), domain.Panes{{ID: "w1:p5", Agent: "claude", SessionID: "id-w1:p5"}}
		s := l.Find("w1:p5")
		s.OwnPulls([]string{"https://github.com/me/api/pull/1"})
		s.MarkTold([]string{l.Reports(open, "how")[0].Needs[0].ID}, now)
		s.Report(domain.Done, "답변함")
		l.Notice(open, now)
		if len(l.Reports(open, "how")) != 0 || s.Note != "답변함" {
			t.Fatalf("the same conversation lost its report: %+v", s)
		}
		open[0].SessionID = "next"
		l.Notice(open, now)
		s.Observe(open[0], now.Add(time.Hour))
		if len(l.Reports(open, "how")) != 1 || s.Note+s.Title != "" || len(s.Pulls) != 0 || s.State != "idle" {
			t.Errorf("it goes on as %+v", s)
		}
	})
	t.Run("what the last conversation was told does not count for a new one", func(t *testing.T) {
		l, open := withAdded(), domain.Panes{{ID: "w1:p5", Agent: "claude", SessionID: "id-w1:p5"}}
		sent := l.Reports(open, "how")[0].Needs[0].ID
		open[0].SessionID = "next"
		l.Notice(open, now)
		l.Find("w1:p5").MarkTold([]string{sent}, now)
		if len(l.Reports(open, "how")) != 1 {
			t.Error("nobody tells it how to report")
		}
	})
	t.Run("another program in the pane is not the session", func(t *testing.T) {
		l, open := withAdded(), domain.Panes{{ID: "w1:p5", Agent: "codex", Status: domain.PaneWorking, SessionID: "other"}}
		rows := l.Observe(open, domain.Seats{"w1:p5": {}}, now.Add(time.Hour))
		if rows[0].State != "exited" || rows[0].Session.SessionID != "id-w1:p5" {
			t.Errorf("Observe() = %+v of %+v", rows[0], rows[0].Session)
		}
	})
	t.Run("news of its pull requests is not told to an added session", func(t *testing.T) {
		s := ownerOf(domain.Added, pull())
		tellAll(s, now)
		s.Look(domain.Pulls{pull(checks(domain.ChecksFailed))}, now)
		checkNews(t, s, now.Add(threeDays), "")
	})
}
