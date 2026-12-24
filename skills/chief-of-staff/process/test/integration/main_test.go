//go:build integration

package integration_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// claudeStart is how the fake claude was started.
type claudeStart struct {
	Args   []string
	Folder string
	Env    []string
}

// runFakeClaude is what the test binary does when it is called as claude.
func runFakeClaude(path string, args []string) int {
	folder, _ := os.Getwd()
	text, _ := json.Marshal(claudeStart{Args: args, Folder: folder, Env: os.Environ()})
	if err := os.WriteFile(path, text, 0o600); err != nil {
		return 1
	}
	return 7
}

// typed runs cos in a terminal of its own, as if the user had typed it.
func (h *home) typed(args ...string) (string, int) {
	h.t.Helper()
	cmd := exec.Command("/usr/bin/script", append([]string{"-q", "/dev/null", h.root + "/bin/cos"}, args...)...)
	for name, value := range h.env {
		cmd.Env = append(cmd.Env, name+"="+value)
	}
	output, _ := cmd.CombinedOutput()
	return string(output), cmd.ProcessState.ExitCode()
}

func (h *home) claude() claudeStart {
	h.t.Helper()
	var start claudeStart
	text, err := os.ReadFile(h.env["FAKE_CLAUDE"])
	check(h.t, err)
	check(h.t, json.Unmarshal(text, &start))
	return start
}

func TestMain_command(t *testing.T) {
	t.Parallel()
	skill, err := filepath.Abs("../../..")
	check(t, err)
	t.Run("main opens only in a terminal", func(t *testing.T) {
		h := newHome(t)
		equal(t, h.fails(1, "main"), "cos: type `cos main` yourself, in a herdr pane\n")
		h.env["HERDR_PANE_ID"] = ""
		output, code := h.typed("main")
		equal(t, code, 1)
		contains(t, output, "in a herdr pane")
		if _, err := os.Stat(h.env["FAKE_CLAUDE"]); err == nil {
			t.Error("claude was started")
		}
	})
	t.Run("main loads the chief of staff skill before anything else", func(t *testing.T) {
		h := newHome(t)
		output, code := h.typed("main", "--model", "sonnet")
		if code != 7 {
			t.Fatalf("cos main = %d: %s", code, output)
		}
		start := h.claude()
		equal(t, start.Args[:3], []string{"--plugin-dir", skill + "/mod", "--append-system-prompt"})
		contains(t, start.Args[3], "read `"+skill+"/SKILL.md`")
		equal(t, start.Args[4:], []string{"--model", "sonnet"})
	})
	t.Run("main runs in the main checkout of its own repository", func(t *testing.T) {
		h := newHome(t)
		h.typed("main")
		output, err := exec.Command("git", "worktree", "list", "--porcelain").Output()
		check(t, err)
		first, _, _ := strings.Cut(string(output), "\n")
		equal(t, h.claude().Folder, strings.TrimPrefix(first, "worktree "))
	})
	t.Run("main marks its claude so the stop hook can stay quiet", func(t *testing.T) {
		h := newHome(t)
		h.typed("main")
		if !slices.Contains(h.claude().Env, "COS_MAIN=1") {
			t.Error("COS_MAIN is not set")
		}
	})
	t.Run("main opens claude in the fullscreen layout that docks the board", func(t *testing.T) {
		h := newHome(t)
		h.typed("main")
		if !slices.Contains(h.claude().Env, "CLAUDE_CODE_NO_FLICKER=1") {
			t.Error("CLAUDE_CODE_NO_FLICKER is not set")
		}
		h.env["CLAUDE_CODE_NO_FLICKER"] = "0"
		h.typed("main")
		if env := h.claude().Env; !slices.Contains(env, "CLAUDE_CODE_NO_FLICKER=0") {
			t.Error("the choice of the user is lost")
		}
	})
}
