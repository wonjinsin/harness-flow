package service_test

import (
	"context"
	"testing"

	"cos/internal/core/domain"
	"cos/internal/core/port/in/command"
	"cos/internal/pkg/apperror"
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
		if s == nil || s.Kind != domain.Added || s.SessionID != "mine" {
			t.Fatalf("remembered %+v", s)
		}
		if s.Repo != "repo of /repos/ovis" || s.HasWorktree() {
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
	t.Run("a session whose repository cannot be read is not added", func(t *testing.T) {
		w := withUserPane(t)
		w.refuses["repo"] = apperror.Fail("program_failed", "git: too slow")
		checkError(t, addPane(w, userPane, ""), "program_failed", "git: too slow")
		if len(w.ledger.Sessions) != 0 {
			t.Errorf("remembered %v", w.ledger.Sessions)
		}
	})
	t.Run("the board names the repository that an added session moved to", func(t *testing.T) {
		w := withUserPane(t)
		_ = addPane(w, userPane, "")
		check := func(want string) {
			t.Helper()
			if _, _, err := w.service().Check(ctx); err != nil || w.ledger.Find(userPane).Repo != want {
				t.Errorf("Check() = %v; it is in %s, want %s", err, w.ledger.Find(userPane).Repo, want)
			}
		}
		w.agents[userPane].Folder = "/repos/web"
		check("repo of /repos/web")
		w.agents[userPane].Folder, w.refuses["repo"] = "/repos/api", apperror.Fail("program_failed", "git: too slow")
		check("repo of /repos/web")
		w.refuses["repo"], w.agents[userPane].Agent = nil, ""
		check("repo of /repos/web")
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
	t.Run("the user can go to an added session", func(t *testing.T) {
		w := withUserPane(t)
		_ = addPane(w, userPane, "")
		err := w.service().Focus(ctx, command.FocusCommand{Caller: mainPane, Target: "1"})
		if err != nil || len(w.keys) != 1 || w.keys[0] != "focus "+userPane {
			t.Errorf("Focus() = %v; keys %v", err, w.keys)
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
