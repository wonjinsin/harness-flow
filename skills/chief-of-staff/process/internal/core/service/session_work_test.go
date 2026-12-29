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

const fixFolder = "/repos/api/.worktrees/fix-login"

func work(w *world) (paneID, resumed string, err error) {
	cmd := command.WorkCommand{Caller: mainPane, Repo: "api", Branch: "fix/login", Title: "login", Request: "fix it"}
	err = w.service().Work(context.Background(), cmd, func(id, old string) { paneID, resumed = id, old })
	return paneID, resumed, err
}

func closedWork(w *world, age time.Duration) *domain.Session {
	return w.add("w9:p9", domain.Work, func(s *domain.Session) {
		s.Branch, s.Folder, s.SessionID, s.ClosedAt = "fix/login", fixFolder, "old", time.Now().Add(-age)
	})
}

func TestSessionService_Work(t *testing.T) {
	t.Parallel()
	t.Run("the worktree is made before the pane is taken", func(t *testing.T) {
		w := newWorld(t)
		w.refuses["worktree"] = apperror.Fail("git", "no luck")
		_, _, err := work(w)
		checkError(t, err, "git", "no luck")
		if len(w.ledger.Sessions) != 0 || len(w.paneIDs()) != 1 {
			t.Errorf("left %v and panes %v", w.ledger.Sessions, w.paneIDs())
		}
	})
	t.Run("a ticket opens in its worktree with the rules of its kind and what the user said", func(t *testing.T) {
		w := newWorld(t)
		id, resumed, err := work(w)
		s := w.ledger.Find(id)
		if err != nil || resumed != "" || s.Kind != domain.Work || s.Branch != "fix/login" || s.Stage != domain.Design {
			t.Fatalf("Work() = %s, %q, %v; remembered %+v", id, resumed, err, s)
		}
		got := w.started[id]
		if got.Folder != fixFolder || got.RulesPath != "/state/work-rules.md" || w.prompts[id] != "fix it" {
			t.Errorf("started %+v and told %q", got, w.prompts[id])
		}
	})
	t.Run("tickets take no seat", func(t *testing.T) {
		w := newWorld(t)
		for range 13 {
			ask(t, w, askFrom(mainPane))
		}
		if _, _, err := work(w); err != nil {
			t.Error(err)
		}
		ask1 := askFrom(mainPane)
		checkError(t, w.service().Ask(context.Background(), ask1, ignore), "no_seat",
			"every slot is taken (13), close a session first")
	})
	t.Run("a ticket that is open is refused before anything is made", func(t *testing.T) {
		w := newWorld(t)
		id, _, _ := work(w)
		w.made = nil
		_, _, err := work(w)
		checkError(t, err, "already_works", id+" already works on fix/login in api")
		if len(w.made) != 0 || len(w.paneIDs()) != 2 {
			t.Errorf("made %v; panes %v", w.made, w.paneIDs())
		}
	})
	t.Run("a worktree of another branch is left alone", func(t *testing.T) {
		w := newWorld(t)
		s := closedWork(w, time.Hour)
		s.Branch = "fix-login"
		w.checkouts[fixFolder] = "fix-login"
		_, _, err := work(w)
		checkError(t, err, "other_branch", fixFolder+" is the worktree of fix-login")
		if len(w.paneIDs()) != 1 {
			t.Errorf("panes %v", w.paneIDs())
		}
	})
	t.Run("a ticket that is interrupted leaves no pane and no worktree", func(t *testing.T) {
		w := newWorld(t)
		interrupted, interrupt := context.WithCancel(context.Background())
		w.refuses["start"] = apperror.Fail("program_hung", "no answer")
		w.onStart = func(domain.Launch) { interrupt() }
		cmd := command.WorkCommand{Caller: mainPane, Repo: "api", Branch: "fix/login", Title: "login", Request: "fix it"}
		err := w.service().Work(interrupted, cmd, func(string, string) {})
		checkError(t, err, "program_hung", "no answer")
		if len(w.ledger.Sessions) != 0 || len(w.paneIDs()) != 1 || len(w.checkouts) != 0 {
			t.Errorf("left %v, panes %v and worktrees %v", w.ledger.Sessions, w.paneIDs(), w.checkouts)
		}
	})
	t.Run("ticket resumes the closed session of that ticket", func(t *testing.T) {
		w := newWorld(t)
		closedWork(w, time.Hour)
		w.checkouts[fixFolder] = "fix/login"
		id, resumed, err := work(w)
		if err != nil || resumed != "w9:p9" || w.started[id].SessionID != "old" || len(w.ledger.Sessions) != 1 {
			t.Errorf("Work() = %s, %q, %v; started %+v", id, resumed, err, w.started[id])
		}
		if len(w.made) != 0 {
			t.Errorf("made %v", w.made)
		}
	})
	t.Run("a resumed ticket belongs to the one who asked last", func(t *testing.T) {
		w := newWorld(t)
		closedWork(w, time.Hour).Opener = "w1:p5"
		w.checkouts[fixFolder] = "fix/login"
		if id, _, err := work(w); err != nil || w.ledger.Find(id).Opener != "" {
			t.Errorf("opened by %q, %v; want nobody", w.ledger.Find(id).Opener, err)
		}
	})
	t.Run("a resumed ticket also gets what the user said", func(t *testing.T) {
		w := newWorld(t)
		closedWork(w, time.Hour)
		if id, _, err := work(w); err != nil || w.prompts[id] != "fix it" {
			t.Errorf("told %q, %v", w.prompts[id], err)
		}
	})
	t.Run("a resumed ticket that does not start says that it did not get the request", func(t *testing.T) {
		for code, cause := range map[string]string{
			"herdr_refused": "no answer; Claude may be asking how to resume: answer it in w1:p2",
			"shell_busy":    "no answer; Claude is not running in w1:p2: close it and reopen it",
		} {
			w := newWorld(t)
			closedWork(w, time.Hour)
			w.refuses["start"] = apperror.Fail(code, "no answer")
			_, _, err := work(w)
			checkError(t, err, "not_sent", "w1:p2 is open, but the request was not sent: "+cause)
		}
	})
	t.Run("after three days a new session takes over the worktree that stayed", func(t *testing.T) {
		w := newWorld(t)
		closedWork(w, 4*24*time.Hour)
		w.checkouts[fixFolder] = "fix/login"
		if id, resumed, err := work(w); err != nil || resumed != "" || w.started[id].SessionID != "" {
			t.Errorf("Work() = %s, %q, %v", id, resumed, err)
		}
	})
	t.Run("a worktree that cos did not make is left alone", func(t *testing.T) {
		w := newWorld(t)
		w.checkouts[fixFolder] = "fix/login"
		_, _, err := work(w)
		checkError(t, err, "not_ours", fixFolder+" is there already and cos did not make it")
	})
	t.Run("a worktree that someone made anew in the place of an old one is left alone", func(t *testing.T) {
		w := newWorld(t)
		closedWork(w, time.Hour)
		w.checkouts[fixFolder], w.foreign[fixFolder] = "fix/login", true
		_, _, err := work(w)
		checkError(t, err, "not_ours", fixFolder+" is there already and cos did not make it")
		_, err = reopen(w, "w9:p9")
		checkError(t, err, "not_ours", fixFolder+" is there already and cos did not make it")
	})
	t.Run("a new ticket whose claude does not start leaves no pane and no worktree", func(t *testing.T) {
		w := newWorld(t)
		w.refuses["start"] = apperror.Fail("herdr_refused", "no luck")
		_, _, err := work(w)
		checkError(t, err, "herdr_refused", "no luck")
		if len(w.ledger.Sessions) != 0 || len(w.paneIDs()) != 1 || len(w.checkouts) != 0 {
			t.Errorf("left %v, panes %v, worktrees %v", w.ledger.Sessions, w.paneIDs(), w.checkouts)
		}
	})
}

