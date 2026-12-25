package domain_test

import (
	"testing"
	"time"

	"cos/internal/core/domain"
)

const threeDays = 3 * 24 * time.Hour

func workOn(branch, sessionID string) *domain.Session {
	s := newSession(domain.Work)
	s.Branch, s.Folder, s.SessionID = branch, "/repos/api/.worktrees/"+branch, sessionID
	return s
}

// closedOn is a session that worked on the branch and closed now.
func closedOn(branch, sessionID string) *domain.Session {
	s := workOn(branch, sessionID)
	s.ClosedAt = now
	return s
}

func TestNewWorktree(t *testing.T) {
	t.Parallel()
	t.Run("a worktree lies in the repository under the name of its branch", func(t *testing.T) {
		tree := domain.NewWorktree("/repos/api", "fix/login/timeout")
		if tree.Folder != "/repos/api/.worktrees/fix-login-timeout" || tree.Branch != "fix/login/timeout" {
			t.Errorf("worktree %+v", tree)
		}
	})
}

func TestLedger_WorkOn(t *testing.T) {
	t.Parallel()
	open := domain.Panes{{ID: "w1:p2"}}
	t.Run("a ticket that is open is not opened twice", func(t *testing.T) {
		l := &domain.Ledger{}
		l.Add("w1:p2", workOn("fix", "abc"))
		_, err := l.WorkOn("api", "fix", open, now)
		checkCode(t, err, "already_works")
		if s, err := l.WorkOn("web", "fix", open, now); s != nil || err != nil {
			t.Errorf("another repository: %+v, %v", s, err)
		}
		if s, err := l.WorkOn("api", "fix-2", open, now); s != nil || err != nil {
			t.Errorf("another branch: %+v, %v", s, err)
		}
	})
	t.Run("the newest closed session of the branch goes on within three days", func(t *testing.T) {
		l := &domain.Ledger{}
		l.Add("w1:p3", closedOn("fix", "old"))
		l.Add("w1:p4", closedOn("fix", "new"))
		l.Add("w1:p5", closedOn("fix", ""))
		if s, err := l.WorkOn("api", "fix", open, now.Add(threeDays-1)); err != nil || s == nil || s.SessionID != "new" {
			t.Errorf("WorkOn() = %+v, %v", s, err)
		}
		if s, err := l.WorkOn("api", "fix", open, now.Add(threeDays)); err != nil || s != nil {
			t.Errorf("after three days WorkOn() = %+v, %v", s, err)
		}
	})
	t.Run("a conversation that Claude may have dropped does not go on", func(t *testing.T) {
		l := &domain.Ledger{}
		l.Add("w1:p3", workOn("fix", "abc"))
		if s, err := l.WorkOn("api", "fix", open, now.Add(27*24*time.Hour)); err != nil || s == nil {
			t.Errorf("WorkOn() = %+v, %v", s, err)
		}
		if s, err := l.WorkOn("api", "fix", open, now.Add(28*24*time.Hour)); err != nil || s != nil {
			t.Errorf("after four weeks WorkOn() = %+v, %v", s, err)
		}
	})
}

func TestLedger_StaleWork(t *testing.T) {
	t.Parallel()
	later := now.Add(threeDays)
	t.Run("the worktree of a ticket goes three days after it closed", func(t *testing.T) {
		l := &domain.Ledger{}
		l.Add("w1:p2", workOn("open", "a"))
		l.Add("w1:p3", closedOn("closed", "b"))
		l.Add("w1:p4", newSession(domain.Ask))
		if got := l.StaleWork(domain.Panes{{ID: "w1:p2"}}, later); len(got) != 1 || got[0].Branch != "closed" {
			t.Errorf("StaleWork() = %+v", got)
		}
		if got := l.StaleWork(domain.Panes{{ID: "w1:p2"}}, later.Add(-1)); len(got) != 0 {
			t.Errorf("before three days StaleWork() = %+v", got)
		}
	})
	t.Run("a worktree that several closed sessions had is named once, by the newest", func(t *testing.T) {
		l := &domain.Ledger{}
		l.Add("w1:p2", closedOn("fix", "old"))
		l.Add("w1:p3", closedOn("fix", "new"))
		if got := l.StaleWork(domain.Panes{}, later); len(got) != 1 || got[0].SessionID != "new" {
			t.Errorf("StaleWork() = %+v", got)
		}
	})
	t.Run("a worktree that a newer session uses stays", func(t *testing.T) {
		l := &domain.Ledger{}
		l.Add("w1:p2", closedOn("fix", "old"))
		l.Add("w1:p3", closedOn("fix", "new"))
		if got := l.StaleWork(domain.Panes{{ID: "w1:p3"}}, later); len(got) != 0 {
			t.Errorf("StaleWork() = %+v", got)
		}
		l.Find("w1:p3").ClosedAt = later
		if got := l.StaleWork(domain.Panes{}, later); len(got) != 0 {
			t.Errorf("StaleWork() = %+v", got)
		}
	})
}
