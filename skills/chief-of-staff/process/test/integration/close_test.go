//go:build integration

package integration_test

import (
	"slices"
	"strings"
	"testing"
)

func TestClose(t *testing.T) {
	t.Parallel()
	t.Run("close closes the pane and keeps its session id", func(t *testing.T) {
		h := newHome(t)
		pane := h.ok("ask", "api", h.request("why?"), "why")
		equal(t, h.ok("close", "1"), pane)
		equal(t, len(h.calls("pane", "close", pane)), 1)
		equal(t, h.ok("list"), strings.Join([]string{"-", pane, "closed", "ask", "api", "why", "id-" + pane, ""}, "\t"))
	})
	t.Run("close refuses a pane cos did not open", func(t *testing.T) {
		h := newHome(t)
		equal(t, h.fails(1, "close", mainPane), "cos: cos did not open w1:p1\n")
	})
	t.Run("list shows a session whose pane is gone as closed", func(t *testing.T) {
		h := newHome(t)
		pane := h.ok("ask", "api", h.request("why?"), "why")
		h.ok("list")
		h.setHerdr(func(s *herdrState) { s.Tabs = s.Tabs[:1] })
		contains(t, h.ok("list"), "-\t"+pane+"\tclosed\t")
	})
}

func TestReopen(t *testing.T) {
	t.Parallel()
	t.Run("reopen resumes the session in a new pane", func(t *testing.T) {
		h := newHome(t)
		old := h.ok("ask", "api", h.request("why?"), "why")
		h.ok("close", old)
		pane := h.ok("reopen", old)
		start := h.calls("agent", "start")[1]
		equal(t, start[slices.Index(start, "--resume")+1], "id-"+old)
		equal(t, h.ok("list"), strings.Join([]string{"1", pane, "idle", "ask", "api", "why", "id-" + old, ""}, "\t"))
	})
	t.Run("reopen waits until the shell of the new pane is ready", func(t *testing.T) {
		h := newHome(t)
		old := h.ok("ask", "api", h.request("why?"), "why")
		h.ok("close", old)
		h.setHerdr(func(s *herdrState) { s.Busy = 2 })
		h.ok("reopen", old)
	})
	t.Run("reopen says where to look when claude asks how to resume", func(t *testing.T) {
		h := newHome(t)
		old := h.ok("ask", "api", h.request("why?"), "why")
		h.ok("close", old)
		h.setHerdr(func(s *herdrState) { s.Refuses = map[string]string{"agent start": "agent_start_timeout"} })
		got := h.from(mainPane, "reopen", old)
		equal(t, got.code, 1)
		equal(t, got.stderr, "cos: herdr: agent start timeout; Claude may be asking how to resume: answer it in "+
			strings.TrimSpace(got.stdout)+"\n")
	})
}

func TestFocus(t *testing.T) {
	t.Parallel()
	t.Run("the escape key is sent to the pane by its canonical name", func(t *testing.T) {
		h := newHome(t)
		pane := h.ok("ask", "api", h.request("why?"), "why")
		h.ok("focus", pane, "--release")
		equal(t, h.calls("pane", "send-keys"), [][]string{{"pane", "send-keys", mainPane, "esc"}})
		equal(t, h.calls("agent", "focus"), [][]string{{"agent", "focus", pane}})
	})
}
