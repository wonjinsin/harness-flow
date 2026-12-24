package domain_test

import (
	"slices"
	"testing"

	"cos/internal/core/domain"
)

var area = domain.Rect{Width: 200, Height: 60}

func layoutOf(rects map[string]domain.Rect) *domain.Layout {
	return &domain.Layout{WorkspaceID: "w1", Area: area, Rects: rects}
}

func TestLayout_FreeSlot(t *testing.T) {
	t.Parallel()
	left, right := domain.Rect{Width: 100, Height: 60}, domain.Rect{X: 100, Width: 100, Height: 60}
	topLeft, bottomLeft := domain.Rect{Width: 100, Height: 30}, domain.Rect{Y: 30, Width: 100, Height: 30}
	topRight := domain.Rect{X: 100, Width: 100, Height: 30}
	bottomRight := domain.Rect{X: 100, Y: 30, Width: 100, Height: 30}
	type rects = map[string]domain.Rect
	for _, tc := range []struct {
		name  string
		rects rects
		want  domain.Slot
	}{
		{"a tab fills up to two by two: one pane", rects{"a": area}, domain.Slot{PaneID: "a", Direction: "right"}},
		{"a tab fills up to two by two: two panes", rects{"a": left, "b": right},
			domain.Slot{PaneID: "a", Direction: "down"}},
		{"a tab fills up to two by two: three panes", rects{"a": topLeft, "b": right, "c": bottomLeft},
			domain.Slot{PaneID: "b", Direction: "down"}},
		{"a full tab takes no more", rects{"a": topLeft, "b": topRight, "c": bottomLeft, "d": bottomRight},
			domain.Slot{}},
		{"the tab of main takes no other session", rects{"main": area}, domain.Slot{}},
		{"a tab the user split another way is left alone", rects{
			"a": {Width: 60, Height: 40}, "b": {X: 60, Width: 140, Height: 40}, "c": {Y: 40, Width: 90, Height: 20},
		}, domain.Slot{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			slot, ok := layoutOf(tc.rects).FreeSlot("main")
			if slot != tc.want || ok != (tc.want.PaneID != "") {
				t.Fatalf("FreeSlot() = %v, %v; want %v", slot, ok, tc.want)
			}
		})
	}
}

func TestTabs_NewLabel(t *testing.T) {
	t.Parallel()
	t.Run("a new tab takes a number that no tab has", func(t *testing.T) {
		tabs := domain.Tabs{{Label: "1"}, {Label: "cos 2"}, {Label: "cos 4"}}
		if got := tabs.NewLabel(); got != "cos 3" {
			t.Fatalf("NewLabel() = %q; want cos 3", got)
		}
	})
}

func TestTab_IsOurs(t *testing.T) {
	t.Parallel()
	t.Run("only tabs named by cos are used", func(t *testing.T) {
		for label, want := range map[string]bool{"cos 2": true, "1": false, "cosmos": false, "my cos 2": false} {
			if got := (&domain.Tab{Label: label}).IsOurs(); got != want {
				t.Errorf("IsOurs() of %q = %v; want %v", label, got, want)
			}
		}
	})
}

func TestEmojiOf(t *testing.T) {
	t.Parallel()
	t.Run("the emoji is the mark herdr shows", func(t *testing.T) {
		for label, want := range map[string]string{"🌀 fix login": "🌀", "✳️ x": "✳️", "fix login": "", "1 x": "", "": ""} {
			if got := domain.EmojiOf(label); got != want {
				t.Errorf("EmojiOf(%q) = %q; want %q", label, got, want)
			}
		}
	})
}

func TestNewSeat(t *testing.T) {
	t.Parallel()
	t.Run("seats read the main tab first and each tab row by row", func(t *testing.T) {
		home := &domain.Pane{ID: "main", TabID: "t3", WorkspaceID: "w1"}
		seat := func(workspace, tab string, number int, rect domain.Rect) domain.Seat {
			return domain.NewSeat(&domain.Pane{TabID: tab, WorkspaceID: workspace}, home, number, rect)
		}
		want := []domain.Seat{
			seat("w1", "t3", 3, domain.Rect{}),
			seat("w1", "t1", 1, domain.Rect{}),
			seat("w1", "t2", 2, domain.Rect{}),
			seat("w1", "t2", 2, domain.Rect{X: 100}),
			seat("w1", "t2", 2, domain.Rect{Y: 30}),
			seat("w2", "t1", 1, domain.Rect{}),
		}
		if !slices.IsSortedFunc(want, func(a, b domain.Seat) int { return slices.Compare(a[:], b[:]) }) {
			t.Fatalf("seats are out of order: %v", want)
		}
	})
}
