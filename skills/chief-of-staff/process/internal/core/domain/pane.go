package domain

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

const (
	panesPerTab = 4
	labelPrefix = "cos "
)

// Pane is one terminal pane. Agent is empty until Claude runs in it.
type Pane struct {
	ID          string
	TabID       string
	WorkspaceID string
	Agent       string
	Status      string
	SessionID   string
	Emoji       string
}

type Panes []*Pane

// Find returns the pane with the ID; nil means that it is gone.
func (ps Panes) Find(id string) *Pane {
	for _, p := range ps {
		if p.ID == id {
			return p
		}
	}
	return nil
}

// FirstIn returns a pane of the tab; nil means that the tab has none.
func (ps Panes) FirstIn(tabID string) *Pane {
	for _, p := range ps {
		if p.TabID == tabID {
			return p
		}
	}
	return nil
}

// EmojiOf returns the mark that starts a session label, or nothing when the label starts with a word.
func EmojiOf(label string) string {
	first, _, _ := strings.Cut(label, " ")
	if strings.ContainsFunc(first, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) }) {
		return ""
	}
	return first
}

type Tab struct {
	ID     string
	Label  string
	Number int
}

// IsOurs reports whether cos made the tab. Tabs of the user are left alone.
func (t *Tab) IsOurs() bool { return strings.HasPrefix(t.Label, labelPrefix) }

type Tabs []*Tab

func (ts Tabs) Find(id string) *Tab {
	for _, t := range ts {
		if t.ID == id {
			return t
		}
	}
	return nil
}

// NewLabel returns the label with the smallest number that no tab has. The first tab is the user's.
func (ts Tabs) NewLabel() string {
	for number := 2; ; number++ {
		label := labelPrefix + strconv.Itoa(number)
		if !slices.ContainsFunc(ts, func(t *Tab) bool { return t.Label == label }) {
			return label
		}
	}
}

type Rect struct {
	X      int
	Y      int
	Width  int
	Height int
}

// Layout is where the panes of one tab are, by pane ID.
type Layout struct {
	WorkspaceID string
	Area        Rect
	Rects       map[string]Rect
}

type Direction string

const (
	Right Direction = "right"
	Down  Direction = "down"
)

// Slot is the pane to split for the next session and the direction to split it in.
type Slot struct {
	PaneID    string
	Direction Direction
}

// FreeSlot returns the split that leads to a two by two tab. The tab of the main session takes no other session.
func (l *Layout) FreeSlot(mainID string) (Slot, bool) {
	if _, hasMain := l.Rects[mainID]; hasMain || len(l.Rects) >= panesPerTab {
		return Slot{}, false
	}
	for _, id := range l.inReadingOrder() {
		if l.Rects[id].Width == l.Area.Width {
			return Slot{PaneID: id, Direction: Right}, true
		}
		if l.Rects[id].Height == l.Area.Height {
			return Slot{PaneID: id, Direction: Down}, true
		}
	}
	return Slot{}, false
}

func (l *Layout) inReadingOrder() []string {
	ids := make([]string, 0, len(l.Rects))
	for id := range l.Rects {
		ids = append(ids, id)
	}
	slices.SortFunc(ids, func(a, b string) int {
		return cmp.Or(cmp.Compare(l.Rects[a].Y, l.Rects[b].Y), cmp.Compare(l.Rects[a].X, l.Rects[b].X))
	})
	return ids
}

// Seat orders panes the way the user reads them: this workspace, the tab of the main session, then tab by tab.
type Seat [5]int

// NewSeat takes home, the pane of the main session; nil means that nobody knows it.
func NewSeat(pane, home *Pane, tabNumber int, rect Rect) Seat {
	isAway := home != nil && pane.WorkspaceID != home.WorkspaceID
	isOtherTab := home != nil && pane.TabID != home.TabID
	return Seat{rank(isAway), rank(isOtherTab), tabNumber, rect.Y, rect.X}
}

func rank(isLater bool) int {
	if isLater {
		return 1
	}
	return 0
}

// Seats holds the seat of every open session by pane ID.
type Seats map[string]Seat
