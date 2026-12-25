// Package herdr drives the terminal that holds the panes and the Claude sessions in them.
package herdr

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"cos/internal/core/domain"
	outport "cos/internal/core/port/out"
	"cos/internal/pkg/apperror"
	"cos/internal/pkg/program"
)

const (
	limit      = 5 * time.Second
	startLimit = 60 * time.Second
	shellLimit = 10 * time.Second
	shellPause = 200 * time.Millisecond
	// herdr types the options of `agent start` into the shell of the pane.
	maxTyped  = 1024
	busyShell = "agent_pane_busy"
	noAgent   = "agent_not_found"
)

// Terminal calls the herdr program. Socket is where the running herdr listens.
type Terminal struct {
	socket string
}

var _ outport.Terminal = (*Terminal)(nil)

func NewTerminal(socket string) *Terminal { return &Terminal{socket: socket} }

// Screen takes everything in one call: the board asks every few seconds.
func (t *Terminal) Screen(ctx context.Context) (*domain.Screen, error) {
	answer, err := ask(ctx, "api", "snapshot")
	if err != nil {
		return nil, err
	}
	if answer.Snapshot == nil {
		return nil, unreadable("api snapshot")
	}
	return answer.Snapshot.toDomain(), nil
}

func (t *Terminal) Split(ctx context.Context, slot domain.Slot) (string, error) {
	answer, err := ask(ctx, "pane", "split", slot.PaneID, "--direction", string(slot.Direction), "--no-focus")
	if err != nil {
		return "", err
	}
	return answer.Pane.ID, nil
}

func (t *Terminal) NewTab(ctx context.Context, workspaceID, label string) (string, error) {
	answer, err := ask(ctx, "tab", "create", "--workspace", workspaceID, "--label", label, "--no-focus")
	if err != nil {
		return "", err
	}
	return answer.RootPane.ID, nil
}

func (t *Terminal) ClosePane(ctx context.Context, paneID string) error {
	return tell(ctx, "pane", "close", paneID)
}

func (t *Terminal) Prompt(ctx context.Context, paneID, text string) error {
	return tell(ctx, "agent", "prompt", paneID, text)
}

func (t *Terminal) Focus(ctx context.Context, paneID string) error {
	err := tell(ctx, "agent", "focus", paneID)
	if apperror.Has(err, noAgent) {
		return t.focusPane(ctx, paneID)
	}
	return err
}

func (t *Terminal) PressEscape(ctx context.Context, paneID string) error {
	return tell(ctx, "pane", "send-keys", paneID, "esc")
}

// Start waits for the shell of a new pane, which takes a moment to be ready.
func (t *Terminal) Start(ctx context.Context, launch domain.Launch) error {
	options, err := optionsOf(launch)
	if err != nil {
		return err
	}
	// The startup files of the shell can change the folder, so it is set once the shell is there.
	if err := tell(ctx, "pane", "run", launch.PaneID, "cd "+quote(launch.Folder)); err != nil {
		return err
	}
	args := []string{"herdr", "agent", "start", launch.Name, "--kind", "claude", "--pane", launch.PaneID,
		"--timeout", strconv.FormatInt(startLimit.Milliseconds(), 10), "--"}
	call := program.Call{Args: append(args, options...), Limit: startLimit + limit}
	giveUp := time.Now().Add(shellLimit)
	for {
		result, err := program.Run(ctx, call)
		if err != nil || result.ExitCode == 0 {
			return err
		}
		why := failureOf(result.Stderr)
		if why.Code != busyShell {
			return refusal(call, result)
		}
		if time.Now().After(giveUp) {
			return apperror.Fail(outport.ShellBusy, "herdr: %s", why.Message)
		}
		time.Sleep(shellPause)
	}
}

func optionsOf(launch domain.Launch) ([]string, error) {
	options := []string{"--append-system-prompt-file", launch.RulesPath}
	if launch.SessionID != "" {
		options = append(options, "--resume", launch.SessionID)
	}
	if launch.Choice.Model != "" {
		options = append(options, "--model", launch.Choice.Model)
	}
	if launch.Choice.Effort != "" {
		options = append(options, "--effort", launch.Choice.Effort)
	}
	typed := 0
	for _, option := range options {
		typed += len(quote(option)) + 1
	}
	if typed > maxTyped || strings.Contains(strings.Join(options, ""), "\n") {
		return nil, apperror.Fail("options_too_long", "the options of claude are too long to type")
	}
	return options, nil
}

func quote(text string) string { return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'" }

func ask(ctx context.Context, args ...string) (*result, error) {
	text, err := run(ctx, args...)
	if err != nil {
		return nil, err
	}
	var answer struct {
		Result *result `json:"result"`
	}
	if json.Unmarshal([]byte(text), &answer) != nil || answer.Result == nil {
		return nil, unreadable(args[0] + " " + args[1])
	}
	return answer.Result, nil
}

func unreadable(action string) error {
	return apperror.Fail("herdr_unreadable", "herdr %s gave an answer cos cannot read", action)
}

func tell(ctx context.Context, args ...string) error {
	_, err := run(ctx, args...)
	return err
}

func run(ctx context.Context, args ...string) (string, error) {
	call := program.Call{Args: append([]string{"herdr"}, args...), Limit: limit}
	ended, err := program.Run(ctx, call)
	if err == nil && ended.ExitCode != 0 {
		err = refusal(call, ended)
	}
	return ended.Stdout, err
}

func refusal(call program.Call, ended program.Result) error {
	if why := failureOf(ended.Stderr); why.Message != "" {
		return why.toError()
	}
	return program.Failure(call, ended)
}