func TestSessionService_Reopen_work(t *testing.T) {
	t.Parallel()
	t.Run("reopen resumes a ticket in its worktree", func(t *testing.T) {
		w := newWorld(t)
		closedWork(w, time.Hour)
		w.checkouts[fixFolder] = "fix/other"
		id, err := reopen(w, "w9:p9")
		if err != nil || w.started[id].Folder != fixFolder || len(w.made) != 0 {
			t.Errorf("Reopen() = %s, %v; started %+v, made %v", id, err, w.started[id], w.made)
		}
	})
	t.Run("reopen finds the worktree wherever the repositories are now", func(t *testing.T) {
		for _, branch := range []string{"fix/login", ""} {
			w := newWorld(t)
			closedWork(w, time.Hour)
			w.checkouts[fixFolder] = branch
			w.refuses["find"] = apperror.Fail("no_repository", "api is no repository")
			if id, err := reopen(w, "w9:p9"); err != nil || w.started[id].Folder != fixFolder {
				t.Errorf("Reopen() = %s, %v", id, err)
			}
		}
	})
	t.Run("reopen leaves a worktree alone that another branch has now", func(t *testing.T) {
		w := newWorld(t)
		closedWork(w, time.Hour)
		openWork(w, func(s *domain.Session) { s.Branch = "fix-login" })
		_, err := reopen(w, "w9:p9")
		checkError(t, err, "other_branch", fixFolder+" is the worktree of fix-login")
	})
	t.Run("reopen makes a removed worktree again from its branch", func(t *testing.T) {
		w := newWorld(t)
		closedWork(w, 10*24*time.Hour)
		_, err := reopen(w, "w9:p9")
		if want := []string{fixFolder + " on fix/login"}; err != nil || !slices.Equal(w.made, want) {
			t.Errorf("made %v, %v; want %v", w.made, err, want)
		}
	})
}

