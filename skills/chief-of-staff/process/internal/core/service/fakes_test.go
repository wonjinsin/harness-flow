package service_test

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"cos/internal/core/domain"
	"cos/internal/core/service"
	"cos/internal/pkg/apperror"
)

const mainPane = "w1:p1"

var area = domain.Rect{Width: 200, Height: 60}

type fakeTab struct {
	tab   domain.Tab
	rects map[string]domain.Rect
}

// world stands in for everything around the service. It keeps state, so tests check what is left behind.
type world struct {
	t         *testing.T
	ledger    *domain.Ledger
	isLocked  bool
	tabs      []*fakeTab
	agents    map[string]*domain.Pane
	started   map[string]domain.Launch
	prompts   map[string]string
	refuses   map[string]error
	onStart   func(domain.Launch)
	lastPane  int
	keys      []string
	checkouts map[string]string
	foreign   map[string]bool
	made      []string
	isDirty   bool
	files     int
	pulls     domain.Pulls
	asked     [][]string
	onLook    func()
}

func newWorld(t *testing.T) *world {
	return &world{
		t:         t,
		ledger:    &domain.Ledger{MainPane: mainPane},
		tabs:      []*fakeTab{{domain.Tab{ID: "w1:t1", Label: "1", Number: 1}, map[string]domain.Rect{mainPane: area}}},
		agents:    map[string]*domain.Pane{},
		started:   map[string]domain.Launch{},
		prompts:   map[string]string{},
		refuses:   map[string]error{},
		lastPane:  1,
		checkouts: map[string]string{},
		foreign:   map[string]bool{},
	}
}

func (w *world) service() *service.SessionService {
	return service.NewSessionService(service.SessionDependencies{
		SessionProvider:   w,
		SessionRepository: w,
		Terminal:          w,
		RuleProvider:      w,
		Checkouts:         w,
		PullProvider:      w,
	})
}

// add remembers a session in a pane, which is closed as long as no tab holds it.
func (w *world) add(paneID string, kind domain.Kind, change func(*domain.Session)) *domain.Session {
	s := domain.NewSession(kind, "api", "why", time.Now())
	s.Folder = "/repos/api"
	if change != nil {
		change(s)
	}
	w.ledger.Add(paneID, s)
	return s
}

// openPane puts a pane in a tab of its own.
func (w *world) openPane(paneID string) {
	number := len(w.tabs) + 1
	tab := domain.Tab{ID: fmt.Sprintf("w1:t%d", number), Label: fmt.Sprintf("cos %d", number), Number: number}
	w.tabs = append(w.tabs, &fakeTab{tab, map[string]domain.Rect{paneID: area}})
}

func (w *world) labels() []string {
	var labels []string
	for _, tab := range w.tabs {
		labels = append(labels, tab.tab.Label)
	}
	return labels
}

func (w *world) paneIDs() []string {
	var ids []string
	for _, tab := range w.tabs {
		ids = append(ids, slices.Sorted(maps.Keys(tab.rects))...)
	}
	return ids
}

func (w *world) tabOf(paneID string) *fakeTab {
	for _, tab := range w.tabs {
		if _, ok := tab.rects[paneID]; ok {
			return tab
		}
	}
	return nil
}

func (w *world) newPaneID() string {
	w.lastPane++
	return fmt.Sprintf("w1:p%d", w.lastPane)
}

func (w *world) Load(context.Context) (*domain.Ledger, error) { return w.ledger, nil }

func (w *world) Update(ctx context.Context, change func(*domain.Ledger) error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if w.isLocked {
		w.t.Fatal("the ledger is locked twice")
	}
	w.isLocked = true
	defer func() { w.isLocked = false }()
	return change(w.ledger)
}

func (w *world) Path(_ context.Context, kind domain.Kind) (string, error) {
	return "/state/" + string(kind) + "-rules.md", nil
}

func (w *world) Text(_ context.Context, kind domain.Kind) (string, error) {
	return "rules of " + string(kind), nil
}

func (w *world) Find(_ context.Context, repo string) (string, error) {
	return "/repos/" + repo, w.refuses["find"]
}

func (w *world) FindOwn(context.Context) (string, error) { return "/repos/tool", nil }

func (w *world) RepoOf(_ context.Context, folder string) (string, error) {
	if w.isLocked {
		w.t.Error("git is asked under the ledger lock")
	}
	return "repo of " + folder, w.refuses["repo"]
}

func (w *world) IsWithin(_ context.Context, folder, top string) bool {
	return strings.HasPrefix(folder, top)
}

func (w *world) HasCheckout(_ context.Context, folder string) bool { return w.checkouts[folder] != "" }

