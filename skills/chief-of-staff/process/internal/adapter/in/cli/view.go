package cli

import (
	"maps"
	"time"

	"cos/internal/core/domain"
	"cos/internal/pkg/epoch"
	"cos/internal/pkg/oneline"
)

// rowView is a session as `cos list --json` prints it. The board checks this shape and shows an error when it
// is another one. It holds codes only: the words are the board's.
type rowView struct {
	Number  *int   `json:"number"`
	Pane    string `json:"pane"`
	Emoji   string `json:"emoji"`
	State   string `json:"state"`
	Why     string `json:"why"`
	Since   int64  `json:"since"`
	Kind    string `json:"kind"`
	Repo    string `json:"repo"`
	Title   string `json:"title"`
	Note    string `json:"note"`
	Session string `json:"session"`
	// Opener is the pane of the session that asked for this one, or "" when the main session did.
	Opener string `json:"opener"`
	Step   int    `json:"step"`
	// Uncommitted counts the files a session with a worktree of its own has not committed.
	Uncommitted int       `json:"uncommitted"`
	Pulls       pullViews `json:"prs"`
}

type rowViews []*rowView

func newRowViews(rows domain.Rows, now time.Time) rowViews {
	views := rowViews{}
	for _, row := range rows {
		view := &rowView{
			Pane:        row.Session.PaneID,
			Emoji:       row.Emoji,
			State:       row.State,
			Why:         row.Why,
			Since:       epoch.Seconds(row.Session.Since),
			Kind:        string(row.Session.Kind),
			Repo:        row.Session.Repo,
			Title:       row.Title,
			Note:        row.Session.Note,
			Session:     row.Session.SessionID,
			Opener:      row.Session.Opener,
			Step:        row.Session.Step(),
			Uncommitted: row.Session.Uncommitted,
			Pulls:       newPullViews(row.Session.Pulls, now),
		}
		if row.Number > 0 {
			view.Number = &row.Number
		}
		views = append(views, view)
	}
	return views
}

type pullView struct {
	URL           string           `json:"url"`
	State         domain.PullState `json:"state"`
	IsReady       bool             `json:"ready"`
	IsDraft       bool             `json:"draft"`
	Checks        domain.Checks    `json:"ci"`
	Conflict      *bool            `json:"conflict"`
	Approved      []string         `json:"approved"`
	HasEnough     bool             `json:"enough"`
	NeedsApproval bool             `json:"needsApproval"`
	Comments      map[string]int   `json:"comments"`
}

type pullViews []*pullView

func newPullViews(pulls domain.Pulls, now time.Time) pullViews {
	views := pullViews{}
	for _, p := range pulls {
		view := &pullView{
			URL:           p.URL,
			State:         p.State,
			IsReady:       p.IsReady(now),
			IsDraft:       p.IsDraft,
			Checks:        p.Checks,
			Approved:      append([]string{}, p.Approved...),
			HasEnough:     p.HasEnoughApprovals,
			NeedsApproval: p.NeedsApproval,
			Comments:      map[string]int{},
		}
		if p.Conflict != domain.Unknown {
			hasConflict := p.Conflict == domain.Yes
			view.Conflict = &hasConflict
		}
		maps.Copy(view.Comments, p.Comments)
		views = append(views, view)
	}
	return views
}

// checkView is what `cos check` prints: what to tell open sessions, which closed ones got a comment, and why GitHub did
// not answer, if it did not.
type checkView struct {
	News    newsViews `json:"news"`
	Late    lateViews `json:"late"`
	Failure string    `json:"failure"`
}

type newsView struct {
	Pane    string    `json:"pane"`
	Session string    `json:"session"`
	URL     string    `json:"url"`
	Text    string    `json:"text"`
	Needs   needViews `json:"needs"`
}

type newsViews []*newsView

type needView struct {
	ID   string          `json:"id"`
	Kind domain.NeedKind `json:"kind"`
}

type needViews []*needView

type lateView struct {
	Pane string `json:"pane"`
	URL  string `json:"url"`
}

type lateViews []*lateView

func newCheckView(checkup *domain.Checkup) checkView {
	view := checkView{News: newsViews{}, Late: lateViews{}}
	if checkup.Failure != nil {
		view.Failure = oneline.Of(checkup.Failure.Error())
	}
	for _, n := range checkup.News {
		needs := needViews{}
		for _, need := range n.Needs {
			needs = append(needs, &needView{ID: need.ID, Kind: need.Kind})
		}
		view.News = append(view.News, &newsView{
			Pane:    n.PaneID,
			Session: n.SessionID,
			URL:     n.URL,
			Text:    n.Text,
			Needs:   needs,
		})
	}
	for _, n := range checkup.Late {
		view.Late = append(view.Late, &lateView{Pane: n.PaneID, URL: n.URL})
	}
	return view
}
