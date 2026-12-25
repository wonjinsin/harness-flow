package domain_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"cos/internal/core/domain"
)

var longAgo = now.Add(-time.Hour)

// ownerOf is a session whose pull request was looked at once.
func ownerOf(kind domain.Kind, p *domain.Pull) *domain.Session {
	s := newSession(kind)
	if kind == domain.Work {
		s = domain.NewWork("api", "why", domain.NewWorktree("/repos/api", "fix"), now)
	}
	s.SessionID = "abc"
	s.OwnPulls([]string{p.URL})
	s.Look(domain.Pulls{p}, now)
	return s
}

// newsOf puts the news in one line: the kind of each need by its ID.
func newsOf(s *domain.Session, at time.Time) string {
	var words []string
	for _, item := range s.News(at) {
		for _, need := range item.Needs {
			words = append(words, fmt.Sprintf("%s=%s", need.Kind, need.ID))
		}
	}
	return strings.Join(words, ", ")
}

func checkNews(t *testing.T, s *domain.Session, at time.Time, want string) {
	t.Helper()
	if got := newsOf(s, at); got != want {
		t.Errorf("news %q; want %q", got, want)
	}
}

func tellAll(s *domain.Session, at time.Time) {
	var ids []string
	for _, item := range s.News(at) {
		for _, need := range item.Needs {
			ids = append(ids, need.ID)
		}
	}
	s.MarkTold(ids, at)
}

