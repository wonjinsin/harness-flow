package textfile_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"cos/internal/adapter/out/rules/textfile"
	"cos/internal/core/domain"
	"cos/internal/pkg/apperror"
)

func TestRuleProvider_Path(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	t.Run("the text is kept in a file and the path comes back", func(t *testing.T) {
		folder := filepath.Join(t.TempDir(), "cos")
		path, err := textfile.NewRuleProvider(folder).Path(ctx, domain.Ask)
		text, readErr := os.ReadFile(path)
		if err != nil || readErr != nil || !strings.Contains(string(text), "cos status") {
			t.Errorf("Path() = %s, %v; text %q, %v", path, err, text, readErr)
		}
	})
	t.Run("a changed text replaces the file and the same one leaves it alone", func(t *testing.T) {
		rules := textfile.NewRuleProvider(t.TempDir())
		path, _ := rules.Path(ctx, domain.Ask)
		text, _ := os.ReadFile(path)
		before, _ := os.Stat(path)
		_, _ = rules.Path(ctx, domain.Ask)
		if after, _ := os.Stat(path); !os.SameFile(before, after) {
			t.Error("the same text was written again")
		}
		if err := os.WriteFile(path, []byte("old"), 0o600); err != nil {
			t.Fatal(err)
		}
		_, _ = rules.Path(ctx, domain.Ask)
		if again, _ := os.ReadFile(path); string(again) != string(text) {
			t.Errorf("the old text stayed: %q", again)
		}
	})
	t.Run("a session that runs already gets the same rules as text", func(t *testing.T) {
		rules := textfile.NewRuleProvider(t.TempDir())
		path, _ := rules.Path(ctx, domain.Added)
		kept, _ := os.ReadFile(path)
		text, err := rules.Text(ctx, domain.Added)
		if err != nil || text != string(kept) || !strings.Contains(text, "cos status") {
			t.Errorf("Text() = %q, %v; the file has %q", text, err, kept)
		}
	})
	t.Run("a kind without rules is refused", func(t *testing.T) {
		if _, err := textfile.NewRuleProvider(t.TempDir()).Path(ctx, "dance"); !apperror.Has(err, "no_rules") {
			t.Errorf("error %v", err)
		}
	})
}
