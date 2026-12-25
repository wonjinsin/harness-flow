package domain_test

import (
	"slices"
	"testing"
	"time"

	"cos/internal/core/domain"
)

const pullURL = "https://github.com/me/api/pull/7"

// facts is an open pull request of mine that nothing keeps from being merged and nobody has to approve.
func facts(changes ...func(*domain.PullFacts)) *domain.PullFacts {
	f := &domain.PullFacts{URL: pullURL, State: domain.Open, Checks: domain.ChecksOK, Conflict: domain.No, Head: "sha1"}
	for _, change := range changes {
		change(f)
	}
	return f
}

func pull(changes ...func(*domain.PullFacts)) *domain.Pull {
	return domain.NewPull(facts(changes...), "me")
}

func post(id, author, body string, at time.Time) *domain.Post {
	return &domain.Post{ID: id, Author: author, IsPerson: true, Body: body, At: at}
}

func commented(posts ...*domain.Post) func(*domain.PullFacts) {
	return func(f *domain.PullFacts) { f.Comments = append(f.Comments, posts...) }
}

func reviewed(posts ...*domain.Post) func(*domain.PullFacts) {
	return func(f *domain.PullFacts) { f.Reviews = append(f.Reviews, posts...) }
}

func approvedBy(author, head string) func(*domain.PullFacts) {
	return func(f *domain.PullFacts) {
		f.Reviews = append(f.Reviews, post("review of "+author, author, "", now.Add(-time.Hour)))
		f.Opinions = append(f.Opinions, &domain.Opinion{Author: author, IsApproval: true, Head: head})
	}
}

func checks(c domain.Checks) func(*domain.PullFacts) {
	return func(f *domain.PullFacts) { f.Checks = c }
}

func conflict(a domain.Answer) func(*domain.PullFacts) {
	return func(f *domain.PullFacts) { f.Conflict = a }
}

func merged(f *domain.PullFacts) { f.State, f.MergedAt = domain.Merged, now.Add(-time.Hour) }

func closed(f *domain.PullFacts) { f.State = domain.Closed }

func draft(f *domain.PullFacts) { f.IsDraft = true }

func head(sha string) func(*domain.PullFacts) { return func(f *domain.PullFacts) { f.Head = sha } }

func TestPull_IsReady(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		pull *domain.Pull
		want bool
	}{
		{"no approval is needed when nobody was asked and nobody reviewed", pull(), true},
		{"an approval of the newest commit counts", pull(approvedBy("alice", "sha1")), true},
		{"an approval of an older commit does not count", pull(approvedBy("alice", "sha0")), false},
		{"a review that is asked for is waited for",
			pull(func(f *domain.PullFacts) { f.HasPendingRequest = true }), false},
		{"github requires an approval", pull(func(f *domain.PullFacts) { f.Decision = domain.ReviewRequired }), false},
		{"one approval is not enough when github requires more",
			pull(approvedBy("alice", "sha1"), func(f *domain.PullFacts) { f.Decision = domain.ReviewRequired }), false},
		{"a reviewer who only thanked has not approved", pull(reviewed(post("r", "bob", "thanks", now))), false},
		{"a bot that reviewed is no reviewer", pull(reviewed(&domain.Post{ID: "r", Author: "bot", At: now})), true},
		{"a reviewer who asks for changes keeps it from the merge", pull(approvedBy("alice", "sha1"),
			func(f *domain.PullFacts) {
				f.Opinions = append(f.Opinions, &domain.Opinion{Author: "bob", Head: "sha1"})
			}), false},
		{"a draft is not ready", pull(draft), false},
		{"checks that run are waited for", pull(checks(domain.ChecksRunning)), false},
		{"checks that failed keep it from the merge", pull(checks(domain.ChecksFailed)), false},
		{"checks that could not be read keep it from the merge", pull(checks(domain.ChecksUnknown)), false},
		{"a conflict keeps it from the merge", pull(conflict(domain.Yes)), false},
		{"a conflict that github has not worked out yet is not none", pull(conflict(domain.Unknown)), false},
		{"an open comment keeps it from the merge", pull(commented(post("c", "bob", "why?", now))), false},
		{"a merged pull request is not ready", pull(merged), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.pull.IsReady(now); got != tc.want {
				t.Errorf("IsReady() = %v; want %v", got, tc.want)
			}
		})
	}
	t.Run("without checks a new commit is ready after two minutes", func(t *testing.T) {
		s := ownerOf(domain.Work, pull(checks(domain.ChecksNone)))
		for after, want := range map[time.Duration]bool{119 * time.Second: false, 2 * time.Minute: true} {
			if got := s.Pulls[0].IsReady(now.Add(after)); got != want {
				t.Errorf("after %v IsReady() = %v", after, got)
			}
		}
		s.Look(domain.Pulls{pull(checks(domain.ChecksNone), head("sha2"))}, now.Add(time.Hour))
		if s.Pulls[0].IsReady(now.Add(time.Hour + time.Minute)) {
			t.Error("the next commit is ready at once")
		}
		s.Look(domain.Pulls{pull(checks(domain.ChecksNone), head("sha2"))}, now.Add(2*time.Hour))
		if !s.Pulls[0].IsReady(now.Add(2 * time.Hour)) {
			t.Error("a commit seen before starts anew")
		}
	})
}

func TestNewPull_openPosts(t *testing.T) {
	t.Parallel()
	early, late := now.Add(-2*time.Hour), now.Add(-time.Hour)
	inline := post("summary", "bob", "see below", late)
	inline.HasInline = true
	for _, tc := range []struct {
		name  string
		facts func(*domain.PullFacts)
		want  []string
	}{
		{"what someone asked is open", commented(post("c", "bob", "why?", late)), []string{"c"}},
		{"what came before my last comment is answered",
			commented(post("c", "bob", "why?", early), post("mine", "me", "because", late)), nil},
		{"a command of mine is no answer",
			commented(post("c", "bob", "why?", early), post("mine", "me", ".deploy", late)), []string{"c"}},
		{"a review body is a comment too", reviewed(post("r", "bob", "please split", late)), []string{"r"}},
		{"the summary of inline comments is no comment of its own", reviewed(inline), nil},
		{"thanks and approvals ask nothing", commented(post("a", "bob", "LGTM! :rocket:", late),
			post("b", "bob", "Thank you.", late), post("c", "bob", "👍", late), post("d", "bob", "", late)), nil},
		{"korean words ask", commented(post("c", "bob", "왜요?", late)), []string{"c"}},
		{"a bot asks nothing outside the code",
			commented(&domain.Post{ID: "c", Author: "bot", Body: "coverage 80%", At: late}), nil},
		{"the last post of an unresolved thread is open unless it is mine", func(f *domain.PullFacts) {
			f.Threads = domain.Posts{post("t1", "bob", "ok", early), post("t2", "me", "done", late),
				{ID: "t3", Author: "bot", At: early}}
		}, []string{"t1", "t3"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := pull(tc.facts).OpenPosts; !slices.Equal(got, tc.want) {
				t.Errorf("open posts %v; want %v", got, tc.want)
			}
		})
	}
	t.Run("comments are counted by who wrote them", func(t *testing.T) {
		last := post("b", "bob", "and this?", late)
		p := pull(commented(post("a", "bob", "why?", early), last, post("c", "eve", "no", early)))
		if p.Comments["bob"] != 2 || p.Comments["eve"] != 1 || !p.AskedAt.Equal(late) {
			t.Errorf("comments %v, asked at %v", p.Comments, p.AskedAt)
		}
	})
}