func TestSession_News(t *testing.T) {
	t.Parallel()
	question := commented(post("c1", "bob", "why?", longAgo))
	t.Run("news stays until it was told", func(t *testing.T) {
		s := ownerOf(domain.Work, pull(checks(domain.ChecksFailed)))
		checkNews(t, s, now, "ci=ci sha1")
		s.Look(domain.Pulls{pull(checks(domain.ChecksFailed))}, now)
		checkNews(t, s, now, "ci=ci sha1")
		tellAll(s, now)
		checkNews(t, s, now, "")
	})
	t.Run("each approval that can be merged is told once", func(t *testing.T) {
		s := ownerOf(domain.Work, pull())
		checkNews(t, s, now, "ready=ready sha1")
		tellAll(s, now)
		s.Look(domain.Pulls{pull()}, now)
		checkNews(t, s, now, "")
		s.Look(domain.Pulls{pull(head("sha2"))}, now)
		checkNews(t, s, now, "ready=ready sha2")
	})
	t.Run("an approval with failing checks or open comments is not ready news", func(t *testing.T) {
		s := ownerOf(domain.Work, pull(approvedBy("alice", "sha1"), checks(domain.ChecksFailed), question))
		checkNews(t, s, now, "comments=c1, ci=ci sha1")
	})
	t.Run("each conflict is told once and remembered while github works it out", func(t *testing.T) {
		s := ownerOf(domain.Work, pull(conflict(domain.Yes)))
		checkNews(t, s, now, "conflict=conflict "+pullURL)
		tellAll(s, now)
		for _, answer := range []domain.Answer{domain.Unknown, domain.Yes} {
			next := pull(conflict(answer), head("sha2"))
			s.Look(domain.Pulls{next}, now)
			checkNews(t, s, now, "")
		}
		s.Look(domain.Pulls{pull(head("sha2"))}, now)
		tellAll(s, now)
		s.Look(domain.Pulls{pull(conflict(domain.Yes), head("sha2"))}, now)
		checkNews(t, s, now, "conflict=conflict "+pullURL)
	})
	t.Run("a merge that can be done stays told while github works out the conflict again", func(t *testing.T) {
		s := ownerOf(domain.Work, pull())
		tellAll(s, now)
		s.Look(domain.Pulls{pull(conflict(domain.Unknown))}, now)
		if s.Pulls[0].IsReady(now) {
			t.Error("it is ready although nobody knows about the conflict")
		}
		s.Look(domain.Pulls{pull()}, now)
		checkNews(t, s, now, "")
	})
	t.Run("checks that pass while github works out the conflict make no merge that can be done", func(t *testing.T) {
		s := ownerOf(domain.Work, pull(checks(domain.ChecksRunning)))
		s.Look(domain.Pulls{pull(conflict(domain.Unknown))}, now)
		checkNews(t, s, now, "")
		s.Look(domain.Pulls{pull()}, now)
		checkNews(t, s, now, "ready=ready sha1")
	})
	t.Run("checks that could not be read for a while are no news", func(t *testing.T) {
		for _, known := range []domain.Checks{domain.ChecksFailed, domain.ChecksOK} {
			s := ownerOf(domain.Work, pull(checks(known)))
			s.MarkTold([]string{"ci sha1", "ready sha1"}, now)
			s.Look(domain.Pulls{pull(checks(domain.ChecksUnknown))}, now)
			checkNews(t, s, now, "")
			s.Look(domain.Pulls{pull(checks(known))}, now)
			checkNews(t, s, now, "")
		}
	})
	t.Run("a comment is held while its reviewer may write more", func(t *testing.T) {
		s := ownerOf(domain.Work, pull(commented(post("c1", "bob", "why?", now))))
		checkNews(t, s, now.Add(5*time.Minute-1), "")
		checkNews(t, s, now.Add(5*time.Minute), "comments=c1")
	})
	t.Run("a held comment holds nothing else", func(t *testing.T) {
		s := ownerOf(domain.Work, pull(commented(post("c1", "bob", "why?", now)), checks(domain.ChecksFailed)))
		checkNews(t, s, now, "ci=ci sha1")
	})
	t.Run("a merged pr only has news when someone comments", func(t *testing.T) {
		s := ownerOf(domain.Work, pull(merged, checks(domain.ChecksFailed), conflict(domain.Yes)))
		checkNews(t, s, now, "")
		s.Look(domain.Pulls{pull(merged, commented(post("c1", "bob", "why?", now)))}, now)
		checkNews(t, s, now, "comments=c1")
	})
	t.Run("a pr closed without a merge has no news", func(t *testing.T) {
		checkNews(t, ownerOf(domain.Work, pull(closed, question, checks(domain.ChecksFailed))), now, "")
	})
	t.Run("a ticket hears every comment since it opened its pr", func(t *testing.T) {
		checkNews(t, ownerOf(domain.Work, pull(question)), now, "comments=c1")
	})
	t.Run("an asked session knows the comments that were there before it", func(t *testing.T) {
		s := ownerOf(domain.Ask, pull(question))
		checkNews(t, s, now, "")
		s.Look(domain.Pulls{pull(question, commented(post("c2", "bob", "and this?", longAgo)))}, now)
		checkNews(t, s, now, "comments=c2")
	})
	t.Run("an asked session knows the comments of each pr it takes later", func(t *testing.T) {
		s := ownerOf(domain.Ask, pull())
		other := pull(question)
		other.URL = "https://github.com/me/web/pull/2"
		s.OwnPulls([]string{other.URL})
		s.Look(domain.Pulls{pull()}, now)
		s.Look(domain.Pulls{pull(), other}, now)
		checkNews(t, s, now, "")
		again := pull(question, commented(post("c2", "bob", "and this?", longAgo)))
		again.URL = other.URL
		s.Look(domain.Pulls{pull(), again}, now)
		checkNews(t, s, now, "comments=c2")
	})
	t.Run("the first look counts only once the pr could be read", func(t *testing.T) {
		s := newSession(domain.Ask)
		s.OwnPulls([]string{pullURL})
		s.Look(domain.Pulls{}, now)
		s.Look(domain.Pulls{pull(question)}, now)
		checkNews(t, s, now, "")
	})
	t.Run("a pr that could not be read keeps what was known", func(t *testing.T) {
		s := ownerOf(domain.Work, pull(question))
		tellAll(s, now)
		s.Look(domain.Pulls{}, now)
		s.Look(domain.Pulls{pull(question)}, now)
		checkNews(t, s, now, "")
	})
}

