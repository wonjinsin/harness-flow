package herdr

import (
	"cmp"
	"encoding/json"

	"cos/internal/core/domain"
	"cos/internal/pkg/apperror"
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
	Title string `json:"terminal_title_stripped"`
	// Folder is where the shell is, and Foreground where the program that runs in it is.
	Folder     string `json:"cwd"`
	Foreground string `json:"foreground_cwd"`
	Tokens     struct {
		SessionLabel string `json:"session_label"`
	} `json:"tokens"`
}

// statuses holds the words of herdr that say more than that Claude does nothing.
var statuses = map[string]domain.PaneStatus{"working": domain.PaneWorking, "blocked": domain.PaneBlocked}

func (p *pane) toDomain() *domain.Pane {
	return &domain.Pane{
		ID:          p.ID,
		TabID:       p.TabID,
		WorkspaceID: p.WorkspaceID,
		Agent:       p.Agent,
		Status:      statuses[p.Status],
		SessionID:   p.AgentSession.Value,
		Title:       p.Title,
		Folder:      cmp.Or(p.Foreground, p.Folder),
		Emoji:       domain.EmojiOf(p.Tokens.SessionLabel),
	}
}

type panes []*pane

type tab struct {
	ID          string `json:"tab_id"`
	WorkspaceID string `json:"workspace_id"`
	Label       string `json:"label"`
	Number      int    `json:"number"`
}

type tabs []*tab

// layout says where the panes of one tab are.
type layout struct {
	TabID string `json:"tab_id"`
	Area  rect   `json:"area"`
	Panes []struct {
		ID   string `json:"pane_id"`
		Rect rect   `json:"rect"`
	} `json:"panes"`
}

type layouts []*layout

type snapshot struct {
	Panes   panes   `json:"panes"`
	Tabs    tabs    `json:"tabs"`
	Layouts layouts `json:"layouts"`
}

func (s *snapshot) toDomain() *domain.Screen {
	areas, rects := map[string]domain.Rect{}, map[string]domain.Rect{}
	for _, l := range s.Layouts {
		areas[l.TabID] = l.Area.toDomain()
		for _, p := range l.Panes {
			rects[p.ID] = p.Rect.toDomain()
		}
	}
	screen := &domain.Screen{}
	for _, p := range s.Panes {
		pane := p.toDomain()
		pane.Rect = rects[p.ID]
		screen.Panes = append(screen.Panes, pane)
	}
	for _, t := range s.Tabs {
		screen.Tabs = append(screen.Tabs, &domain.Tab{
			ID:          t.ID,
			WorkspaceID: t.WorkspaceID,
			Label:       t.Label,
			Number:      t.Number,
			Area:        areas[t.ID],
		})
	}
	return screen
}

// result holds the parts of the answers of herdr that cos reads.
type result struct {
	Snapshot *snapshot `json:"snapshot"`
	Pane     pane      `json:"pane"`
	RootPane pane      `json:"root_pane"`
}

type failure struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (f failure) toError() error {
	return apperror.Wrap(apperror.Fail(f.Code, "%s", f.Message), "herdr_refused", "herdr")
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
