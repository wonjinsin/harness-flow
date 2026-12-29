package service_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"cos/internal/core/domain"
	"cos/internal/core/port/in/command"
	"cos/internal/pkg/apperror"
)

const pullURL = "https://github.com/me/api/pull/1"

// openWork puts a ticket with a pull request in a pane where Claude runs.
func openWork(w *world, change func(*domain.Session)) *domain.Session {
	s := w.add("w1:p5", domain.Work, func(s *domain.Session) {
		s.Branch, s.Folder, s.SessionID = "fix/login", fixFolder, "id-5"
		s.OwnPulls([]string{pullURL})
		if change != nil {
			change(s)
		}
	})
	w.openPane("w1:p5")
	w.agents["w1:p5"] = &domain.Pane{Agent: "claude", SessionID: "id-5"}
	w.checkouts[fixFolder] = "fix/login"
	return s
}

func failing() domain.Pulls {
	return domain.Pulls{{URL: pullURL, State: domain.Open, Checks: domain.ChecksFailed, Conflict: domain.No, Head: "abc"}}
}

func TestSessionService_Check_pulls(t *testing.T) {
	t.Parallel()
	check := func(t *testing.T, w *world) (news, late domain.NewsList) {
		t.Helper()
		checkup, err := w.service().Check(context.Background())
		if err != nil || checkup.Failure != nil {
			t.Fatal(err, checkup)
		}
		return checkup.News, checkup.Late
	}
	t.Run("what a pr needs is news for its session", func(t *testing.T) {
		w := newWorld(t)
		openWork(w, nil)
		w.pulls = failing()
		news, late := check(t, w)
		if len(news) != 1 || len(late) != 0 {
			t.Fatalf("news %v, late %v", news, late)
		}
		if n := news[0]; n.PaneID != "w1:p5" || n.SessionID != "id-5" || n.URL != pullURL || n.Needs[0].ID != "ci abc" {
			t.Errorf("news %+v", n)
		}
	})
	t.Run("a session whose id only the terminal knows yet hears its news", func(t *testing.T) {
		w := newWorld(t)
		openWork(w, func(s *domain.Session) { s.SessionID = "" })
		w.pulls = failing()
		if news, _ := check(t, w); len(news) != 1 || news[0].SessionID != "id-5" {
			t.Errorf("news %v", news)
		}
	})
	t.Run("nothing is asked when no session has a pr", func(t *testing.T) {
		w := newWorld(t)
		w.add("w9:p9", domain.Ask, nil)
		if news, late := check(t, w); news == nil || late == nil || len(w.asked) != 0 {
			t.Errorf("news %v, late %v, asked %v", news, late, w.asked)
		}
	})
	t.Run("a report during the request stays", func(t *testing.T) {
		w := newWorld(t)
		s := openWork(w, nil)
		w.onLook = func() { s.Report(domain.Waiting, "A or B?") }
		w.pulls = failing()
		check(t, w)
		if s.Phase != domain.Waiting || s.Pulls[0].Checks != domain.ChecksFailed {
			t.Errorf("session %+v", s)
		}
	})
	t.Run("a session opened again during the request is not late", func(t *testing.T) {
		w := newWorld(t)
		s := w.add("w9:p9", domain.Work, func(s *domain.Session) {
			s.SessionID = "old"
			s.OwnPulls([]string{pullURL})
		})
		asked := time.Now().Add(-time.Hour)
		w.pulls = domain.Pulls{{URL: pullURL, State: domain.Open, OpenPosts: []string{"c1"}, AskedAt: asked}}
		w.onLook = func() {
			w.openPane("w1:p5")
			w.ledger.Seat("w1:p5", s, time.Now())
		}
		if news, late := check(t, w); len(news) != 1 || len(late) != 0 {
			t.Errorf("news %v, late %v", news, late)
		}
	})
	t.Run("uncommitted files of an open ticket are counted", func(t *testing.T) {
		w := newWorld(t)
		s := openWork(w, nil)
		w.files = 2
		check(t, w)
		if s.Uncommitted != 2 {
			t.Errorf("uncommitted = %d", s.Uncommitted)
		}
		delete(w.checkouts, fixFolder)
		if check(t, w); s.Uncommitted != 2 {
			t.Errorf("what cannot be counted became %d", s.Uncommitted)
		}
	})
	t.Run("a github that gives no answer changes no pr and holds back only its own news", func(t *testing.T) {
		w := withUserPane(t)
		s := openWork(w, nil)
		w.pulls = failing()
		check(t, w)
		_ = addPane(w, userPane, "")
		w.pulls, w.refuses["look"] = nil, apperror.Fail("program_hung", "gh gave no answer in 20s")
		checkup, err := w.service().Check(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		checkError(t, checkup.Failure, "program_hung", "gh gave no answer in 20s")
		if s.Pulls[0].Checks != domain.ChecksFailed || len(checkup.Late) != 0 {
			t.Errorf("pull %+v, late %v", s.Pulls[0], checkup.Late)
		}
		if len(checkup.News) != 1 || checkup.News[0].PaneID != userPane || checkup.News[0].Text != "rules of added" {
			t.Errorf("news %+v", checkup.News)
		}
	})
}

func TestSessionService_Told(t *testing.T) {
	t.Parallel()
	t.Run("what was told is no news any more", func(t *testing.T) {
		w := newWorld(t)
		openWork(w, nil)
		w.pulls = failing()
		service, ctx := w.service(), context.Background()
		_, _ = service.Check(ctx)
		if err := service.Told(ctx, command.ToldCommand{PaneID: "w1:p5", NeedIDs: []string{"ci abc"}}); err != nil {
			t.Fatal(err)
		}
		if checkup, err := service.Check(ctx); err != nil || len(checkup.News) != 0 {
			t.Errorf("checkup %+v, error %v", checkup, err)
		}
	})
	t.Run("telling a session that is gone fails", func(t *testing.T) {
		cmd := command.ToldCommand{PaneID: "w9:p9", NeedIDs: []string{"c1"}}
		err := newWorld(t).service().Told(context.Background(), cmd)
		checkError(t, err, "not_ours", "cos did not open w9:p9")
	})
}

func TestSessionService_Own(t *testing.T) {
	t.Parallel()
	t.Run("pr records the pr of the session that runs it", func(t *testing.T) {
		w := newWorld(t)
		s := w.add("w1:p5", domain.Work, nil)
		for range 2 {
			cmd := command.OwnCommand{Caller: "w1:p5", URLs: []string{pullURL}}
			kind, err := w.service().Own(context.Background(), cmd)
			if err != nil || kind != domain.Work {
				t.Fatalf("Own() = %s, %v", kind, err)
			}
		}
		if len(s.Pulls) != 1 || s.Pulls[0].URL != pullURL || s.Stage != domain.InPull {
			t.Errorf("session %+v", s)
		}
	})
	t.Run("a pane cos did not open is no failure", func(t *testing.T) {
		cmd := command.OwnCommand{Caller: mainPane, URLs: []string{pullURL}}
		kind, err := newWorld(t).service().Own(context.Background(), cmd)
		if err != nil || kind != "" {
			t.Errorf("Own() = %q, %v", kind, err)
		}
	})
}

func TestSessionService_Reopen_pulls(t *testing.T) {
	t.Parallel()
	t.Run("a resumed session keeps what it knew about its pr", func(t *testing.T) {
		w := newWorld(t)
		old := closedWork(w, time.Hour)
		w.checkouts[fixFolder] = "fix/login"
		old.OwnPulls([]string{pullURL})
		old.Look(failing(), time.Now())
		old.MarkTold([]string{"ci abc"}, time.Now().Add(-time.Hour))
		id, _, err := work(w)
		s := w.ledger.Find(id)
		if err != nil || len(s.Pulls) != 1 || !slices.Equal(s.Pulls[0].Approved, old.Pulls[0].Approved) || !s.Told["ci abc"] {
			t.Errorf("session %+v, error %v", s, err)
		}
	})
}