func TestSessionService_Clean(t *testing.T) {
	t.Parallel()
	clean := func(t *testing.T, w *world) {
		t.Helper()
		if err := w.service().Clean(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	t.Run("a removed worktree comes back on the branch it was on", func(t *testing.T) {
		w := newWorld(t)
		closedWork(w, 4*24*time.Hour)
		w.checkouts[fixFolder] = "fix/renamed"
		clean(t, w)
		if len(w.checkouts) != 0 {
			t.Fatalf("the worktree stays: %v", w.checkouts)
		}
		_, _ = reopen(w, "w9:p9")
		if want := []string{fixFolder + " on fix/renamed"}; !slices.Equal(w.made, want) {
			t.Errorf("made %v; want %v", w.made, want)
		}
	})
	t.Run("clean keeps a worktree that would lose work", func(t *testing.T) {
		w := newWorld(t)
		s := closedWork(w, 4*24*time.Hour)
		w.checkouts[fixFolder] = "fix/renamed"
		w.isDirty = true
		clean(t, w)
		if len(w.checkouts) != 1 || s.Branch != "fix/login" {
			t.Errorf("worktrees %v, branch %s", w.checkouts, s.Branch)
		}
	})
	t.Run("a worktree that someone made anew in the place of an old one stays", func(t *testing.T) {
		w := newWorld(t)
		closedWork(w, 4*24*time.Hour)
		w.checkouts[fixFolder], w.foreign[fixFolder] = "fix/login", true
		clean(t, w)
		if len(w.checkouts) != 1 {
			t.Error("the worktree is gone")
		}
	})
	t.Run("a worktree that cannot be removed is named and does not keep the others", func(t *testing.T) {
		w := newWorld(t)
		other := closedWork(w, 4*24*time.Hour)
		other.PaneID, other.Folder = "w9:p8", "/repos/api/.worktrees/other"
		closedWork(w, 4*24*time.Hour)
		w.checkouts[fixFolder], w.checkouts[other.Folder] = "fix/login", "other"
		w.refuses["remove "+fixFolder] = apperror.Fail("git", "no luck")
		err := w.service().Clean(context.Background())
		checkError(t, err, "worktrees_kept", "cannot remove "+fixFolder+": no luck")
		if len(w.checkouts) != 1 {
			t.Errorf("worktrees %v", w.checkouts)
		}
	})
	t.Run("a check for news removes nothing", func(t *testing.T) {
		w := newWorld(t)
		closedWork(w, 4*24*time.Hour)
		w.checkouts[fixFolder] = "fix/login"
		if _, _, err := w.service().Check(context.Background()); err != nil || len(w.checkouts) != 1 {
			t.Errorf("worktrees %v, %v", w.checkouts, err)
		}
	})
}
