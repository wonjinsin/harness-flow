//go:build integration

// Package integration_test runs the built cos against stand-ins for herdr and gh, in a home of its own.
package integration_test

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const mainPane = "w1:p1"

var binary string

func TestMain(m *testing.M) {
	// The folder of a test holds links named herdr, gh, and claude to this very program.
	switch filepath.Base(os.Args[0]) {
	case "herdr":
		os.Exit(runFakeHerdr(os.Getenv("FAKE_HERDR"), os.Args[1:]))
	case "gh":
		os.Exit(runFakeGH(os.Getenv("FAKE_GH"), os.Args[1:]))
	case "claude":
		os.Exit(runFakeClaude(os.Getenv("FAKE_CLAUDE"), os.Args[1:]))
	}
	binary, _ = filepath.Abs("../../bin/cos-test")
	build := exec.Command("go", "build", "-o", binary, "cos/cmd/cos")
	if output, err := build.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "%s%v\n", output, err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}

// home is one user: a home folder, repositories, a scratchpad, and a herdr with the pane of the main session.
type home struct {
	t     *testing.T
	root  string
	repos string
	pad   string
	env   map[string]string
}

func newHome(t *testing.T) *home {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	check(t, err)
	// cos takes requests only from a scratchpad of Claude, which has a fixed place.
	claude := fmt.Sprintf("/private/tmp/claude-%d", os.Getuid())
	check(t, os.MkdirAll(claude, 0o700))
	session, err := os.MkdirTemp(claude, "cos-test-")
	check(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(session) })
	h := &home{t: t, root: root, repos: root + "/repos", pad: session + "/scratchpad"}
	for _, folder := range []string{h.pad, h.repos + "/api/.git", root + "/bin"} {
		check(t, os.MkdirAll(folder, 0o700))
	}
	self, err := os.Executable()
	check(t, err)
	for _, name := range []string{"herdr", "gh", "claude"} {
		check(t, os.Symlink(self, root+"/bin/"+name))
	}
	check(t, os.Symlink(binary, root+"/bin/cos"))
	h.env = map[string]string{
		"PATH":           root + "/bin:/usr/bin:/bin",
		"HOME":           root,
		"HERDR_PANE_ID":  mainPane,
		"COS_REPOS_ROOT": h.repos,
		"FAKE_HERDR":     root + "/herdr.json",
		"FAKE_GH":        root + "/gh.json",
		"FAKE_CLAUDE":    root + "/claude.json",
	}
	main := &herdrTab{ID: "w1:t1", Label: "1", Panes: []*herdrPane{{ID: mainPane, Width: 200, Height: 60}}}
	writeState(h.env["FAKE_HERDR"], &herdrState{Tabs: []*herdrTab{main}, LastPane: 1})
	return h
}

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func (h *home) herdr() *herdrState { return readHerdr(h.env["FAKE_HERDR"]) }

func (h *home) setHerdr(change func(*herdrState)) {
	state := h.herdr()
	change(state)
	writeState(h.env["FAKE_HERDR"], state)
}

// calls returns the calls of herdr that start with the words.
func (h *home) calls(words ...string) [][]string {
	var found [][]string
	for _, call := range h.herdr().Calls {
		if len(call) >= len(words) && slices.Equal(call[:len(words)], words) {
			found = append(found, call)
		}
	}
	return found
}

// optionOf returns the word after the option.
func optionOf(args []string, name string) string { return args[slices.Index(args, name)+1] }

// rules returns what the first session was told to work by.
func (h *home) rules() string {
	h.t.Helper()
	text, err := os.ReadFile(optionOf(h.calls("agent", "start")[0], "--append-system-prompt-file"))
	check(h.t, err)
	return string(text)
}

func (h *home) environ() []string {
	var env []string
	for name, value := range h.env {
		env = append(env, name+"="+value)
	}
	return env
}

// mainCheckout is the main checkout of the repository that holds these tests.
func mainCheckout(t *testing.T) string {
	t.Helper()
	output, err := exec.Command("git", "worktree", "list", "--porcelain").Output()
	check(t, err)
	first, _, _ := strings.Cut(string(output), "\n")
	return strings.TrimPrefix(first, "worktree ")
}

type ended struct {
	stdout string
	stderr string
	code   int
}

// from runs cos in the pane.
func (h *home) from(pane string, args ...string) ended {
	h.t.Helper()
	cmd := exec.Command(h.root+"/bin/cos", args...)
	cmd.Env = append(h.environ(), "HERDR_PANE_ID="+pane)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		h.t.Fatal(err)
	}
	return ended{stdout.String(), stderr.String(), cmd.ProcessState.ExitCode()}
}

// ok runs cos in the main pane, expects it to work, and returns what it said.
func (h *home) ok(args ...string) string {
	h.t.Helper()
	return h.okFrom(mainPane, args...)
}

func (h *home) okFrom(pane string, args ...string) string {
	h.t.Helper()
	got := h.from(pane, args...)
	if got.code != 0 || got.stderr != "" {
		h.t.Fatalf("cos %v = %d: %s", args, got.code, got.stderr)
	}
	return strings.TrimRight(got.stdout, "\n")
}

// fails runs cos in the main pane, expects the exit code and no output, and returns why.
func (h *home) fails(code int, args ...string) string {
	h.t.Helper()
	got := h.from(mainPane, args...)
	if got.code != code || got.stdout != "" {
		h.t.Fatalf("cos %v = %d with output %q; want %d", args, got.code, got.stdout, code)
	}
	return got.stderr
}

// request writes a request file in the scratchpad.
func (h *home) request(text string) string {
	h.t.Helper()
	path := h.pad + "/request.md"
	check(h.t, os.WriteFile(path, []byte(text), 0o600))
	return path
}

func equal(t *testing.T, got, want any) {
	t.Helper()
	if fmt.Sprintf("%q", got) != fmt.Sprintf("%q", want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func contains(t *testing.T, text, part string) {
	t.Helper()
	if !strings.Contains(text, part) {
		t.Errorf("%q does not contain %q", text, part)
	}
}
