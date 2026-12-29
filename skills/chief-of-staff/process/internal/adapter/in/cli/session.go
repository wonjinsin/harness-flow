package cli

import (
	"cmp"
	"context"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"time"

	"cos/internal/core/domain"
	"cos/internal/core/port/in/command"
	"cos/internal/pkg/oneline"
)

const (
	notOurs = "cos did not open this pane, nothing recorded"
	// doneNote reaches the session before it writes its last message.
	doneNote = "Recorded: the board now recommends closing this session, unless a pull request of it is open. " +
		"If the last message you are about to write asks or offers the user anything, run " +
		"`cos status waiting \"<what you need from them>\"` before you write it. " +
		"Then end the turn with that message, not with a `cos` call."
)

func (c *CLI) main(ctx context.Context, args []string) error {
	return c.sessions.Main(ctx, command.MainCommand{Caller: c.caller, Options: args})
}

func (c *CLI) ask(ctx context.Context, args []string) error {
	args, request, choice, err := splitRequest(args, 3)
	if err != nil {
		return err
	}
	cmd := command.AskCommand{Caller: c.caller, Repo: args[0], Title: args[2], Request: request, Choice: choice}
	return c.sessions.Ask(ctx, cmd, c.sayOpened)
}

// splitRequest takes count words, the last two a request file and a title, and reads the file.
func splitRequest(args []string, count int) ([]string, string, domain.Choice, error) {
	args, choice, err := splitChoice(args, count)
	if err != nil {
		return nil, "", choice, err
	}
	if len(args) != count {
		return nil, "", choice, errUsage
	}
	request, err := readRequest(args[count-2], scratchpads())
	return args, request, choice, err
}

func (c *CLI) work(ctx context.Context, args []string) error {
	args, request, choice, err := splitRequest(args, 4)
	if err != nil {
		return err
	}
	return c.sessions.Work(ctx, command.WorkCommand{
		Caller:  c.caller,
		Repo:    args[0],
		Branch:  args[1],
		Title:   args[3],
		Request: request,
		Choice:  choice,
	}, c.sayOpened)
}

func (c *CLI) review(ctx context.Context, args []string) error {
	args, choice, err := splitChoice(args, 2)
	if err != nil {
		return err
	}
	if len(args) != 2 && len(args) != 3 {
		return errUsage
	}
	if err := checkPull(args[1]); err != nil {
		return err
	}
	cmd := command.ReviewCommand{Caller: c.caller, Repo: args[0], URL: args[1], Choice: choice}
	if len(args) == 3 {
		cmd.Title = args[2]
	}
	return c.sessions.Review(ctx, cmd, c.sayOpened)
}

func (c *CLI) sayOpened(paneID, resumed string) {
	if resumed != "" {
		paneID += " (resumed " + resumed + ")"
	}
	c.say(paneID)
}

func (c *CLI) add(ctx context.Context, args []string) error {
	if len(args) != 1 && len(args) != 2 {
		return errUsage
	}
	cmd := command.AddCommand{PaneID: args[0]}
	if len(args) == 2 {
		cmd.Title = args[1]
	}
	if err := c.sessions.Add(ctx, cmd); err != nil {
		return err
	}
	c.say(cmd.PaneID)
	return nil
}

func (c *CLI) remove(ctx context.Context, args []string) error {
	if len(args) != 1 {
		return errUsage
	}
	return c.sessions.Remove(ctx, command.RemoveCommand{Caller: c.caller, Target: args[0]})
}

func (c *CLI) close(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return errUsage
	}
	return c.sessions.Close(ctx, command.CloseCommand{Caller: c.caller, Targets: args}, c.say)
}

func (c *CLI) reopen(ctx context.Context, args []string) error {
	if len(args) != 1 {
		return errUsage
	}
	return c.sessions.Reopen(ctx, command.ReopenCommand{Caller: c.caller, PaneID: args[0]}, c.sayOpened)
}

func (c *CLI) focus(ctx context.Context, args []string) error {
	isReleased := len(args) == 2 && args[1] == "--release"
	if len(args) != 1 && !isReleased {
		return errUsage
	}
	return c.sessions.Focus(ctx, command.FocusCommand{Caller: c.caller, Target: args[0], IsReleased: isReleased})
}

func (c *CLI) status(ctx context.Context, args []string) error {
	if len(args) != 2 || !domain.Phase(args[0]).IsReportable() {
		return errUsage
	}
	cmd := command.ReportCommand{Caller: c.caller, Phase: domain.Phase(args[0]), Note: args[1]}
	kind, err := c.sessions.Report(ctx, cmd)
	if err != nil {
		return err
	}
	if kind == "" {
		c.say(notOurs)
	}
	if cmd.Phase == domain.Done && kind.RemindsWhenDone() {
		c.say(doneNote)
	}
	return nil
}

func (c *CLI) check(ctx context.Context, args []string) error {
	if len(args) > 0 {
		return errUsage
	}
	news, late, err := c.sessions.Check(ctx)
	if err != nil {
		return err
	}
	return c.sayJSON(newCheckView(news, late))
}

func (c *CLI) clean(ctx context.Context, args []string) error {
	if len(args) > 0 {
		return errUsage
	}
	return c.sessions.Clean(ctx)
}

func (c *CLI) pr(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return errUsage
	}
	for _, url := range args {
		if err := checkPull(url); err != nil {
			return err
		}
	}
	kind, err := c.sessions.Own(ctx, command.OwnCommand{Caller: c.caller, URLs: args})
	if err == nil && kind == "" {
		c.say(notOurs)
	}
	return err
}

func (c *CLI) told(ctx context.Context, args []string) error {
	if len(args) < 2 {
		return errUsage
	}
	return c.sessions.Told(ctx, command.ToldCommand{PaneID: args[0], NeedIDs: args[1:]})
}

func (c *CLI) list(ctx context.Context, args []string) error {
	if slices.Equal(args, []string{"--others"}) {
		return c.listOthers(ctx)
	}
	isJSON := slices.Equal(args, []string{"--json"})
	if len(args) > 0 && !isJSON {
		return errUsage
	}
	rows, err := c.sessions.List(ctx, c.caller)
	if err != nil {
		return err
	}
	if isJSON {
		return c.sayJSON(newRowViews(rows, time.Now()))
	}
	for _, row := range rows {
		c.say(strings.Join(columns(row), "\t"))
	}
	return nil
}

func (c *CLI) listOthers(ctx context.Context) error {
	others, err := c.sessions.Others(ctx)
	if err != nil {
		return err
	}
	for _, pane := range others {
		status := cmp.Or(string(pane.Status), domain.StateIdle)
		c.say(strings.Join([]string{pane.ID, status, pane.Folder, oneline.Of(pane.Title), pane.SessionID}, "\t"))
	}
	return nil
}

func (c *CLI) sayJSON(value any) error {
	encoder := json.NewEncoder(c.stdout)
	encoder.SetEscapeHTML(false)
	return encoder.Encode(value)
}

func columns(row *domain.Row) []string {
	number, s := "-", row.Session
	if row.Number > 0 {
		number = strconv.Itoa(row.Number)
	}
	words := s.Title
	if s.Note != "" && s.Note != s.Title {
		words = strings.TrimPrefix(words+" · "+s.Note, " · ")
	}
	var urls []string
	for _, p := range s.Pulls {
		urls = append(urls, p.URL)
	}
	return []string{number, s.PaneID, row.State, string(s.Kind), s.Repo, words, s.SessionID, strings.Join(urls, " "),
		s.Opener}
}
