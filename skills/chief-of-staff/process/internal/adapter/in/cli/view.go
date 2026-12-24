package cli

import (
	"time"

	"cos/internal/core/domain"
)

// rowView is a session as `cos list --json` prints it. The board checks this shape and shows an error when it
// is another one. It holds codes only: the words are the board's.
type rowView struct {
	Number  *int   `json:"number"`
	Pane    string `json:"pane"`
	Emoji   string `json:"emoji"`
	State   string `json:"state"`
	Since   int64  `json:"since"`
	Kind    string `json:"kind"`
	Repo    string `json:"repo"`
	Title   string `json:"title"`
	Note    string `json:"note"`
	Session string `json:"session"`
}

type rowViews []*rowView

func newRowViews(rows domain.Rows) rowViews {
	views := rowViews{}
	for _, row := range rows {
		view := &rowView{
			Pane:    row.Session.PaneID,
			Emoji:   row.Emoji,
			State:   row.State,
			Since:   seconds(row.Session.Since),
			Kind:    string(row.Session.Kind),
			Repo:    row.Session.Repo,
			Title:   row.Session.Title,
			Note:    row.Session.Note,
			Session: row.Session.SessionID,
		}
		if row.Number > 0 {
			view.Number = &row.Number
		}
		views = append(views, view)
	}
	return views
}

func seconds(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.Unix()
}
