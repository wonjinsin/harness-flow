package github_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"cos/internal/adapter/out/pulls/github"
	"cos/internal/core/domain"
	"cos/internal/pkg/apperror"
)

const (
	one = "https://github.com/me/api/pull/1"
	two = "https://github.com/me/api/pull/2"
)

// fakeGH answers with the text and keeps how it was called, one argument a line.
func fakeGH(t *testing.T, answer string, exitCode string) (calls func() string) {
	t.Helper()
	folder := t.TempDir()
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" >> " + folder + "/calls\ncat " + folder + "/answer\n" +
		"echo 'gh: Could not resolve to a URL' >&2\nexit " + exitCode + "\n"
	for name, text := range map[string]string{"gh": script, "answer": answer} {
		if err := os.WriteFile(filepath.Join(folder, name), []byte(text), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", folder+":/usr/bin:/bin")
	return func() string {
		text, _ := os.ReadFile(folder + "/calls")
		return string(text)
	}
}

const full = `{"data": {"viewer": {"login": "me"}, "p0": {
	"state": "OPEN", "isDraft": true, "mergeable": "CONFLICTING", "headRefOid": "abc", "reviewDecision": "REVIEW_REQUIRED",
	"mergedAt": null, "reviewRequests": {"totalCount": 0},
	"latestOpinionatedReviews": {"nodes": [
		{"author": {"login": "alice"}, "state": "APPROVED", "commit": {"oid": "abc"}},
		{"author": {"login": "bob"}, "state": "DISMISSED", "commit": {"oid": "abc"}}]},
	"reviews": {"nodes": [
		{"id": "r1", "author": {"login": "alice", "__typename": "User"}, "body": "Why?",
		 "submittedAt": "2026-12-25T10:00:00Z",
		 "comments": {"totalCount": 0}},
		{"id": "r2", "author": {"login": "alice", "__typename": "User"}, "body": "See below",
		 "submittedAt": "2026-12-25T10:00:00Z",
		 "comments": {"totalCount": 2}}]},
	"comments": {"nodes": [
		{"id": "c1", "author": null, "body": "And this?", "createdAt": "2026-12-25T09:00:00Z"}]},
	"reviewThreads": {"nodes": [
		{"isResolved": true, "comments": {"nodes": [
			{"id": "t0", "author": {"login": "alice"}, "createdAt": "2026-12-25T10:00:00Z"}]}},
		{"isResolved": false, "comments": {"nodes": [
			{"id": "t1", "author": {"login": "bot"},
			 "createdAt": "2026-12-25T08:00:00Z", "publishedAt": "2026-12-25T11:00:00Z"}]}}]},
	"commits": {"nodes": [{"commit": {"statusCheckRollup": {"state": "FAILURE"}}}]}}}}`

func TestLook(t *testing.T) {
	t.Run("every pr is asked for in one request by variable", func(t *testing.T) {
		calls := fakeGH(t, `{"data": {"viewer": {"login": "me"}}}`, "0")
		if _, err := github.NewPullProvider().Look(t.Context(), []string{one, two}); err != nil {
			t.Fatal(err)
		}
		said := calls()
		query, urls, _ := strings.Cut(said, "}\n-f\nu0=")
		if strings.Count(said, "graphql") != 1 || urls != one+"\n-f\nu1="+two+"\n" || strings.Contains(query, "github.com") {
			t.Errorf("gh was called with:\n%s", said)
		}
	})
	t.Run("what github says is read into a pull request", func(t *testing.T) {
		fakeGH(t, full, "0")
		pulls, err := github.NewPullProvider().Look(t.Context(), []string{one})
		if err != nil {
			t.Fatal(err)
		}
		p := pulls.Find(one)
		if p.State != domain.Open || !p.IsDraft || p.Conflict != domain.Yes || p.Checks != domain.ChecksFailed ||
			p.Head != "abc" || !p.NeedsApproval || p.HasEnoughApprovals {
			t.Errorf("pull = %+v", p)
		}
		if strings.Join(p.Approved, " ") != "alice" || strings.Join(p.OpenPosts, " ") != "t1 r1" {
			t.Errorf("approved by %v, open posts %v", p.Approved, p.OpenPosts)
		}
	})
	t.Run("a comment counts from when its review was submitted", func(t *testing.T) {
		fakeGH(t, full, "0")
		pulls, err := github.NewPullProvider().Look(t.Context(), []string{one})
		if err != nil {
			t.Fatal(err)
		}
		if want := time.Date(2026, 12, 25, 11, 0, 0, 0, time.UTC); !pulls[0].AskedAt.Equal(want) {
			t.Errorf("asked at %v; want %v", pulls[0].AskedAt, want)
		}
	})
	t.Run("one that cannot be read does not hide the others", func(t *testing.T) {
		fakeGH(t, `{"data": {"viewer": {"login": "me"}, "p0": null, "p1": {"state": "MERGED"}}}`, "1")
		pulls, err := github.NewPullProvider().Look(t.Context(), []string{one, two})
		if err != nil || len(pulls) != 1 || pulls[0].URL != two {
			t.Errorf("pulls = %v, error = %v", pulls, err)
		}
	})
	t.Run("checks that github refuses to tell are not known", func(t *testing.T) {
		fakeGH(t, `{"data": {"viewer": {"login": "me"}, "p0": {"state": "OPEN",
				"commits": {"nodes": [{"commit": {"statusCheckRollup": null}}]}}, "p1": {"state": "OPEN"}},
			"errors": [{"path": ["p0", "commits", "nodes", 0, "commit", "statusCheckRollup"], "message": "no"}]}`, "1")
		pulls, err := github.NewPullProvider().Look(t.Context(), []string{one, two})
		if err != nil || len(pulls) != 2 || pulls[0].Checks != domain.ChecksUnknown || pulls[1].Checks != domain.ChecksNone {
			t.Errorf("pulls = %+v, error = %v", pulls, err)
		}
	})
	t.Run("a pull request that github tells only a part of is not read", func(t *testing.T) {
		fakeGH(t, `{"data": {"viewer": {"login": "me"},
				"p0": {"state": "OPEN", "reviewThreads": null}, "p1": {"state": "OPEN"}},
			"errors": [{"path": ["p0", "reviewThreads"], "message": "Something went wrong"}]}`, "1")
		pulls, err := github.NewPullProvider().Look(t.Context(), []string{one, two})
		if err != nil || len(pulls) != 1 || pulls[0].URL != two {
			t.Errorf("pulls = %+v, error = %v", pulls, err)
		}
	})
	t.Run("a link to something else is no pull request", func(t *testing.T) {
		fakeGH(t, `{"data": {"viewer": {"login": "me"}, "p0": {}}}`, "0")
		if pulls, err := github.NewPullProvider().Look(t.Context(), []string{one}); err != nil || len(pulls) != 0 {
			t.Errorf("pulls = %v, error = %v", pulls, err)
		}
	})
	t.Run("an answer without data is a failure", func(t *testing.T) {
		for exitCode, code := range map[string]string{"0": "github_silent", "1": "program_failed"} {
			fakeGH(t, `{"data": null}`, exitCode)
			if _, err := github.NewPullProvider().Look(t.Context(), []string{one}); !apperror.Has(err, code) {
				t.Errorf("exit %s: error = %v; want %s", exitCode, err, code)
			}
		}
	})
	t.Run("a check in a state never seen is a failed one", func(t *testing.T) {
		for state, want := range map[string]domain.Checks{
			`{"state": "SUCCESS"}`: domain.ChecksOK, `{"state": "PENDING"}`: domain.ChecksRunning,
			`{"state": "EXPECTED"}`: domain.ChecksRunning, `{"state": "NEW"}`: domain.ChecksFailed, "null": domain.ChecksNone,
		} {
			fakeGH(t, `{"data": {"viewer": {"login": "me"}, "p0": {"state": "OPEN",
				"commits": {"nodes": [{"commit": {"statusCheckRollup": `+state+`}}]}}}}`, "0")
			pulls, err := github.NewPullProvider().Look(t.Context(), []string{one})
			if err != nil || pulls[0].Checks != want {
				t.Errorf("%s: checks = %v, error = %v; want %s", state, pulls, err, want)
			}
		}
	})
}