func TestSession_Observe_pulls(t *testing.T) {
	t.Parallel()
	question := commented(post("c1", "bob", "why?", longAgo))
	told := now.Add(-time.Minute)
	// at looks at a session of the kind whose news were told a minute ago.
	at := func(t *testing.T, s *domain.Session, state, why string) {
		t.Helper()
		tellAll(s, told)
		s.Observe(idle(), now)
		if s.State != state || s.Why != why {
			t.Errorf("state %s/%s; want %s/%s", s.State, s.Why, state, why)
		}
	}
	t.Run("the state of a ticket follows its pr", func(t *testing.T) {
		at(t, ownerOf(domain.Work, pull()), "ready", "")
		at(t, ownerOf(domain.Work, pull(checks(domain.ChecksRunning))), "review", "")
		at(t, ownerOf(domain.Work, pull(checks(domain.ChecksFailed))), "waiting", "ci")
		at(t, ownerOf(domain.Work, pull(checks(domain.ChecksFailed), conflict(domain.Yes))), "waiting", "conflict")
		at(t, ownerOf(domain.Work, pull(checks(domain.ChecksFailed), question)), "waiting", "comments")
	})
	t.Run("what the ticket asks comes before what its pr needs", func(t *testing.T) {
		s := ownerOf(domain.Work, pull(checks(domain.ChecksFailed)))
		s.Report(domain.Waiting, "A or B?")
		at(t, s, "waiting", "")
	})
	t.Run("a ticket without a pr shows what it said", func(t *testing.T) {
		s := domain.NewWork("api", "why", domain.Worktree{Branch: "fix"}, now)
		at(t, s, "idle", "")
		s.Report(domain.Waiting, "A or B?")
		at(t, s, "waiting", "")
	})
	t.Run("a ticket is about to work until shortly after it was told", func(t *testing.T) {
		s := ownerOf(domain.Work, pull(checks(domain.ChecksFailed)))
		s.Observe(idle(), now)
		checkState(t, s, "working")
		tellAll(s, now)
		s.Observe(idle(), now.Add(30*time.Second-1))
		checkState(t, s, "working")
		s.Observe(idle(), now.Add(30*time.Second))
		checkState(t, s, "waiting")
	})
	t.Run("a comment of a review that may go on is not the users turn", func(t *testing.T) {
		at(t, ownerOf(domain.Work, pull(commented(post("c1", "bob", "why?", now)))), "review", "")
	})
	t.Run("a comment after the merge keeps a ticket open until it is answered", func(t *testing.T) {
		at(t, ownerOf(domain.Work, pull(merged, commented(post("c1", "bob", "why?", now)))), "waiting", "comments")
		answered := commented(post("c1", "bob", "why?", now), post("c2", "me", "so", now.Add(1)))
		at(t, ownerOf(domain.Work, pull(merged, answered)), "done", "merged")
	})
	t.Run("a ticket opened again for a late comment is not done", func(t *testing.T) {
		s := ownerOf(domain.Work, pull(merged, commented(post("c1", "bob", "why?", now))))
		s.Report(domain.Done, "x")
		at(t, s, "waiting", "comments")
	})
	t.Run("a ticket is done when every pr is over", func(t *testing.T) {
		s := ownerOf(domain.Work, pull(merged))
		at(t, s, "done", "merged")
		other := pull()
		other.URL += "1"
		s.OwnPulls([]string{other.URL})
		s.Look(domain.Pulls{other}, now)
		at(t, s, "ready", "")
		over := pull(closed)
		over.URL = other.URL
		s.Look(domain.Pulls{over}, now)
		at(t, s, "done", "closed")
	})
	t.Run("a ticket that ends without a pr is done when it says so", func(t *testing.T) {
		s := domain.NewWork("api", "why", domain.Worktree{Branch: "fix"}, now)
		s.Report(domain.Done, "a duplicate")
		at(t, s, "done", "")
	})
	t.Run("a merged ticket with uncommitted files is not done", func(t *testing.T) {
		s := ownerOf(domain.Work, pull(merged))
		s.Uncommitted = 2
		at(t, s, "waiting", "uncommitted")
	})
	t.Run("the merge answers what the ticket asked but not what it asks later", func(t *testing.T) {
		s := ownerOf(domain.Work, pull())
		s.Report(domain.Waiting, "merge?")
		s.Look(domain.Pulls{pull(merged)}, now)
		at(t, s, "done", "merged")
		s.Report(domain.Waiting, "clean up too?")
		s.Look(domain.Pulls{pull(merged)}, now)
		at(t, s, "waiting", "")
	})
	t.Run("a ticket that goes on after a merge is not done", func(t *testing.T) {
		s := ownerOf(domain.Work, pull(merged))
		s.Report(domain.Build, "the second part")
		at(t, s, "idle", "")
	})
	t.Run("an asked session waits for the review of its pr until the merge", func(t *testing.T) {
		s := ownerOf(domain.Ask, pull(checks(domain.ChecksRunning)))
		s.Report(domain.Done, "answered")
		at(t, s, "review", "")
		s.Look(domain.Pulls{pull(merged)}, now)
		at(t, s, "done", "merged")
	})
	t.Run("an asked session waits for the review of my pr until it is merged", func(t *testing.T) {
		s := ownerOf(domain.Ask, pull(checks(domain.ChecksRunning)))
		at(t, s, "review", "")
	})
	t.Run("a merge leaves what an asked session asks", func(t *testing.T) {
		s := ownerOf(domain.Ask, pull())
		s.Report(domain.Waiting, "anything else?")
		s.Look(domain.Pulls{pull(merged)}, now)
		at(t, s, "waiting", "")
	})
}

