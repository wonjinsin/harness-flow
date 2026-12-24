//go:build integration

package integration_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestAsk(t *testing.T) {
	t.Parallel()
	t.Run("ask opens a session and sends it the request as written", func(t *testing.T) {
		h := newHome(t)
		pane := h.ok("ask", "api", h.request("왜 \"$HOME\"?\n\n둘째 줄"), "why")
		equal(t, h.calls("agent", "prompt"), [][]string{{"agent", "prompt", pane, "왜 \"$HOME\"?\n\n둘째 줄"}})
		equal(t, h.calls("pane", "run"), [][]string{{"pane", "run", pane, "cd '" + h.repos + "/api'"}})
		equal(t, h.ok("list"), strings.Join([]string{"1", pane, "idle", "ask", "api", "why", "id-" + pane, ""}, "\t"))
	})
	t.Run("ask rules run cos status before the last message", func(t *testing.T) {
		h := newHome(t)
		h.ok("ask", "api", h.request("why?"), "why")
		start := h.calls("agent", "start")[0]
		text, err := os.ReadFile(start[slices.Index(start, "--append-system-prompt-file")+1])
		check(t, err)
		before, _, _ := strings.Cut(string(text), "Then write your last message")
		contains(t, before, "cos status waiting")
	})
	t.Run("a session opens with the model and effort asked for", func(t *testing.T) {
		h := newHome(t)
		h.ok("ask", "api", h.request("why?"), "why", "--model", "sonnet", "--effort", "high")
		start := h.calls("agent", "start")[0]
		equal(t, start[len(start)-4:], []string{"--model", "sonnet", "--effort", "high"})
	})
	t.Run("a new pane is waited for until its shell is ready", func(t *testing.T) {
		h := newHome(t)
		h.setHerdr(func(s *herdrState) { s.Busy = 2 })
		h.ok("ask", "api", h.request("why?"), "why")
		equal(t, len(h.calls("agent", "start")), 3)
	})
	t.Run("a title that looks like an option is still a title", func(t *testing.T) {
		h := newHome(t)
		h.ok("ask", "api", h.request("why?"), "--model")
		contains(t, h.ok("list"), "\tapi\t--model\t")
	})
	t.Run("ask opens nothing when what it is given is wrong", func(t *testing.T) {
		h := newHome(t)
		file := h.request("why?")
		for _, tc := range []struct {
			why  string
			args []string
		}{
			{"no such file", []string{"api", h.pad + "/none.md", "why"}},
			{"web is not a repository in " + h.repos, []string{"web", file, "why"}},
			{"is not a repository", []string{"../repos/api", file, "why"}},
			{"--model takes one of", []string{"api", file, "why", "--model", "gpt"}},
		} {
			contains(t, h.fails(1, append([]string{"ask"}, tc.args...)...), tc.why)
		}
		equal(t, len(h.herdr().Tabs), 1)
	})
	t.Run("ask reports a request that could not be sent", func(t *testing.T) {
		h := newHome(t)
		h.setHerdr(func(s *herdrState) { s.Refuses = map[string]string{"agent prompt": "agent_blocked"} })
		got := h.from(mainPane, "ask", "api", h.request("why?"), "why")
		equal(t, got.stdout, "w1:p2\n")
		equal(t, got.stderr, "cos: w1:p2 is open, but the request was not sent: herdr: agent blocked\n")
	})
	t.Run("the repositories are found from a worktree of this tool", func(t *testing.T) {
		h := newHome(t)
		delete(h.env, "COS_REPOS_ROOT")
		output, err := exec.Command("git", "worktree", "list", "--porcelain").Output()
		check(t, err)
		first, _, _ := strings.Cut(string(output), "\n")
		repos := filepath.Dir(strings.TrimPrefix(first, "worktree "))
		why := h.fails(1, "ask", "no-such-repo", h.request("why?"), "why")
		equal(t, why, "cos: no-such-repo is not a repository in "+repos+"\n")
	})
}

func TestStatus(t *testing.T) {
	t.Parallel()
	t.Run("a session reports from its own pane", func(t *testing.T) {
		h := newHome(t)
		pane := h.ok("ask", "api", h.request("why?"), "why")
		equal(t, h.okFrom(pane, "status", "waiting", "A or B?"), "")
		contains(t, h.ok("list"), "\twaiting\task\tapi\twhy · A or B?\t")
		contains(t, h.okFrom(pane, "status", "done", "answered"), "recommends closing")
		var rows []map[string]any
		check(t, json.Unmarshal([]byte(h.ok("list", "--json")), &rows))
		equal(t, []any{rows[0]["state"], rows[0]["note"], rows[0]["emoji"]}, []any{"done", "answered", "🚀"})
	})
	t.Run("a pane cos did not open is no failure", func(t *testing.T) {
		equal(t, newHome(t).ok("status", "done", "x"), "cos did not open this pane, nothing recorded")
	})
}

func TestUsage(t *testing.T) {
	t.Parallel()
	t.Run("a command typed wrong tells how to type it", func(t *testing.T) {
		h := newHome(t)
		for _, args := range [][]string{{}, {"dance"}, {"ask", "api"}, {"status", "happy", "x"}, {"list", "--all"}} {
			contains(t, h.fails(2, args...), "usage: cos ")
		}
	})
}
