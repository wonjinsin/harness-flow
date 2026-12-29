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

func askFrom(caller string) command.AskCommand {
	return command.AskCommand{Caller: caller, Repo: "api", Title: " why \n now ", Request: "why does it fail?"}
}

// ask opens one session and returns its pane.
func ask(t *testing.T, w *world, cmd command.AskCommand) string {
	t.Helper()
	var opened string
	if err := w.service().Ask(context.Background(), cmd, func(id, _ string) { opened = id }); err != nil {
		t.Fatalf("Ask() = %v", err)
	}
	return opened
}

func ignore(string, string) {}

func TestSessionService_Ask(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	t.Run("ask opens a session and sends it the request as written", func(t *testing.T) {
		w := newWorld(t)
		before := time.Now()
		id := ask(t, w, askFrom(mainPane))
		s := w.ledger.Find(id)
		if s == nil || s.Kind != domain.Ask || s.Repo != "api" || s.Title != "why now" || s.Folder != "/repos/api" {
			t.Fatalf("remembered %+v", s)
		}
		if s.Since.Before(before) || w.prompts[id] != "why does it fail?" || w.started[id].Folder != "/repos/api" {
			t.Errorf("since %v, prompt %q, started %+v", s.Since, w.prompts[id], w.started[id])
		}
	})
	t.Run("an asked session is given its rules as a file not as text", func(t *testing.T) {
		w := newWorld(t)
		id := ask(t, w, askFrom(mainPane))
		if got := w.started[id]; got.RulesPath != "/state/ask-rules.md" || got.Name != "ask-w1-p2" {
			t.Errorf("started %+v", got)
		}
	})
	t.Run("other kinds run with the default of claude", func(t *testing.T) {
		w := newWorld(t)
		if got := w.started[ask(t, w, askFrom(mainPane))].Choice; got != (domain.Choice{}) {
			t.Errorf("choice = %+v; want none", got)
		}
	})
	t.Run("the model and effort chosen for a session reach claude", func(t *testing.T) {
		w := newWorld(t)
		cmd := askFrom(mainPane)
		cmd.Choice = domain.Choice{Model: "sonnet", Effort: "high"}
		if got := w.started[ask(t, w, cmd)].Choice; got != cmd.Choice {
			t.Errorf("choice = %+v; want %+v", got, cmd.Choice)
		}
	})
	t.Run("the pane is remembered and told before claude starts", func(t *testing.T) {
		w := newWorld(t)
		var told string
		w.onStart = func(launch domain.Launch) {
			if w.isLocked || w.ledger.Find(launch.PaneID) == nil || told != launch.PaneID {
				t.Errorf("locked %v, remembered %v, told %q", w.isLocked, w.ledger.Find(launch.PaneID), told)
			}
		}
		if err := w.service().Ask(ctx, askFrom(mainPane), func(id, _ string) { told = id }); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("a new session whose claude does not start leaves no pane", func(t *testing.T) {
		w := newWorld(t)
		w.refuses["start"] = apperror.Fail("herdr_refused", "no luck")
		checkError(t, w.service().Ask(ctx, askFrom(mainPane), ignore), "herdr_refused", "no luck")
		if len(w.ledger.Sessions) != 0 || !slices.Equal(w.paneIDs(), []string{mainPane}) {
			t.Errorf("left %v and panes %v", w.ledger.Sessions, w.paneIDs())
		}
	})
	t.Run("a pane that cannot be closed again stays remembered", func(t *testing.T) {
		w := newWorld(t)
		w.refuses["start"] = apperror.Fail("herdr_refused", "no luck")
		w.refuses["close"] = apperror.Fail("herdr_refused", "stuck")
		checkError(t, w.service().Ask(ctx, askFrom(mainPane), ignore), "still_open", "no luck; still open: w1:p2")
		if w.ledger.Find("w1:p2") == nil {
			t.Error("the pane is forgotten")
		}
	})
	t.Run("ask reports a request that could not be sent", func(t *testing.T) {
		w := newWorld(t)
		w.refuses["prompt"] = apperror.Fail("herdr_refused", "blocked")
		checkError(t, w.service().Ask(ctx, askFrom(mainPane), ignore), "not_sent",
			"w1:p2 is open, but the request was not sent: blocked")
		if w.ledger.Find("w1:p2") == nil {
			t.Error("the open session is forgotten")
		}
	})
	t.Run("a session opens in a tab of its own while main is alone in its tab", func(t *testing.T) {
		w := newWorld(t)
		for range 5 {
			ask(t, w, askFrom(mainPane))
		}
		if !slices.Equal(w.labels(), []string{"1", "cos 2", "cos 3"}) {
			t.Fatalf("tabs %v", w.labels())
		}
		for i, want := range []int{1, 4, 1} {
			if got := len(w.tabs[i].rects); got != want {
				t.Errorf("tab %d holds %d panes; want %d", i+1, got, want)
			}
		}
	})
	t.Run("a session that opens another fills the free slot of its own tab", func(t *testing.T) {
		w := newWorld(t)
		first := ask(t, w, askFrom(mainPane))
		second := ask(t, w, askFrom(first))
		if w.tabOf(second) != w.tabOf(first) {
			t.Errorf("tabs %v", w.labels())
		}
	})
	t.Run("a session remembers the session that opened it", func(t *testing.T) {
		w := newWorld(t)
		first := ask(t, w, askFrom(mainPane))
		second := ask(t, w, askFrom(first))
		if got := []string{w.ledger.Find(first).Opener, w.ledger.Find(second).Opener}; got[0] != "" || got[1] != first {
			t.Errorf("opened by %q; want nobody and %s", got, first)
		}
	})
	t.Run("a tab of the user is left alone", func(t *testing.T) {
		w := newWorld(t)
		_, _ = w.NewTab(ctx, "w1", "notes")
		ask(t, w, askFrom(mainPane))
		if len(w.tabs[1].rects) != 1 {
			t.Errorf("the tab of the user holds %d panes", len(w.tabs[1].rects))
		}
	})
	t.Run("every slot taken opens nothing", func(t *testing.T) {
		w := newWorld(t)
		for range 13 {
			ask(t, w, askFrom(mainPane))
		}
		checkError(t, w.service().Ask(ctx, askFrom(mainPane), ignore), "no_seat",
			"every slot is taken (13), close a session first")
		if len(w.paneIDs()) != 14 {
			t.Errorf("%d panes; want 14", len(w.paneIDs()))
		}
	})
	t.Run("closed sessions take no slot", func(t *testing.T) {
		w := newWorld(t)
		for i := range 13 {
			w.add(string(rune('a'+i)), domain.Ask, nil)
		}
		ask(t, w, askFrom(mainPane))
	})
	t.Run("outside herdr nothing opens", func(t *testing.T) {
		w := newWorld(t)
		checkError(t, w.service().Ask(ctx, askFrom(""), ignore), "no_pane", "run it in a herdr pane")
	})
}
