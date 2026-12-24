package jsonfile

import (
	"bytes"
	"encoding/json"
	"time"

	"cos/internal/core/domain"
)

// file is the stored form of the ledger. An array keeps the order in which the sessions were opened.
type file struct {
	Sessions entries `json:"sessions"`
}

// entry stores a session. Times are seconds since 1970, and a field without a value is left out.
type entry struct {
	Pane    string       `json:"pane"`
	Kind    domain.Kind  `json:"kind"`
	Repo    string       `json:"repo"`
	Folder  string       `json:"folder"`
	Branch  string       `json:"branch,omitempty"`
	Title   string       `json:"title,omitempty"`
	Note    string       `json:"note,omitempty"`
	Phase   domain.Phase `json:"phase"`
	Stage   domain.Phase `json:"stage,omitempty"`
	Session string       `json:"session,omitempty"`
	Active  int64        `json:"active,omitempty"`
	State   string       `json:"state,omitempty"`
	Since   int64        `json:"since,omitempty"`
}

type entries []*entry

func encode(ledger *domain.Ledger) ([]byte, error) {
	stored := file{Sessions: entries{}}
	for _, s := range ledger.Sessions {
		stored.Sessions = append(stored.Sessions, &entry{
			Pane:    s.PaneID,
			Kind:    s.Kind,
			Repo:    s.Repo,
			Folder:  s.Folder,
			Branch:  s.Branch,
			Title:   s.Title,
			Note:    s.Note,
			Phase:   s.Phase,
			Stage:   s.Stage,
			Session: s.SessionID,
			Active:  seconds(s.ActiveAt),
			State:   s.State,
			Since:   seconds(s.Since),
		})
	}
	var text bytes.Buffer
	encoder := json.NewEncoder(&text)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", " ")
	err := encoder.Encode(stored)
	return text.Bytes(), err
}

func decode(text []byte) (*domain.Ledger, error) {
	var stored file
	if err := json.Unmarshal(text, &stored); err != nil {
		return nil, err
	}
	ledger := &domain.Ledger{}
	for _, e := range stored.Sessions {
		ledger.Add(e.Pane, &domain.Session{
			Kind:      e.Kind,
			Repo:      e.Repo,
			Folder:    e.Folder,
			Branch:    e.Branch,
			Title:     e.Title,
			Note:      e.Note,
			Phase:     e.Phase,
			Stage:     e.Stage,
			SessionID: e.Session,
			ActiveAt:  moment(e.Active),
			State:     e.State,
			Since:     moment(e.Since),
		})
	}
	return ledger, nil
}

func seconds(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.Unix()
}

func moment(seconds int64) time.Time {
	if seconds == 0 {
		return time.Time{}
	}
	return time.Unix(seconds, 0)
}
