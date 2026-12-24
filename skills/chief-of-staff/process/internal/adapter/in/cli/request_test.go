package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"cos/internal/pkg/apperror"
)

// scratchpad returns a root with a scratchpad in it, the way Claude Code lays them out.
func scratchpad(t *testing.T) (root, pad string) {
	t.Helper()
	real, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	pad = filepath.Join(real, "s", "1", "scratchpad")
	if err := os.MkdirAll(pad, 0o700); err != nil {
		t.Fatal(err)
	}
	return real + "/", pad
}

func write(t *testing.T, path, text string) string {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestReadRequest(t *testing.T) {
	t.Parallel()
	t.Run("the request is read as written", func(t *testing.T) {
		root, pad := scratchpad(t)
		text, err := readRequest(write(t, pad+"/a.md", "왜 \"$HOME\"?\n\n 둘째 줄\n\n"), root)
		if err != nil || text != "왜 \"$HOME\"?\n\n 둘째 줄" {
			t.Errorf("readRequest() = %q, %v", text, err)
		}
	})
	t.Run("a missing file is refused", func(t *testing.T) {
		root, pad := scratchpad(t)
		if _, err := readRequest(pad+"/none.md", root); !apperror.Has(err, "request_not_read") {
			t.Errorf("error %v", err)
		}
	})
	t.Run("a file outside a scratchpad is refused", func(t *testing.T) {
		root, pad := scratchpad(t)
		beside := write(t, filepath.Dir(pad)+"/a.md", "x")
		elsewhere := write(t, t.TempDir()+"/a.md", "x")
		for _, path := range []string{beside, elsewhere, pad + "/../a.md"} {
			if _, err := readRequest(path, root); !apperror.Has(err, "request_refused") {
				t.Errorf("%s: error %v", path, err)
			}
		}
	})
	t.Run("a symlink is refused", func(t *testing.T) {
		root, pad := scratchpad(t)
		secret := write(t, filepath.Dir(pad)+"/secret", "x")
		if err := os.Symlink(secret, pad+"/link.md"); err != nil {
			t.Fatal(err)
		}
		if _, err := readRequest(pad+"/link.md", root); !apperror.Has(err, "request_refused") {
			t.Errorf("error %v", err)
		}
	})
	t.Run("a folder behind a symlink is refused", func(t *testing.T) {
		root, pad := scratchpad(t)
		outside := t.TempDir()
		write(t, outside+"/a.md", "x")
		if err := os.Symlink(outside, pad+"/folder"); err != nil {
			t.Fatal(err)
		}
		if _, err := readRequest(pad+"/folder/a.md", root); !apperror.Has(err, "request_refused") {
			t.Errorf("error %v", err)
		}
	})
	t.Run("what is no plain text is refused", func(t *testing.T) {
		root, pad := scratchpad(t)
		for name, text := range map[string]string{
			"empty": "\n", "nul": "a\x00b", "latin": "caf\xe9", "large": strings.Repeat("a", maxRequest+1),
		} {
			if _, err := readRequest(write(t, pad+"/"+name, text), root); !apperror.Has(err, "request_refused") {
				t.Errorf("%s: error %v", name, err)
			}
		}
		if _, err := readRequest(pad, root); !apperror.Has(err, "request_refused") {
			t.Errorf("folder: error %v", err)
		}
	})
}

func TestSplitChoice(t *testing.T) {
	t.Parallel()
	t.Run("options are read at the end only", func(t *testing.T) {
		args := []string{"api", "f", "why", "--model", "opus", "--effort", "max"}
		rest, choice, err := splitChoice(args, 3)
		if err != nil || strings.Join(rest, " ") != "api f why" || choice.Model != "opus" || choice.Effort != "max" {
			t.Errorf("splitChoice() = %v, %+v, %v", rest, choice, err)
		}
	})
	t.Run("a title that looks like an option is still a title", func(t *testing.T) {
		rest, choice, err := splitChoice([]string{"api", "--model", "opus"}, 3)
		if err != nil || len(rest) != 3 || choice.Model != "" {
			t.Errorf("splitChoice() = %v, %+v, %v", rest, choice, err)
		}
	})
	t.Run("a model or effort outside the list is refused", func(t *testing.T) {
		for _, option := range [][]string{{"--model", "gpt"}, {"--effort", "huge"}} {
			_, _, err := splitChoice(append([]string{"api", "f", "why"}, option...), 3)
			if !apperror.Has(err, "unknown_choice") {
				t.Errorf("%v: error %v", option, err)
			}
		}
	})
}
