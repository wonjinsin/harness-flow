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

func closeAll(w *world, targets ...string) ([]string, error) {
	var closed []string
	cmd := command.CloseCommand{Caller: mainPane, Targets: targets}
	err := w.service().Close(context.Background(), cmd, func(id string) { closed = append(closed, id) })
	return closed, err
}

// withThree opens three sessions and returns their panes.
func withThree(t *testing.T) (*world, []string) {
	t.Helper()
	w := newWorld(t)
	return w, []string{ask(t, w, askFrom(mainPane)), ask(t, w, askFrom(mainPane)), ask(t, w, askFrom(mainPane))}
}

func TestSessionService_Close(t *testing.T) {
	t.Parallel()
	t.Run("close closes the pane and keeps its session id", func(t *testing.T) {
		w, opened := withThree(t)
		closed, err := closeAll(w, opened[1])
		if err != nil || !slices.Equal(closed, opened[1:2]) || w.tabOf(opened[1]) != nil {
			t.Errorf("closed %v, %v; panes %v", closed, err, w.paneIDs())
		}
		if s := w.ledger.Find(opened[1]); s.SessionID != "id-"+opened[1] {
			t.Errorf("kept %+v", s)
		}
	})
	t.Run("close takes the numbers of the board", func(t *testing.T) {
		w, opened := withThree(t)
		if closed, err := closeAll(w, "3", "1"); err != nil || !slices.Equal(closed, []string{opened[2], opened[0]}) {
			t.Errorf("closed %v, %v", closed, err)
		}
	})
	t.Run("nothing closes when one target is wrong", func(t *testing.T) {
		w, opened := withThree(t)
		closed, err := closeAll(w, opened[0], "9")
		checkError(t, err, "no_number", "no open session has the number 9")
		if len(closed) != 0 || len(w.paneIDs()) != 4 {
			t.Errorf("closed %v; panes %v", closed, w.paneIDs())
		}
	})
	t.Run("close refuses a pane cos did not open", func(t *testing.T) {
		w, _ := withThree(t)
		_, err := closeAll(w, mainPane)
		checkError(t, err, "not_ours", "cos did not open w1:p1")
	})
	t.Run("one that stays open does not undo those before it", func(t *testing.T) {
		w, opened := withThree(t)
		w.refuses["close "+opened[1]] = apperror.Fail("herdr_refused", "stuck")
		closed, err := closeAll(w, opened...)
		checkError(t, err, "still_open", "stuck; still open: w1:p3 w1:p4")
		if !slices.Equal(closed, opened[:1]) || !slices.Equal(w.paneIDs(), []string{mainPane, "w1:p3", "w1:p4"}) {
			t.Errorf("closed %v; panes %v", closed, w.paneIDs())
		}
	})
	t.Run("a pane that is gone already is no failure", func(t *testing.T) {
		w, opened := withThree(t)
		delete(w.tabOf(opened[0]).rects, opened[0])
		if closed, err := closeAll(w, opened[0]); err != nil || !slices.Equal(closed, opened[:1]) {
			t.Errorf("closed %v, %v", closed, err)
		}
	})
}

func reopen(w *world, paneID string) (string, error) {
	var opened string
	cmd := command.ReopenCommand{Caller: mainPane, PaneID: paneID}
	err := w.service().Reopen(context.Background(), cmd, func(id, _ string) { opened = id })
	return opened, err
}

