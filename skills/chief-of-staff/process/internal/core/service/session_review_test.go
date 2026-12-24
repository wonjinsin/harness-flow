package service_test

import (
	"context"
	"testing"
	"time"

	"cos/internal/core/domain"
	"cos/internal/core/port/in/command"
)

func review(w *world, choice domain.Choice) (paneID, resumed string, err error) {
	cmd := command.ReviewCommand{Caller: mainPane, Repo: "api", URL: pullURL, Choice: choice}
	err = w.service().Review(context.Background(), cmd, func(id, old string) { paneID, resumed = id, old })
	return paneID, resumed, err
}

func TestSessionService_Review(t *testing.T) {
	t.Parallel()
	opus := domain.Choice{Model: "opus", Effort: "xhigh"}
	t.Run("a review opens in the checkout and is told only the link", func(t *testing.T) {
		w := newWorld(t)
		id, resumed, err := review(w, domain.Choice{})
		if err != nil || resumed != "" {
			t.Fatalf("Review() = %s, %q, %v", id, resumed, err)
		}
		got := w.started[id]
		if got.Folder != "/repos/api" || got.RulesPath != "/state/review-rules.md" || got.Choice != opus {
			t.Errorf("started %+v", got)
		}
		if w.prompts[id] != "Review this pull request: "+pullURL {
			t.Errorf("told %q", w.prompts[id])
		}
	})
	t.Run("a request goes on with the closed session that had it", func(t *testing.T) {
		w := newWorld(t)
		old := domain.NewReview("api", "", pullURL, time.Now())
		old.Folder, old.SessionID = "/repos/api", "old"
		w.ledger.Add("w9:p9", old)
		id, resumed, err := review(w, domain.Choice{})
		if err != nil || resumed != "w9:p9" || w.started[id].SessionID != "old" || w.started[id].Choice != opus {
			t.Errorf("Review() = %s, %q, %v; started %+v", id, resumed, err, w.started[id])
		}
		if len(w.ledger.Sessions) != 1 || w.prompts[id] == "" {
			t.Errorf("remembers %d sessions, told %q", len(w.ledger.Sessions), w.prompts[id])
		}
	})
	t.Run("a reopened review runs on opus at xhigh", func(t *testing.T) {
		w := newWorld(t)
		old := domain.NewReview("api", "", pullURL, time.Now())
		old.SessionID = "old"
		w.ledger.Add("w9:p9", old)
		if id, err := reopen(w, "w9:p9"); err != nil || w.started[id].Choice != opus {
			t.Errorf("Reopen() = %s, %v; started %+v", id, err, w.started[id])
		}
	})
}