func TestSession_Step(t *testing.T) {
	t.Parallel()
	t.Run("a ticket shows how far it is and the others show nothing", func(t *testing.T) {
		s := domain.NewWork("api", "why", domain.Worktree{Branch: "fix"}, now)
		check := func(want int) {
			t.Helper()
			if got := s.Step(); got != want {
				t.Errorf("step %d; want %d", got, want)
			}
		}
		check(1)
		s.Report(domain.Build, "x")
		check(2)
		s.OwnPulls([]string{pullURL})
		check(3)
		s.Look(domain.Pulls{pull(func(f *domain.PullFacts) { f.HasPendingRequest = true })}, now)
		check(3)
		s.Look(domain.Pulls{pull(approvedBy("alice", "sha1"))}, now)
		check(4)
		s.Look(domain.Pulls{pull(merged)}, now)
		check(5)
		if got := ownerOf(domain.Ask, pull()).Step(); got != 0 {
			t.Errorf("an asked session is at step %d", got)
		}
	})
}

func TestLedger_pulls(t *testing.T) {
	t.Parallel()
	open := domain.Panes{{ID: "w1:p2"}}
	ledger := func(sessions ...*domain.Session) *domain.Ledger {
		l := &domain.Ledger{}
		for i, s := range sessions {
			l.Add(fmt.Sprintf("w1:p%d", i+2), s)
		}
		return l
	}
	question := commented(post("c1", "bob", "why?", longAgo))
	t.Run("only pull requests that can bring news are asked for", func(t *testing.T) {
		other := pull()
		other.URL += "1"
		l := ledger(ownerOf(domain.Work, pull()), ownerOf(domain.Ask, pull()), ownerOf(domain.Work, other),
			newSession(domain.Ask))
		l.Notice(open, now)
		if got := l.PullsToAsk(open, now); strings.Join(got, " ") != pullURL+" "+other.URL {
			t.Errorf("asks for %v", got)
		}
		if got := l.PullsToAsk(open, now.Add(threeDays)); strings.Join(got, " ") != pullURL {
			t.Errorf("after three days asks for %v", got)
		}
	})
	t.Run("a late comment names the closed ticket until it is open again", func(t *testing.T) {
		l := ledger(newSession(domain.Ask), ownerOf(domain.Work, pull(merged, question)))
		late := l.Late(open, now)
		if len(late) != 1 || late[0].PaneID != "w1:p3" || late[0].URL != pullURL || len(l.News(open, now)) != 0 {
			t.Errorf("late %+v, news %+v", late, l.News(open, now))
		}
		both := domain.Panes{{ID: "w1:p2"}, {ID: "w1:p3"}}
		news := l.News(both, now)
		if len(l.Late(both, now)) != 0 || len(news) != 1 || news[0].PaneID != "w1:p3" || news[0].SessionID != "abc" {
			t.Errorf("late %+v, news %+v", l.Late(both, now), news)
		}
	})
	t.Run("a closed ticket opens again only once its reviewer is done", func(t *testing.T) {
		l := ledger(newSession(domain.Ask), ownerOf(domain.Work, pull(commented(post("c1", "bob", "why?", now)))))
		if len(l.Late(open, now)) != 0 || len(l.Late(open, now.Add(5*time.Minute))) != 1 {
			t.Errorf("late %+v, then %+v", l.Late(open, now), l.Late(open, now.Add(5*time.Minute)))
		}
	})
	t.Run("only a new comment brings a closed ticket back", func(t *testing.T) {
		l := ledger(newSession(domain.Ask), ownerOf(domain.Work, pull(checks(domain.ChecksFailed))))
		if got := l.Late(open, now); len(got) != 0 {
			t.Errorf("late %+v", got)
		}
	})
	t.Run("a session whose id is not known yet gets no news", func(t *testing.T) {
		s := ownerOf(domain.Work, pull())
		s.SessionID = ""
		if got := ledger(s).News(open, now); len(got) != 0 {
			t.Errorf("news %+v", got)
		}
	})
}
