//go:build integration

package integration_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const userPane = "w1:p20"

// withUserPane shows a Claude that the user opened without cos, beside the main session.
func withUserPane(t *testing.T) *home {
	t.Helper()
	h, api := withRepo(t)
	agent := func(session, title string) map[string]any {
		return map[string]any{
			"agent": "claude", "agent_status": "working", "agent_session": map[string]string{"value": session},
			"terminal_title_stripped": title, "cwd": "/", "foreground_cwd": api,
		}
	}
	h.setHerdr(func(s *herdrState) {
		s.Tabs[0].Panes[0].Agent = agent("main", "main")
		s.Tabs = append(s.Tabs, &herdrTab{ID: "w1:t2", Label: "mine", Panes: []*herdrPane{
			{ID: userPane, Width: 200, Height: 60, Agent: agent("abc", "탭 닫기")},
		}})
	})
	h.typed("main")
	return h
}

func TestAdd(t *testing.T) {
	t.Parallel()
	t.Run("a session that is open already is found and followed", func(t *testing.T) {
		h := withUserPane(t)
		equal(t, h.ok("list", "--others"), strings.Join([]string{userPane, "working", h.repos + "/api", "탭 닫기", "abc"}, "\t"))
		equal(t, h.ok("add", userPane), userPane)
		equal(t, h.ok("list", "--others"), "")
		row := []string{"1", userPane, "working", "added", "api", "탭 닫기", "abc", "", ""}
		equal(t, h.ok("list"), strings.Join(row, "\t"))
	})
	t.Run("the user names the session and it reports from its pane", func(t *testing.T) {
		h := withUserPane(t)
		h.ok("add", userPane, "왼쪽 탭")
		equal(t, h.okFrom(userPane, "status", "waiting", "A or B?"), "")
		contains(t, h.ok("list"), "\tadded\tapi\t왼쪽 탭 · A or B?\t")
	})
	t.Run("an added session is taken off the board and never closed", func(t *testing.T) {
		h := withUserPane(t)
		h.ok("add", userPane)
		equal(t, h.fails(1, "close", userPane), "cos: cos did not open w1:p20, it only follows it\n")
		equal(t, h.ok("remove", "1"), "")
		equal(t, h.ok("list"), "")
		equal(t, len(h.calls("pane", "close")), 0)
	})
	t.Run("a pane that becomes the main session goes off its board", func(t *testing.T) {
		h := withUserPane(t)
		h.ok("add", userPane)
		h.env["HERDR_PANE_ID"] = userPane
		h.typed("main")
		equal(t, h.ok("list"), "")
		contains(t, h.ok("list", "--others"), mainPane)
	})
	t.Run("a worktree that the user is in stays, by whatever path the repository is known", func(t *testing.T) {
		for _, link := range [][2]string{{"", "/link"}, {"/api", "/link/api"}} {
			h := withUserPane(t)
			check(t, os.MkdirAll(filepath.Dir(h.root+link[1]), 0o700))
			check(t, os.Symlink(h.repos+link[0], h.root+link[1]))
			h.env["COS_REPOS_ROOT"] = h.root + "/link"
			h.ok("close", h.ok("work", "api", "fix/login", h.request("fix it"), "login"))
			h.age(4 * 24 * time.Hour)
			h.ok("add", userPane)
			worktree := h.repos + "/api/.worktrees/fix-login"
			h.setHerdr(func(s *herdrState) { s.Tabs[1].Panes[0].Agent["foreground_cwd"] = worktree + "/docs" })
			h.ok("clean")
			if _, err := os.Stat(worktree); err != nil {
				t.Errorf("behind %s the worktree is gone: %v", link[1], err)
			}
			h.setHerdr(func(s *herdrState) { s.Tabs[1].Panes[0].Agent["foreground_cwd"] = h.repos })
			h.ok("clean")
			if _, err := os.Stat(worktree); err == nil {
				t.Errorf("behind %s the worktree stays when nobody is in it", link[1])
			}
		}
	})
	t.Run("every pane goes by the numbers of the board", func(t *testing.T) {
		h := withUserPane(t)
		h.setHerdr(func(s *herdrState) {
			beside := *s.Tabs[1].Panes[0]
			s.Tabs[1].Label, s.Tabs[1].Panes[0].Agent = "cos 2", nil
			beside.ID = "w1:p21"
			s.Tabs[0].Panes = append(s.Tabs[0].Panes, &beside)
			s.Tabs[0], s.Tabs[1] = s.Tabs[1], s.Tabs[0]
		})
		opened := h.ok("ask", "api", h.request("why?"), "why")
		h.ok("add", "w1:p21")
		contains(t, h.ok("list"), "1\tw1:p21\t")
		equal(t, h.okFrom(opened, "list"), h.ok("list"))
	})
	t.Run("an added session is told how to report also while github cannot be asked", func(t *testing.T) {
		h := withUserPane(t)
		h.okFrom(h.ok("ask", "api", h.request("why?"), "why"), "pr", pullOne)
		h.ok("add", userPane)
		check(t, os.Remove(h.root+"/bin/gh"))
		answer := h.check()
		contains(t, answer.Failure, "gh is not installed")
		if len(answer.News) != 1 || answer.News[0].Pane != userPane {
			t.Fatalf("news %+v", answer.News)
		}
		contains(t, answer.News[0].Text, "cos status done")
	})
	t.Run("add takes no pane without a session of the user", func(t *testing.T) {
		h := withUserPane(t)
		equal(t, h.fails(1, "add", mainPane), "cos: w1:p1 is the main session\n")
		equal(t, h.fails(1, "add", "w1:p99"), "cos: no Claude runs in w1:p99\n")
		for _, args := range [][]string{{"add"}, {"add", userPane, "a", "b"}, {"remove"}, {"list", "--others", "--json"}} {
			contains(t, h.fails(2, args...), "usage: cos ")
		}
	})
}
