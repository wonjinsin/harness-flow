//go:build integration

package integration_test

import (
	"os"
	"slices"
	"testing"
)

func TestReview(t *testing.T) {
	t.Parallel()
	t.Run("review opens a fresh session with the rules of a review", func(t *testing.T) {
		h := newHome(t)
		pane := h.ok("review", "api", pullOne)
		equal(t, h.calls("agent", "prompt"), [][]string{{"agent", "prompt", pane, "Review this pull request: " + pullOne}})
		start := h.calls("agent", "start")[0]
		text, err := os.ReadFile(start[slices.Index(start, "--append-system-prompt-file")+1])
		check(t, err)
		contains(t, string(text), "harness-flow:review-pr")
		contains(t, h.ok("list"), "\treview\tapi\tapi #1\tid-"+pane+"\t"+pullOne)
	})
	t.Run("a review opens on opus at xhigh when none is named", func(t *testing.T) {
		h := newHome(t)
		h.ok("review", "api", pullOne, "login")
		h.ok("review", "api", pullTwo, "--model", "sonnet")
		starts := h.calls("agent", "start")
		equal(t, starts[0][len(starts[0])-4:], []string{"--model", "opus", "--effort", "xhigh"})
		equal(t, starts[1][len(starts[1])-4:], []string{"--model", "sonnet", "--effort", "xhigh"})
	})
	t.Run("review resumes the closed session of the same pr", func(t *testing.T) {
		h := newHome(t)
		old := h.ok("review", "api", pullOne)
		equal(t, h.fails(1, "review", "api", pullOne), "cos: "+old+" already reviews "+pullOne+"\n")
		h.ok("close", old)
		contains(t, h.ok("review", "api", pullOne), " (resumed "+old+")")
	})
	t.Run("review refuses what is not a pr", func(t *testing.T) {
		h := newHome(t)
		equal(t, h.fails(1, "review", "api", "see "+pullOne), "cos: see "+pullOne+" is not a link to a pull request\n")
		contains(t, h.fails(2, "review", "api"), "usage: cos review")
		equal(t, len(h.herdr().Tabs), 1)
	})
	t.Run("a review is over with its pr and hears no news", func(t *testing.T) {
		h := newHome(t)
		pane := h.ok("review", "api", pullOne)
		h.okFrom(pane, "status", "author", "2 comments")
		h.setPull(pullOne, readyPull(map[string]any{"state": "MERGED"}))
		equal(t, len(h.check().News), 0)
		row := h.rows()[0]
		equal(t, []any{row["state"], row["why"]}, []any{"done", "merged"})
	})
}
