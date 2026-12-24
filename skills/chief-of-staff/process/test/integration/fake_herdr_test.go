//go:build integration

package integration_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
)

// herdrState is a herdr that keeps its panes in a JSON file, for tests that run the built cos.
type herdrState struct {
	Tabs     []*herdrTab       `json:"tabs"`
	LastPane int               `json:"lastPane"`
	Calls    [][]string        `json:"calls"`
	Busy     int               `json:"busy"`
	Refuses  map[string]string `json:"refuses"`
}

type herdrTab struct {
	ID    string       `json:"id"`
	Label string       `json:"label"`
	Panes []*herdrPane `json:"panes"`
}

type herdrPane struct {
	ID     string         `json:"id"`
	X      int            `json:"x"`
	Y      int            `json:"y"`
	Width  int            `json:"width"`
	Height int            `json:"height"`
	Agent  map[string]any `json:"agent"`
}

func (p *herdrPane) rect() map[string]any {
	return map[string]any{"x": p.X, "y": p.Y, "width": p.Width, "height": p.Height}
}

func readHerdr(path string) *herdrState {
	text, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	state := &herdrState{}
	if err := json.Unmarshal(text, state); err != nil {
		panic(err)
	}
	return state
}

// writeState keeps what a stand-in knows for its next run.
func writeState(path string, state any) {
	text, err := json.Marshal(state)
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile(path, text, 0o600); err != nil {
		panic(err)
	}
}

func (s *herdrState) find(paneID string) (*herdrTab, *herdrPane) {
	for _, tab := range s.Tabs {
		for _, pane := range tab.Panes {
			if pane.ID == paneID {
				return tab, pane
			}
		}
	}
	return nil, nil
}

func (s *herdrState) newPane(rect herdrPane) *herdrPane {
	s.LastPane++
	rect.ID, rect.Agent = fmt.Sprintf("w1:p%d", s.LastPane), nil
	return &rect
}

// runFakeHerdr is what the test binary does when it is called as herdr.
func runFakeHerdr(path string, args []string) int {
	state := readHerdr(path)
	state.Calls = append(state.Calls, args)
	result, refusal := state.answer(args)
	writeState(path, state)
	if refusal != "" {
		message := strings.ReplaceAll(refusal, "_", " ")
		answer, _ := json.Marshal(map[string]any{"error": map[string]string{"code": refusal, "message": message}})
		fmt.Fprintln(os.Stderr, string(answer))
		return 1
	}
	answer, _ := json.Marshal(map[string]any{"result": result})
	fmt.Println(string(answer))
	return 0
}

func (s *herdrState) answer(args []string) (map[string]any, string) {
	action := strings.Join(args[:2], " ")
	if refusal := s.Refuses[action]; refusal != "" {
		return nil, refusal
	}
	switch action {
	case "api snapshot":
		return map[string]any{"snapshot": s.snapshot()}, ""
	case "tab create":
		pane := s.newPane(herdrPane{Width: 200, Height: 60})
		id := fmt.Sprintf("w1:t%d", len(s.Tabs)+1)
		s.Tabs = append(s.Tabs, &herdrTab{ID: id, Label: optionOf(args, "--label"), Panes: []*herdrPane{pane}})
		return map[string]any{"root_pane": map[string]any{"pane_id": pane.ID}}, ""
	}
	paneID := args[2]
	if slices.Contains(args, "--pane") {
		paneID = optionOf(args, "--pane")
	}
	tab, pane := s.find(paneID)
	if pane == nil {
		return nil, "pane_not_found"
	}
	switch action {
	case "pane split":
		return map[string]any{"pane": map[string]any{"pane_id": s.split(tab, pane, optionOf(args, "--direction"))}}, ""
	case "pane close":
		tab.Panes = slices.DeleteFunc(tab.Panes, func(p *herdrPane) bool { return p == pane })
	case "agent start":
		if s.Busy > 0 {
			s.Busy--
			return nil, "agent_pane_busy"
		}
		session := "id-" + pane.ID
		if slices.Contains(args, "--resume") {
			session = optionOf(args, "--resume")
		}
		pane.Agent = map[string]any{
			"agent": "claude", "agent_status": "idle", "agent_session": map[string]string{"value": session},
			"tokens": map[string]string{"session_label": "🚀 " + pane.ID},
		}
	}
	return map[string]any{}, ""
}

func (s *herdrState) snapshot() map[string]any {
	var panes, tabs, layouts []map[string]any
	for i, tab := range s.Tabs {
		tabs = append(tabs, map[string]any{"tab_id": tab.ID, "workspace_id": "w1", "label": tab.Label, "number": i + 1})
		var rects []map[string]any
		for _, pane := range tab.Panes {
			shown := map[string]any{"pane_id": pane.ID, "tab_id": tab.ID, "workspace_id": "w1", "agent_status": "unknown"}
			maps.Copy(shown, pane.Agent)
			panes = append(panes, shown)
			rects = append(rects, map[string]any{"pane_id": pane.ID, "rect": pane.rect()})
		}
		area := map[string]any{"x": 0, "y": 0, "width": 200, "height": 60}
		layouts = append(layouts, map[string]any{"tab_id": tab.ID, "workspace_id": "w1", "area": area, "panes": rects})
	}
	return map[string]any{"panes": panes, "tabs": tabs, "layouts": layouts}
}

func (s *herdrState) split(tab *herdrTab, pane *herdrPane, direction string) string {
	other := *pane
	if direction == "right" {
		pane.Width /= 2
		other.X, other.Width = pane.X+pane.Width, pane.Width
	} else {
		pane.Height /= 2
		other.Y, other.Height = pane.Y+pane.Height, pane.Height
	}
	made := s.newPane(other)
	tab.Panes = append(tab.Panes, made)
	return made.ID
}