func (w *world) IsOurs(ctx context.Context, folder string) (bool, error) {
	return w.HasCheckout(ctx, folder) && !w.foreign[folder], nil
}

func (w *world) AddWorktree(_ context.Context, tree domain.Worktree) error {
	if w.isLocked {
		w.t.Error("a worktree is made under the ledger lock")
	}
	if err := w.refuses["worktree"]; err != nil {
		return err
	}
	w.checkouts[tree.Folder] = tree.Branch
	w.made = append(w.made, tree.Folder+" on "+tree.Branch)
	return nil
}

func (w *world) RemovableBranch(_ context.Context, folder string) (string, error) {
	if w.isDirty {
		return "", nil
	}
	return w.checkouts[folder], nil
}

func (w *world) CountUncommitted(_ context.Context, folder string) (int, error) {
	if w.isLocked {
		w.t.Error("files are counted under the ledger lock")
	}
	if w.checkouts[folder] == "" {
		return 0, apperror.Fail("program_failed", "git: cannot change to %s", folder)
	}
	return w.files, nil
}

func (w *world) Look(_ context.Context, urls []string) (domain.Pulls, error) {
	if w.isLocked {
		w.t.Error("github is asked under the ledger lock")
	}
	w.asked = append(w.asked, urls)
	if w.onLook != nil {
		w.onLook()
	}
	return w.pulls, w.refuses["look"]
}

func (w *world) RemoveWorktree(ctx context.Context, folder string) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if w.isLocked {
		w.t.Error("a worktree is removed under the ledger lock")
	}
	if err := w.refuses["remove "+folder]; err != nil {
		return err
	}
	delete(w.checkouts, folder)
	return nil
}

func (w *world) Screen(context.Context) (*domain.Screen, error) {
	screen := &domain.Screen{}
	for _, tab := range w.tabs {
		shown := tab.tab
		shown.WorkspaceID, shown.Area = "w1", area
		screen.Tabs = append(screen.Tabs, &shown)
		for _, id := range slices.Sorted(maps.Keys(tab.rects)) {
			pane := domain.Pane{}
			if agent := w.agents[id]; agent != nil {
				pane = *agent
			}
			pane.ID, pane.TabID, pane.WorkspaceID, pane.Rect = id, tab.tab.ID, "w1", tab.rects[id]
			screen.Panes = append(screen.Panes, &pane)
		}
	}
	return screen, nil
}

func (w *world) Split(_ context.Context, slot domain.Slot) (string, error) {
	rects, id := w.tabOf(slot.PaneID).rects, w.newPaneID()
	old := rects[slot.PaneID]
	half, other := old, old
	if slot.Direction == domain.Right {
		half.Width /= 2
		other.X, other.Width = old.X+half.Width, half.Width
	} else {
		half.Height /= 2
		other.Y, other.Height = old.Y+half.Height, half.Height
	}
	rects[slot.PaneID], rects[id] = half, other
	return id, nil
}

func (w *world) NewTab(_ context.Context, _, label string) (string, error) {
	number, id := len(w.tabs)+1, w.newPaneID()
	tab := domain.Tab{ID: fmt.Sprintf("w1:t%d", number), Label: label, Number: number}
	w.tabs = append(w.tabs, &fakeTab{tab, map[string]domain.Rect{id: area}})
	return id, nil
}

func (w *world) ClosePane(ctx context.Context, paneID string) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	for _, action := range []string{"close", "close " + paneID} {
		if err := w.refuses[action]; err != nil {
			return err
		}
	}
	delete(w.tabOf(paneID).rects, paneID)
	delete(w.agents, paneID)
	return nil
}

func (w *world) Focus(_ context.Context, paneID string) error {
	w.keys = append(w.keys, "focus "+paneID)
	return nil
}

func (w *world) PressEscape(_ context.Context, paneID string) error {
	w.keys = append(w.keys, "esc "+paneID)
	return nil
}

func (w *world) Start(_ context.Context, launch domain.Launch) error {
	if w.onStart != nil {
		w.onStart(launch)
	}
	if err := w.refuses["start"]; err != nil {
		return err
	}
	w.started[launch.PaneID] = launch
	id := cmp.Or(launch.SessionID, "id-"+launch.PaneID)
	w.agents[launch.PaneID] = &domain.Pane{Agent: "claude", SessionID: id}
	return nil
}

func (w *world) Prompt(_ context.Context, paneID, text string) error {
	w.prompts[paneID] = text
	return w.refuses["prompt"]
}

func checkError(t *testing.T, err error, code, text string) {
	t.Helper()
	if !apperror.Has(err, code) || err.Error() != text {
		t.Errorf("error = %v; want %s: %s", err, code, text)
	}
}
