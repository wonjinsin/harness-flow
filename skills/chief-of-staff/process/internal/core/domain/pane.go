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

// PaneStatus is what Claude does in a pane. It is empty when Claude does nothing there.
type PaneStatus string

const (
	PaneWorking PaneStatus = "working"
	PaneBlocked PaneStatus = "blocked"
)

const claude = "claude"

// Pane is one terminal pane. Agent is what the terminal takes the program in it for, and empty when that is none.
type Pane struct {
	ID          string
	TabID       string
	WorkspaceID string
	Agent       string
	Status      PaneStatus
	SessionID   string
	Title       string
	Folder      string
	Emoji       string
	Rect        Rect
}

func (p *Pane) hasClaude() bool { return p.Agent == claude }

// State names what the pane shows, for a session that is not on the board.
func (p *Pane) State() string { return cmp.Or(string(p.Status), stateIdle) }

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

// EmojiOf returns the mark that starts a session label, or nothing when the label starts with a word.
func EmojiOf(label string) string {
	first, _, _ := strings.Cut(label, " ")
	if strings.ContainsFunc(first, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) }) {
		return ""
	}
	return first
}

// Tab is one tab of a workspace. Area is the room that its panes share.
type Tab struct {
	ID          string
	WorkspaceID string
	Label       string
	Number      int
	Area        Rect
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

type Rect struct {
	X      int
	Y      int
	Width  int
	Height int
}

// Screen is what the terminal shows at one moment.
type Screen struct {
	Panes Panes
	Tabs  Tabs
}

// NewLabel returns the label with the smallest number that no tab of the workspace has. The first tab is the user's.
func (s *Screen) NewLabel(workspaceID string) string {
	for number := 2; ; number++ {
		label := labelPrefix + strconv.Itoa(number)
		isTaken := func(t *Tab) bool { return t.WorkspaceID == workspaceID && t.Label == label }
		if !slices.ContainsFunc(s.Tabs, isTaken) {
			return label
		}
	}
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

// FreeSlot returns a split of a tab that cos made in the workspace, on the way to two by two. The tab of the main
// session takes no other session; home is its pane, or nil.
func (s *Screen) FreeSlot(workspaceID string, home *Pane) (Slot, bool) {
	for _, tab := range s.Tabs {
		if tab.WorkspaceID != workspaceID || !tab.IsOurs() || home != nil && home.TabID == tab.ID {
			continue
		}
		if slot, ok := tab.freeSlot(s.Panes); ok {
			return slot, true
		}
	}
	return Slot{}, false
}

func (t *Tab) freeSlot(panes Panes) (Slot, bool) {
	inside := slices.DeleteFunc(slices.Clone(panes), func(p *Pane) bool { return p.TabID != t.ID })
	if len(inside) >= panesPerTab {
		return Slot{}, false
	}
	slices.SortFunc(inside, func(a, b *Pane) int {
		return cmp.Or(cmp.Compare(a.Rect.Y, b.Rect.Y), cmp.Compare(a.Rect.X, b.Rect.X))
	})
	for _, p := range inside {
		if p.Rect.Width == t.Area.Width {
			return Slot{PaneID: p.ID, Direction: Right}, true
		}
		if p.Rect.Height == t.Area.Height {
			return Slot{PaneID: p.ID, Direction: Down}, true
		}
	}
	return Slot{}, false
}

// Seat orders panes the way the user reads them: this workspace, the tab of the main session, then tab by tab.
type Seat [5]int

// NewSeat takes home, the pane of the main session; nil means that nobody knows it.
func NewSeat(pane, home *Pane, tabNumber int) Seat {
	isAway := home != nil && pane.WorkspaceID != home.WorkspaceID
	isOtherTab := home != nil && pane.TabID != home.TabID
	return Seat{rank(isAway), rank(isOtherTab), tabNumber, pane.Rect.Y, pane.Rect.X}
}

func rank(isLater bool) int {
	if isLater {
		return 1
	}
	return 0
}

// Seats holds the seat of every open session by pane ID.
type Seats map[string]Seat
