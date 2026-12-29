package cli_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"os"
	"testing"
	"time"

	"cos/internal/adapter/in/cli"
	"cos/internal/core/domain"
	inport "cos/internal/core/port/in"
)

const fixture = "../../../../../mod/hooks/contract.fixture.ts"

var isUpdate = flag.Bool("update", false, "write what cos prints to the fixture of the mod")

// told answers with fixed sessions and news.
type told struct {
	inport.SessionUseCase
}

func (told) List(context.Context) (domain.Rows, error) {
	open := &domain.Pull{
		URL: "https://github.com/me/api/pull/1", State: domain.Open, Checks: domain.ChecksFailed, Conflict: domain.No,
		Approved: []string{"alice"}, NeedsApproval: true, HasEnoughApprovals: true, Comments: map[string]int{"alice": 1},
		OpenPosts: []string{"c1"},
	}
	work := &domain.Session{
		PaneID: "w1:p2", Kind: domain.Work, Repo: "api", Branch: "fix", Title: "<b> 로그인 & 세션", Stage: domain.InPull,
		SessionID: "abc", Since: time.Unix(1797500000, 0), Uncommitted: 2,
		Pulls: domain.Pulls{open, {URL: "https://github.com/me/web/pull/2", State: domain.Unread}},
	}
	ask := &domain.Session{
		PaneID: "w1:p3", Kind: domain.Ask, Repo: "web", Title: "환율 문의", Note: "답변함", SessionID: "def",
		Opener: "w1:p2",
		Since:  time.Unix(1797500000, 0),
	}
	return domain.Rows{
		{Number: 1, Emoji: "🚀", State: "waiting", Why: "comments", Title: work.Title, Session: work},
		{State: "closed", Title: ask.Title, Session: ask},
	}, nil
}

func (told) Check(context.Context) (*domain.Checkup, error) {
	needs := domain.Needs{{ID: "c1", Kind: domain.NeedsReply}, {ID: "ci abc", Kind: domain.NeedsFix}}
	report := domain.Needs{{ID: "report mine", Kind: domain.NeedsReport}}
	return &domain.Checkup{
		News: domain.NewsList{
			{PaneID: "w1:p2", SessionID: "abc", URL: "https://github.com/me/api/pull/1", Needs: needs},
			{PaneID: "w1:p20", SessionID: "mine", Text: "Run `cos status`.", Needs: report},
		},
		Late:    domain.NewsList{{PaneID: "w1:p3", URL: "https://github.com/me/web/pull/2", Needs: needs[:1]}},
		Failure: errors.New("gh gave no answer in 20s"),
	}, nil
}

func printed(t *testing.T, args ...string) string {
	t.Helper()
	var stdout, stderr, text bytes.Buffer
	c := cli.New(cli.Dependencies{Sessions: told{}, Stdout: &stdout, Stderr: &stderr})
	if code := c.Run(context.Background(), args); code != 0 {
		t.Fatalf("cos %v = %d: %s", args, code, &stderr)
	}
	if err := json.Indent(&text, bytes.TrimSpace(stdout.Bytes()), "", "  "); err != nil {
		t.Fatal(err)
	}
	return text.String()
}

func TestContract(t *testing.T) {
	t.Run("the mod is tested with what cos prints", func(t *testing.T) {
		want := "// Written by `go test ./internal/adapter/in/cli -run Contract -update` in process/: what cos prints.\n" +
			"export const LIST = " + printed(t, "list", "--json") + "\n\nexport const CHECK = " + printed(t, "check") + "\n"
		if *isUpdate {
			if err := os.WriteFile(fixture, []byte(want), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if got, err := os.ReadFile(fixture); err != nil || string(got) != want {
			t.Errorf("the fixture of the mod is not what cos prints (%v): run the test with -update", err)
		}
	})
}
