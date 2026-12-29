package jsonfile_test

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"cos/internal/adapter/out/persistence/jsonfile"
	"cos/internal/core/domain"
	"cos/internal/pkg/apperror"
)

var ctx = context.Background()

func add(id string) func(*domain.Ledger) error {
	return func(l *domain.Ledger) error {
		l.Add(id, domain.NewSession(domain.Ask, "api", "why <b>", time.Unix(1000, 0)))
		return nil
	}
}

func update(t *testing.T, path string, change func(*domain.Ledger) error) {
	t.Helper()
	if err := jsonfile.NewSessionRepository(path).Update(ctx, change); err != nil {
		t.Fatal(err)
	}
}

func load(t *testing.T, path string) *domain.Ledger {
	t.Helper()
	ledger, err := jsonfile.NewSessionProvider(path).Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return ledger
}

func TestSessionProvider_Load(t *testing.T) {
	t.Parallel()
	t.Run("no file is no session", func(t *testing.T) {
		if got := load(t, filepath.Join(t.TempDir(), "ledger.json")); len(got.Sessions) != 0 {
			t.Errorf("sessions %v", got.Sessions)
		}
	})
	t.Run("a session comes back as it was", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "cos", "ledger.json")
		want := fullSession()
		update(t, path, func(l *domain.Ledger) error {
			l.Add("w1:p2", want)
			return nil
		})
		if got := load(t, path).Find("w1:p2"); !reflect.DeepEqual(got, want) {
			t.Errorf("came back as\n%+v; want\n%+v", got, want)
		}
	})
	t.Run("the pane of the main session comes back", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "ledger.json")
		update(t, path, func(l *domain.Ledger) error {
			l.MainPane = "w1:p1"
			return nil
		})
		if got := load(t, path).MainPane; got != "w1:p1" {
			t.Errorf("main pane %q", got)
		}
	})
	t.Run("nothing told is not the same as nobody looked", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "ledger.json")
		for id, told := range map[string]map[string]bool{"w1:p2": nil, "w1:p3": {}} {
			update(t, path, func(l *domain.Ledger) error {
				l.Add(id, &domain.Session{Told: told})
				return nil
			})
			if got := load(t, path).Find(id).Told; (got == nil) != (told == nil) || len(got) != 0 {
				t.Errorf("%#v came back as %#v", told, got)
			}
		}
	})
	t.Run("the sessions come back in the order they were opened", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "ledger.json")
		for _, id := range []string{"w1:p9", "w1:p1", "w1:p5"} {
			update(t, path, add(id))
		}
		var ids []string
		for _, s := range load(t, path).Sessions {
			ids = append(ids, s.PaneID)
		}
		if got := strings.Join(ids, " "); got != "w1:p9 w1:p1 w1:p5" {
			t.Errorf("order %s", got)
		}
	})
	t.Run("an entry of the first version can be read", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "ledger.json")
		text := `{"sessions": [{"pane": "w1:p2", "kind": "ask", "repo": "api", "phase": "working", "new": 1}]}`
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		if s := load(t, path).Find("w1:p2"); s == nil || s.Phase != domain.Working || !s.ClosedAt.IsZero() {
			t.Errorf("read %+v", s)
		}
	})
}

func fullSession() *domain.Session {
	return &domain.Session{
		Kind: domain.Ask, Repo: "api", Folder: "/repos/api", Branch: "fix/a", Title: "왜 <b> & c", Note: "A or B?",
		Phase: domain.Waiting, Stage: domain.Build, SessionID: "abc", ClosedAt: time.Unix(1000, 0),
		State: "waiting", Why: "comments", Since: time.Unix(900, 0),
		Told: map[string]bool{"ci abc": true, "c1": true}, ToldAt: time.Unix(950, 0), Uncommitted: 2,
		Opener: "w1:p5",
		Pulls: domain.Pulls{
			{URL: "https://github.com/me/api/pull/1", State: domain.Unread},
			{
				URL: "https://github.com/me/api/pull/2", State: domain.Open, IsDraft: true, Checks: domain.ChecksFailed,
				Conflict: domain.No, Approved: []string{"alice"}, NeedsApproval: true, HasEnoughApprovals: true,
				Comments: map[string]int{"bob": 2}, OpenPosts: []string{"c1", "c2"}, HasLateComment: true,
				AskedAt: time.Unix(800, 0), Head: "abc", HeadSeenAt: time.Unix(700, 0),
			},
		},
	}
}

func TestSessionRepository_Update(t *testing.T) {
	t.Parallel()
	t.Run("a change that fails leaves the file as it was", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "ledger.json")
		update(t, path, add("w1:p2"))
		err := jsonfile.NewSessionRepository(path).Update(ctx, func(l *domain.Ledger) error {
			l.Remove("w1:p2")
			return apperror.Fail("no_luck", "no luck")
		})
		if !apperror.Has(err, "no_luck") || load(t, path).Find("w1:p2") == nil {
			t.Errorf("error %v, left %v", err, load(t, path).Sessions)
		}
	})
	t.Run("a change of nothing writes nothing", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "ledger.json")
		nothing := func(*domain.Ledger) error { return nil }
		update(t, path, nothing)
		if _, err := os.Stat(path); err == nil {
			t.Error("an empty ledger was written")
		}
		update(t, path, add("w1:p2"))
		before, _ := os.Stat(path)
		update(t, path, nothing)
		if after, _ := os.Stat(path); !os.SameFile(before, after) {
			t.Error("the same ledger was written again")
		}
	})
	t.Run("changes at the same time all stay", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "ledger.json")
		var group sync.WaitGroup
		for i := range 20 {
			group.Go(func() { update(t, path, add("w1:p"+strconv.Itoa(i))) })
		}
		group.Wait()
		if got := len(load(t, path).Sessions); got != 20 {
			t.Errorf("%d sessions; want 20", got)
		}
	})
	t.Run("a broken file is reported and kept", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "ledger.json")
		if err := os.WriteFile(path, []byte(`{"sessions": [`), 0o600); err != nil {
			t.Fatal(err)
		}
		err := jsonfile.NewSessionRepository(path).Update(ctx, add("w1:p2"))
		if !apperror.Has(err, "ledger_broken") || !strings.Contains(err.Error(), "move it away to start over") {
			t.Errorf("error %v", err)
		}
		if text, _ := os.ReadFile(path); string(text) != `{"sessions": [` {
			t.Errorf("the broken file became %q", text)
		}
	})
}
