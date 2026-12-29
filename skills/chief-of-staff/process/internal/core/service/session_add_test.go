package service_test

import (
	"context"
	"testing"
	"time"

	"cos/internal/core/domain"
	"cos/internal/core/port/in/command"
)

const userPane = "w1:p20"

// withUserPane shows a Claude that the user opened without cos.
func withUserPane(t *testing.T) *world {
	t.Helper()
	w := newWorld(t)
	w.openPane(userPane)
	w.agents[userPane] = &domain.Pane{Agent: "claude", SessionID: "mine", Title: "탭 닫기", Folder: "/repos/ovis"}
	return w
}

func addPane(w *world, paneID, title string) error {
	return w.service().Add(context.Background(), command.AddCommand{PaneID: paneID, Title: title})
}

func TestSessionService_Add(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	t.Run("a session that the user opened comes on the board as it is", func(t *testing.T) {
		w := withUserPane(t)
		if err := addPane(w, userPane, ""); err != nil {
			t.Fatal(err)
		}
		s := w.ledger.Find(userPane)
		if s == nil || s.Kind != domain.Added || s.Title != "탭 닫기" || s.SessionID != "mine" {
			t.Fatalf("remembered %+v", s)
		}
		if s.Repo != "repo of /repos/ovis" || s.Folder != "top of /repos/ovis" || s.HasWorktree() {
			t.Errorf("it works in %+v", s)
		}
		if len(w.started)+len(w.prompts) != 0 || len(w.paneIDs()) != 2 {
			t.Errorf("started %v, told %v, panes %v", w.started, w.prompts, w.paneIDs())
		}
	})
	t.Run("a session is added once", func(t *testing.T) {
		w := withUserPane(t)
		_ = addPane(w, userPane, "")
		checkError(t, addPane(w, userPane, ""), "on_board", "w1:p20 is on the board already")
		if len(w.ledger.Sessions) != 1 {
			t.Errorf("remembered %v", w.ledger.Sessions)
		}
	})
	t.Run("close and reopen refuse an added session and leave its pane", func(t *testing.T) {
		w := withUserPane(t)
		first := ask(t, w, askFrom(mainPane))
		_ = addPane(w, userPane, "")
		closed, err := closeAll(w, first, userPane)
		checkError(t, err, "not_ours", "cos did not open w1:p20, it only follows it")
		if len(closed) != 0 || len(w.paneIDs()) != 3 {
			t.Errorf("closed %v; panes %v", closed, w.paneIDs())
		}
		delete(w.tabOf(userPane).rects, userPane)
		_, err = reopen(w, userPane)
		checkError(t, err, "not_ours", "cos did not open w1:p20, it only follows it")
	})
	t.Run("a worktree that an added session is in is not removed", func(t *testing.T) {
		w := withUserPane(t)
		closedWork(w, 4*24*time.Hour)
		w.checkouts[fixFolder] = "fix/login"
		_ = addPane(w, userPane, "")
		w.ledger.Find(userPane).Folder = fixFolder
		if err := w.service().Clean(ctx); err != nil || w.checkouts[fixFolder] == "" {
			t.Errorf("Clean() = %v; left %v", err, w.checkouts)
		}
	})
	t.Run("the user can go to an added session", func(t *testing.T) {
		w := withUserPane(t)
		_ = addPane(w, userPane, "")
		err := w.service().Focus(ctx, command.FocusCommand{Caller: mainPane, Target: "1"})
		if err != nil || len(w.keys) != 1 || w.keys[0] != "focus "+userPane {
			t.Errorf("Focus() = %v; keys %v", err, w.keys)
		}
	})
	t.Run("an added session reports like any other", func(t *testing.T) {
		w := withUserPane(t)
		_ = addPane(w, userPane, "")
		kind, err := w.service().Report(ctx, command.ReportCommand{Caller: userPane, Phase: domain.Waiting, Note: "A or B?"})
		if s := w.ledger.Find(userPane); err != nil || kind != domain.Added || s.Note != "A or B?" {
			t.Errorf("Report() = %s, %v; remembered %+v", kind, err, s)
		}
	})
}

func TestSessionService_Remove(t *testing.T) {
	t.Parallel()
	t.Run("an added session goes off the board and stays open", func(t *testing.T) {
		w := withUserPane(t)
		_ = addPane(w, userPane, "")
		err := w.service().Remove(context.Background(), command.RemoveCommand{Caller: mainPane, Target: "1"})
		if err != nil || len(w.ledger.Sessions) != 0 || w.tabOf(userPane) == nil {
			t.Errorf("Remove() = %v; left %v", err, w.ledger.Sessions)
		}
	})
}

func TestSessionService_Others(t *testing.T) {
	t.Parallel()
	t.Run("the main session is not offered once it looked at the board", func(t *testing.T) {
		w := withUserPane(t)
		w.agents[mainPane] = &domain.Pane{Agent: "claude", SessionID: "main"}
		if _, err := w.service().List(context.Background(), mainPane, true); err != nil {
			t.Fatal(err)
		}
		// Another session that looks at the board does not become the main one.
		if _, err := w.service().List(context.Background(), userPane, false); err != nil {
			t.Fatal(err)
		}
		others, err := w.service().Others(context.Background())
		if err != nil || len(others) != 1 || others[0].ID != userPane {
			t.Errorf("Others() = %+v, %v", others, err)
		}
		checkError(t, addPane(w, mainPane, ""), "main_session", "w1:p1 is the main session")
	})
}
