//go:build integration

package integration_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"time"
)

// githubState is a GitHub in a JSON file: what it answers for each link, and the calls of gh.
type githubState struct {
	Pulls map[string]map[string]any `json:"pulls"`
	Calls [][]string                `json:"calls"`
}

func readGithub(path string) *githubState {
	state := &githubState{Pulls: map[string]map[string]any{}}
	if text, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(text, state); err != nil {
			panic(err)
		}
	}
	return state
}

func (s *githubState) write(path string) {
	text, err := json.Marshal(s)
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile(path, text, 0o600); err != nil {
		panic(err)
	}
}

// runFakeGH is what the test binary does when it is called as gh. Like gh, it fails when a link leads nowhere.
func runFakeGH(path string, args []string) int {
	state := readGithub(path)
	state.Calls = append(state.Calls, args)
	state.write(path)
	data := map[string]any{"viewer": map[string]string{"login": "me"}}
	exitCode := 0
	for _, arg := range args {
		name, url, _ := strings.Cut(arg, "=")
		if number, isURL := strings.CutPrefix(name, "u"); isURL && url != "" {
			if pull := state.Pulls[url]; pull != nil {
				data["p"+number] = pull
			} else {
				data["p"+number], exitCode = nil, 1
			}
		}
	}
	answer, _ := json.Marshal(map[string]any{"data": data})
	fmt.Println(string(answer))
	return exitCode
}

func nodes(values ...any) map[string]any { return map[string]any{"nodes": append([]any{}, values...)} }

// readyPull is a pull request of the user that can be merged, with changes on top.
func readyPull(changes map[string]any) map[string]any {
	checks := map[string]any{"commit": map[string]any{"statusCheckRollup": map[string]string{"state": "SUCCESS"}}}
	pull := map[string]any{
		"state": "OPEN", "mergeable": "MERGEABLE", "headRefOid": "abc", "reviewDecision": nil, "mergedAt": nil,
		"reviewRequests": map[string]int{"totalCount": 0}, "latestOpinionatedReviews": nodes(), "reviews": nodes(),
		"comments": nodes(), "reviewThreads": nodes(), "commits": nodes(checks),
	}
	maps.Copy(pull, changes)
	return pull
}

func comment(id string, age time.Duration) map[string]any {
	return map[string]any{
		"id": id, "body": "Why?", "author": map[string]string{"login": "alice", "__typename": "User"},
		"createdAt": time.Now().Add(-age).UTC().Format(time.RFC3339),
	}
}

func (h *home) setPull(url string, pull map[string]any) {
	state := readGithub(h.env["FAKE_GH"])
	state.Pulls[url] = pull
	state.write(h.env["FAKE_GH"])
}

// askedPulls returns the links of every request to GitHub.
func (h *home) askedPulls() [][]string {
	var asked [][]string
	for _, call := range readGithub(h.env["FAKE_GH"]).Calls {
		var urls []string
		for _, arg := range call {
			if _, url, isURL := strings.Cut(arg, "=https://"); isURL {
				urls = append(urls, "https://"+url)
			}
		}
		slices.Sort(urls)
		asked = append(asked, urls)
	}
	return asked
}
