//go:build integration

package integration_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"
)

func git(t *testing.T, folder string, args ...string) string {
	t.Helper()
	identity := []string{"-C", folder, "-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"}
	output, err := exec.Command("git", append(identity, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %s", args, output)
	}
	return strings.TrimSpace(string(output))
}

// withRepo makes api a real repository with an origin.
func withRepo(t *testing.T) (*home, string) {
	t.Helper()
	h := newHome(t)
	api, origin := h.repos+"/api", h.root+"/origin"
	check(t, os.RemoveAll(api))
	git(t, h.root, "init", "-q", "-b", "main", origin)
	git(t, origin, "commit", "-q", "--allow-empty", "-m", "first")
	git(t, h.root, "clone", "-q", origin, api)
	return h, api
}

// age makes every session that cos remembers look closed for so long.
func (h *home) age(by time.Duration) {
	h.t.Helper()
	path := h.root + "/.local/state/cos/ledger.json"
	text, err := os.ReadFile(path)
	check(h.t, err)
	var ledger struct {
		Sessions []map[string]any `json:"sessions"`
	}
	check(h.t, json.Unmarshal(text, &ledger))
	for _, session := range ledger.Sessions {
		session["active"] = time.Now().Add(-by).Unix()
	}
	text, err = json.Marshal(ledger)
	check(h.t, err)
	check(h.t, os.WriteFile(path, text, 0o600))
}

func TestWork(t *testing.T) {
	t.Parallel()
	t.Run("ticket opens in a tab of its own and starts its skill", func(t *testing.T) {
		h, api := withRepo(t)
		pane := h.ok("work", "api", "fix/login", h.request("fix it"), "login")
		tree := api + "/.worktrees/fix-login"
		equal(t, h.calls("pane", "run"), [][]string{{"pane", "run", pane, "cd '" + tree + "'"}})
		equal(t, h.herdr().Tabs[1].Label, "cos 2")
		equal(t, git(t, tree, "branch", "--show-current"), "fix/login")
		start := h.calls("agent", "start")[0]
		text, err := os.ReadFile(start[slices.Index(start, "--append-system-prompt-file")+1])
		check(t, err)
		contains(t, string(text), "harness-flow:implement")
	})
	t.Run("ticket passes on what the user said with it", func(t *testing.T) {
		h, _ := withRepo(t)
		pane := h.ok("work", "api", "fix", h.request("fix it\nfast"), "login")
		equal(t, h.calls("agent", "prompt"), [][]string{{"agent", "prompt", pane, "fix it\nfast"}})
	})
	t.Run("ticket refuses a ticket that is open in that repo", func(t *testing.T) {
		h, _ := withRepo(t)
		pane := h.ok("work", "api", "fix", h.request("fix it"), "login")
		equal(t, h.fails(1, "work", "api", "fix", h.request("again"), "x"), "cos: "+pane+" already works on fix in api\n")
	})
	t.Run("a closed ticket goes on with its conversation", func(t *testing.T) {
		h, _ := withRepo(t)
		old := h.ok("work", "api", "fix", h.request("fix it"), "login")
		h.ok("close", old)
		got := h.ok("work", "api", "fix", h.request("more"), "login")
		contains(t, got, " (resumed "+old+")")
		start := h.calls("agent", "start")[1]
		equal(t, start[slices.Index(start, "--resume")+1], "id-"+old)
		equal(t, h.calls("agent", "prompt")[1][3], "more")
	})
	t.Run("a removed worktree comes back on the branch it was on", func(t *testing.T) {
		h, api := withRepo(t)
		tree := api + "/.worktrees/fix"
		old := h.ok("work", "api", "fix", h.request("fix it"), "login")
		git(t, tree, "switch", "-q", "-c", "renamed")
		h.ok("close", old)
		h.ok("check")
		if _, err := os.Stat(tree); err != nil {
			t.Fatal("the worktree went at once")
		}
		h.age(73 * time.Hour)
		h.ok("check")
		if _, err := os.Stat(tree); err == nil {
			t.Fatal("the worktree stayed")
		}
		h.ok("reopen", old)
		equal(t, git(t, tree, "branch", "--show-current"), "renamed")
	})
	t.Run("check keeps a worktree that would lose work", func(t *testing.T) {
		h, api := withRepo(t)
		old := h.ok("work", "api", "fix", h.request("fix it"), "login")
		file := api + "/.worktrees/fix/new.txt"
		check(t, os.WriteFile(file, nil, 0o600))
		h.ok("close", old)
		h.age(73 * time.Hour)
		h.ok("check")
		if _, err := os.Stat(file); err != nil {
			t.Error("the file is gone")
		}
	})
}