func TestSessionService_Reopen(t *testing.T) {
	t.Parallel()
	closed := func(t *testing.T) (*world, string) {
		w := newWorld(t)
		s := w.add("w9:p9", domain.Ask, func(s *domain.Session) {
			s.SessionID, s.ClosedAt, s.Folder = "old", time.Now().Add(-time.Hour), "/repos/web"
		})
		return w, s.PaneID
	}
	t.Run("a conversation that goes on in another pane is not opened a second time", func(t *testing.T) {
		w, before := closed(t)
		w.openPane(userPane)
		w.agents[userPane] = &domain.Pane{Agent: "claude", SessionID: "old"}
		_, err := reopen(w, before)
		checkError(t, err, "goes_on", "the session of w9:p9 goes on in w1:p20: end it there first")
		if len(w.started) != 0 || len(w.paneIDs()) != 2 || w.ledger.Find(before) == nil {
			t.Errorf("started %v; panes %v", w.started, w.paneIDs())
		}
		w.agents[userPane].Agent = ""
		if _, err := reopen(w, before); err != nil {
			t.Errorf("Reopen() = %v after Claude ended there", err)
		}
	})
	t.Run("reopen resumes the session in a new pane", func(t *testing.T) {
		w, old := closed(t)
		id, err := reopen(w, old)
		if got := w.started[id]; err != nil || got.SessionID != "old" || got.Folder != "/repos/web" {
			t.Errorf("Reopen() = %s, %v; started %+v", id, err, got)
		}
		if len(w.prompts) != 0 {
			t.Errorf("it was told %v", w.prompts)
		}
	})
	t.Run("reopen moves the entry and restarts its three days", func(t *testing.T) {
		w, old := closed(t)
		id, _ := reopen(w, old)
		s := w.ledger.Find(id)
		if len(w.ledger.Sessions) != 1 || s == nil || !s.ClosedAt.IsZero() {
			t.Errorf("remembered %+v", w.ledger.Sessions)
		}
	})
	t.Run("a session that main reopens is still the one its opener opened", func(t *testing.T) {
		w, old := closed(t)
		w.ledger.Find(old).Opener = "w1:p5"
		id, _ := reopen(w, old)
		if got := w.ledger.Find(id).Opener; got != "w1:p5" {
			t.Errorf("opened by %q; want w1:p5", got)
		}
	})
	t.Run("reopen tells an asked session how to report again", func(t *testing.T) {
		w, old := closed(t)
		id, _ := reopen(w, old)
		if got := w.started[id].RulesPath; got != "/state/ask-rules.md" {
			t.Errorf("rules %q", got)
		}
	})
	t.Run("a resumed session stays when its claude does not start", func(t *testing.T) {
		w, old := closed(t)
		w.refuses["start"] = apperror.Fail("herdr_refused", "no answer")
		id, err := reopen(w, old)
		checkError(t, err, "not_resumed", "no answer; Claude may be asking how to resume: answer it in w1:p2")
		if w.ledger.Find(id) == nil || w.tabOf(id) == nil {
			t.Errorf("remembered %+v; panes %v", w.ledger.Sessions, w.paneIDs())
		}
	})
	t.Run("a shell that is busy asks nothing", func(t *testing.T) {
		w, old := closed(t)
		w.refuses["start"] = apperror.Fail("shell_busy", "busy")
		_, err := reopen(w, old)
		checkError(t, err, "shell_busy", "busy; Claude is not running in w1:p2: close it and reopen it")
	})
	t.Run("a session that is open is not opened again", func(t *testing.T) {
		w := newWorld(t)
		id := ask(t, w, askFrom(mainPane))
		_, err := reopen(w, id)
		checkError(t, err, "still_open", "w1:p2 is still open")
		if len(w.paneIDs()) != 2 {
			t.Errorf("panes %v", w.paneIDs())
		}
	})
}

func TestSessionService_Focus(t *testing.T) {
	t.Parallel()
	focus := func(w *world, target string, isReleased bool) error {
		cmd := command.FocusCommand{Caller: mainPane, Target: target, IsReleased: isReleased}
		return w.service().Focus(context.Background(), cmd)
	}
	t.Run("focus gives the keyboard back to the asking pane before it moves", func(t *testing.T) {
		w, opened := withThree(t)
		err := focus(w, "2", true)
		if want := []string{"esc " + mainPane, "focus " + opened[1]}; err != nil || !slices.Equal(w.keys, want) {
			t.Errorf("keys %v, %v", w.keys, err)
		}
	})
	t.Run("focus without release presses no key", func(t *testing.T) {
		w, opened := withThree(t)
		if err := focus(w, opened[1], false); err != nil || !slices.Equal(w.keys, []string{"focus " + opened[1]}) {
			t.Errorf("keys %v, %v", w.keys, err)
		}
	})
	t.Run("focus refuses a pane cos did not open", func(t *testing.T) {
		w, _ := withThree(t)
		checkError(t, focus(w, mainPane, true), "not_ours", "cos did not open w1:p1")
		if len(w.keys) != 0 {
			t.Errorf("keys %v", w.keys)
		}
	})
}
