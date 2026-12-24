package herdr

import (
	"encoding/json"

	"cos/internal/core/domain"
)

type rect struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

func (r rect) toDomain() domain.Rect { return domain.Rect(r) }

type pane struct {
	ID           string `json:"pane_id"`
	TabID        string `json:"tab_id"`
	WorkspaceID  string `json:"workspace_id"`
	Agent        string `json:"agent"`
	Status       string `json:"agent_status"`
	AgentSession struct {
		Value string `json:"value"`
	} `json:"agent_session"`
	Tokens struct {
		SessionLabel string `json:"session_label"`
	} `json:"tokens"`
	Rect rect `json:"rect"`
}

func (p *pane) toDomain() *domain.Pane {
	return &domain.Pane{
		ID:          p.ID,
		TabID:       p.TabID,
		WorkspaceID: p.WorkspaceID,
		Agent:       p.Agent,
		Status:      p.Status,
		SessionID:   p.AgentSession.Value,
		Emoji:       domain.EmojiOf(p.Tokens.SessionLabel),
	}
}

type panes []*pane

type tab struct {
	ID     string `json:"tab_id"`
	Label  string `json:"label"`
	Number int    `json:"number"`
}

type tabs []*tab

// result holds the parts of the answers of herdr that cos reads.
type result struct {
	Panes    panes `json:"panes"`
	Tabs     tabs  `json:"tabs"`
	Pane     pane  `json:"pane"`
	RootPane pane  `json:"root_pane"`
	Layout   struct {
		WorkspaceID string `json:"workspace_id"`
		Area        rect   `json:"area"`
		Panes       panes  `json:"panes"`
	} `json:"layout"`
}

type failure struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// failureOf reads why herdr refused; it is empty when herdr did not say it as JSON.
func failureOf(stderr string) failure {
	var answer struct {
		Error failure `json:"error"`
	}
	if json.Unmarshal([]byte(stderr), &answer) != nil {
		return failure{}
	}
	return answer.Error
}
