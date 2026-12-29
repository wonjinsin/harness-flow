package jsonfile

import (
	"bytes"
	"encoding/json"
	"maps"
	"slices"

	"cos/internal/core/domain"
	"cos/internal/pkg/epoch"
)

// file is the stored form of the ledger. An array keeps the order in which the sessions were opened.
type file struct {
	Sessions entries `json:"sessions"`
	Main     string  `json:"main,omitempty"`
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
	Closed  int64        `json:"closed,omitempty"`
	Pulls   pulls        `json:"pulls,omitempty"`
	// Told is null in a session whose pull requests nobody looked at, and [] when it was told nothing.
	Told        []string `json:"told,omitzero"`
	ToldAt      int64    `json:"told_at,omitempty"`
	Uncommitted int      `json:"uncommitted,omitempty"`
	State       string   `json:"state,omitempty"`
	Why         string   `json:"why,omitempty"`
	Since       int64    `json:"since,omitempty"`
	Opener      string   `json:"opener,omitempty"`
}

type entries []*entry

func encode(ledger *domain.Ledger) ([]byte, error) {
	stored := file{Sessions: entries{}, Main: ledger.MainPane}
	for _, s := range ledger.Sessions {
		stored.Sessions = append(stored.Sessions, &entry{
			Pane:        s.PaneID,
			Kind:        s.Kind,
			Repo:        s.Repo,
			Folder:      s.Folder,
			Branch:      s.Branch,
			Title:       s.Title,
			Note:        s.Note,
			Phase:       s.Phase,
			Stage:       s.Stage,
			Session:     s.SessionID,
			Closed:      epoch.Seconds(s.ClosedAt),
			Pulls:       newPulls(s.Pulls),
			Told:        idsOf(s.Told),
			ToldAt:      epoch.Seconds(s.ToldAt),
			Uncommitted: s.Uncommitted,
			State:       s.State,
			Why:         s.Why,
			Since:       epoch.Seconds(s.Since),
			Opener:      s.Opener,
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
	ledger := &domain.Ledger{MainPane: stored.Main}
	for _, e := range stored.Sessions {
		ledger.Add(e.Pane, &domain.Session{
			Kind:        e.Kind,
			Repo:        e.Repo,
			Folder:      e.Folder,
			Branch:      e.Branch,
			Title:       e.Title,
			Note:        e.Note,
			Phase:       e.Phase,
			Stage:       e.Stage,
			SessionID:   e.Session,
			ClosedAt:    epoch.Time(e.Closed),
			Pulls:       e.Pulls.toDomain(),
			Told:        setOf(e.Told),
			ToldAt:      epoch.Time(e.ToldAt),
			Uncommitted: e.Uncommitted,
			State:       e.State,
			Why:         e.Why,
			Since:       epoch.Time(e.Since),
			Opener:      e.Opener,
		})
	}
	return ledger, nil
}

func idsOf(told map[string]bool) []string {
	if told == nil {
		return nil
	}
	return append([]string{}, slices.Sorted(maps.Keys(told))...)
}

func setOf(ids []string) map[string]bool {
	if ids == nil {
		return nil
	}
	told := map[string]bool{}
	for _, id := range ids {
		told[id] = true
	}
	return told
}
