package domain_test

import (
	"testing"
	"time"

	"cos/internal/core/domain"
)

var now = time.Date(2026, 12, 25, 9, 0, 0, 0, time.UTC)

func idle() *domain.Pane { return &domain.Pane{Agent: "claude", Status: "idle"} }

func newSession(kind domain.Kind) *domain.Session {
	return domain.NewSession(kind, "api", "why", now)
}

func checkState(t *testing.T, s *domain.Session, want string) {
	t.Helper()
	if s.State != want {
		t.Errorf("state = %q; want %q", s.State, want)
	}
}

func TestSession_Report(t *testing.T) {
	t.Parallel()
	t.Run("a report keeps the stage", func(t *testing.T) {
		s := newSession(domain.Ask)
		s.Report(domain.Build, "x")
		s.Report(domain.Waiting, " A \n or B? ")
		if s.Stage != domain.Build || s.Phase != domain.Waiting || s.Note != "A or B?" {
			t.Fatalf("stage, phase, note = %q, %q, %q", s.Stage, s.Phase, s.Note)
		}
	})
}

func TestSession_Observe(t *testing.T) {
	t.Parallel()
	t.Run("herdr comes before everything", func(t *testing.T) {
		s := newSession(domain.Ask)
		s.Report(domain.Done, "x")
		for _, status := range []string{"working", "blocked"} {
			s.Observe(&domain.Pane{Status: status}, now)
			checkState(t, s, status)
		}
	})
	t.Run("a session that stopped without a word is idle", func(t *testing.T) {
		s := newSession(domain.Ask)
		s.Observe(idle(), now)
		checkState(t, s, "idle")
	})
	t.Run("a session can wait for a reply", func(t *testing.T) {
		s := newSession(domain.Ask)
		s.Report(domain.Reply, "alice")
		s.Observe(idle(), now)
		checkState(t, s, "reply")
	})
	t.Run("the state keeps the time it began", func(t *testing.T) {
		s := newSession(domain.Ask)
		s.Observe(idle(), now)
		s.Observe(idle(), now.Add(time.Hour))
		if !s.Since.Equal(now) {
			t.Errorf("since = %v; want %v", s.Since, now)
		}
	})
	t.Run("the session id is kept when herdr does not say", func(t *testing.T) {
		s := newSession(domain.Ask)
		s.Observe(&domain.Pane{SessionID: "abc"}, now)
		s.Observe(&domain.Pane{}, now)
		if s.SessionID != "abc" {
			t.Errorf("session id = %q; want abc", s.SessionID)
		}
	})
	t.Run("work of the user is active while it is open", func(t *testing.T) {
		s := newSession(domain.Ask)
		s.Observe(idle(), now.Add(59*time.Second))
		if !s.ActiveAt.Equal(now) {
			t.Errorf("active at %v after 59 seconds; want %v", s.ActiveAt, now)
		}
		s.Observe(idle(), now.Add(time.Minute))
		if !s.ActiveAt.Equal(now.Add(time.Minute)) {
			t.Errorf("active at %v after a minute", s.ActiveAt)
		}
	})
}
