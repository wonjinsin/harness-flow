package domain_test

import (
	"testing"
	"time"

	"cos/internal/core/domain"
)

func reviewOf(url, sessionID string) *domain.Session {
	s := domain.NewReview("api", "", url, now)
	s.SessionID = sessionID
	return s
}

func TestNewReview(t *testing.T) {
	t.Parallel()
	t.Run("a review holds the one pr it handles and is named after it", func(t *testing.T) {
		s := reviewOf(pullURL, "")
		if s.Kind != domain.Review || len(s.Pulls) != 1 || s.Pulls[0].URL != pullURL || s.Title != "api #7" {
			t.Errorf("review %+v", s)
		}
		if named := domain.NewReview("api", "login  fix", pullURL, now); named.Title != "login fix" {
			t.Errorf("title %q", named.Title)
		}
	})
	t.Run("a review runs on opus at xhigh unless others are chosen", func(t *testing.T) {
		s := reviewOf(pullURL, "")
		if got := s.Choose(domain.Choice{}); got != (domain.Choice{Model: "opus", Effort: "xhigh"}) {
			t.Errorf("choice %+v", got)
		}
		if got := s.Choose(domain.Choice{Effort: "low"}); got != (domain.Choice{Model: "opus", Effort: "low"}) {
			t.Errorf("choice %+v", got)
		}
	})
}

func TestSession_Observe_review(t *testing.T) {
	t.Parallel()
	t.Run("a review waits for the author or the merge and ends with its pr", func(t *testing.T) {
		s := reviewOf(pullURL, "abc")
		s.Look(domain.Pulls{pull()}, now)
		for _, phase := range []domain.Phase{domain.Author, domain.Merge} {
			s.Report(phase, "x")
			s.Observe(idle(), now)
			checkState(t, s, string(phase))
		}
		for how, why := range map[string]string{"merged": "merged", "closed": "closed"} {
			s := reviewOf(pullURL, "abc")
			s.Report(domain.Author, "x")
			over := pull(merged)
			if how == "closed" {
				over = pull(closed)
			}
			s.Look(domain.Pulls{over}, now)
			s.Observe(idle(), now)
			if s.State != "done" || s.Why != why {
				t.Errorf("%s: %s/%s", how, s.State, s.Why)
			}
		}
	})
	t.Run("a reviewer has no news", func(t *testing.T) {
		s := reviewOf(pullURL, "abc")
		for range 2 {
			asked := commented(post("c1", "bob", "why?", now.Add(-time.Hour)))
			s.Look(domain.Pulls{pull(checks(domain.ChecksFailed), asked)}, now)
			if news := s.News(now); len(news) != 0 {
				t.Errorf("news %+v", news[0])
			}
		}
		s.Observe(idle(), now)
		checkState(t, s, "idle")
	})
}

func TestLedger_ReviewOf(t *testing.T) {
	t.Parallel()
	open := domain.Panes{{ID: "w1:p2"}}
	t.Run("a review of the same pr goes on with the last closed one", func(t *testing.T) {
		l := &domain.Ledger{}
		l.Add("w1:p7", reviewOf(pullURL, "first"))
		l.Add("w1:p8", reviewOf(pullURL, "second"))
		l.Add("w1:p9", reviewOf(pullURL+"1", "other"))
		l.Notice(open, now)
		got, err := l.ReviewOf(pullURL, open, now)
		if err != nil || got == nil || got.SessionID != "second" {
			t.Errorf("ReviewOf() = %+v, %v", got, err)
		}
		if got, _ := l.ReviewOf(pullURL, open, now.Add(threeDays)); got != nil {
			t.Errorf("after three days it goes on with %+v", got)
		}
	})
	t.Run("a review never goes on with an asked session", func(t *testing.T) {
		l := &domain.Ledger{}
		l.Add("w1:p8", ownerOf(domain.Ask, pull()))
		l.Add("w1:p9", ownerOf(domain.Work, pull()))
		if got, err := l.ReviewOf(pullURL, open, now); got != nil || err != nil {
			t.Errorf("ReviewOf() = %+v, %v", got, err)
		}
	})
	t.Run("a pr is reviewed in one session at a time", func(t *testing.T) {
		l := &domain.Ledger{}
		l.Add("w1:p2", reviewOf(pullURL, "abc"))
		_, err := l.ReviewOf(pullURL, open, now)
		checkCode(t, err, "already_reviews")
	})
}
