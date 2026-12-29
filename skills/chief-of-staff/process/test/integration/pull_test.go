//go:build integration

package integration_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
)

const (
	pullOne = "https://github.com/me/api/pull/1"
	pullTwo = "https://github.com/me/web/pull/2"
)

type found struct {
	News []struct {
		Pane    string
		Session string
		URL     string
		Text    string
		Needs   []struct{ ID, Kind string }
	}
	Late    []struct{ Pane, URL string }
	Failure string
}

func (h *home) check() found {
	h.t.Helper()
	var answer found
	check(h.t, json.Unmarshal([]byte(h.ok("check")), &answer))
	return answer
}

func (h *home) rows() []map[string]any {
	h.t.Helper()
	var rows []map[string]any
	check(h.t, json.Unmarshal([]byte(h.ok("list", "--json")), &rows))
	return rows
}

func TestPull(t *testing.T) {
	t.Parallel()
	t.Run("pr records the pr of the session that runs it", func(t *testing.T) {
		h := newHome(t)
		pane := h.ok("ask", "api", h.request("why?"), "why")
		equal(t, h.okFrom(pane, "pr", pullOne, pullTwo), "")
		contains(t, h.ok("list"), "\tid-"+pane+"\t"+pullOne+" "+pullTwo)
		equal(t, h.ok("pr", pullOne), "cos did not open this pane, nothing recorded")
	})
	t.Run("pr refuses what is not a pr", func(t *testing.T) {
		h := newHome(t)
		issue := "https://github.com/me/api/issues/1"
		for _, link := range []string{"see " + pullOne, pullOne + "/files", issue, "1", pullOne + "\n"} {
			equal(t, h.fails(1, "pr", pullTwo, link), "cos: "+strings.TrimSpace(link)+" is not a link to a pull request\n")
		}
		contains(t, h.fails(2, "pr"), "usage: cos pr")
	})
	t.Run("check asks for every open pr in one request", func(t *testing.T) {
		h := newHome(t)
		first := h.ok("ask", "api", h.request("why?"), "why")
		second := h.ok("ask", "api", h.request("how?"), "how")
		h.okFrom(first, "pr", pullOne)
		h.okFrom(second, "pr", pullTwo)
		h.setPull(pullOne, readyPull(nil))
		h.check()
		equal(t, h.askedPulls(), [][]string{{pullOne, pullTwo}})
	})
	t.Run("news of a ticket goes on until it was told", func(t *testing.T) {
		h, _ := withRepo(t)
		pane := h.ok("work", "api", "fix", h.request("fix it"), "login")
		h.okFrom(pane, "pr", pullOne)
		h.setPull(pullOne, readyPull(map[string]any{"mergeable": "CONFLICTING", "comments": nodes(comment("c1", time.Hour))}))
		for range 2 {
			news := h.check().News
			equal(t, []any{news[0].Pane, news[0].Session, news[0].URL}, []any{pane, "id-" + pane, pullOne})
			equal(t, news[0].Needs, []struct{ ID, Kind string }{{"c1", "comments"}, {"conflict " + pullOne, "conflict"}})
		}
		equal(t, h.ok("told", pane, "c1", "conflict "+pullOne), "")
		equal(t, len(h.check().News), 0)
	})
	t.Run("a late comment names the closed ticket until it is open again", func(t *testing.T) {
		h, _ := withRepo(t)
		old := h.ok("work", "api", "fix", h.request("fix it"), "login")
		h.okFrom(old, "pr", pullOne)
		h.ok("close", old)
		h.setPull(pullOne, readyPull(map[string]any{"comments": nodes(comment("c1", time.Hour))}))
		late := h.check().Late
		equal(t, []any{late[0].Pane, late[0].URL}, []any{old, pullOne})
		pane := h.ok("reopen", old)
		got := h.check()
		equal(t, len(got.Late), 0)
		equal(t, got.News[0].Pane, pane)
	})
	t.Run("list shows the pr a session handles", func(t *testing.T) {
		h, _ := withRepo(t)
		pane := h.ok("work", "api", "fix", h.request("fix it"), "login")
		h.okFrom(pane, "pr", pullOne)
		h.setPull(pullOne, readyPull(nil))
		h.check()
		h.ok("told", pane, "ready abc")
		h.age(time.Hour)
		row := h.rows()[0]
		equal(t, []any{row["state"], row["why"], row["step"]}, []any{"working", "", 4.0})
		equal(t, row["prs"], []any{map[string]any{
			"url": pullOne, "state": "OPEN", "ready": true, "draft": false, "ci": "ok", "conflict": false,
			"approved": []any{}, "enough": true, "needsApproval": false, "comments": map[string]any{},
		}})
	})
	t.Run("telling a session that is gone fails", func(t *testing.T) {
		equal(t, newHome(t).fails(1, "told", "w1:p9", "c1"), "cos: cos did not open w1:p9\n")
	})
	t.Run("a request to github that fails says so", func(t *testing.T) {
		h := newHome(t)
		pane := h.ok("ask", "api", h.request("why?"), "why")
		h.okFrom(pane, "pr", pullOne)
		check(t, os.Remove(h.root+"/bin/gh"))
		contains(t, h.check().Failure, "gh is not installed")
	})
}
