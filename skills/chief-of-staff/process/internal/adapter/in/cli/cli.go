// Package cli turns the words typed after cos into calls of the inbound port, and the answers into lines.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	inport "cos/internal/core/port/in"
	"cos/internal/pkg/oneline"
)

const (
	exitDone   = 0
	exitFailed = 1
	exitUsage  = 2
)

// errUsage means that a command was typed wrong.
var errUsage = errors.New("usage")

// Dependencies is what the commands work with. Caller is the pane cos runs in, or empty outside herdr. IsMain says that
// the main session is in it.
type Dependencies struct {
	Sessions inport.SessionUseCase
	Caller   string
	IsMain   bool
	Stdout   io.Writer
	Stderr   io.Writer
}

type CLI struct {
	sessions inport.SessionUseCase
	caller   string
	isMain   bool
	stdout   io.Writer
	stderr   io.Writer
}

func New(d Dependencies) *CLI {
	return &CLI{sessions: d.Sessions, caller: d.Caller, isMain: d.IsMain, stdout: d.Stdout, stderr: d.Stderr}
}

type action struct {
	name  string
	usage string
	run   func(context.Context, []string) error
}

type actions []*action

func (c *CLI) actions() actions {
	return actions{
		{"main", `[claude options]`, c.main},
		{"ask", `<repo> <file> "<title>" [--model <model>] [--effort <effort>]`, c.ask},
		{"work", `<repo> <branch> <file> "<title>" [--model <model>] [--effort <effort>]`, c.work},
		{"review", `<repo> <pull request URL> ["<title>"] [--model <model>] [--effort <effort>]`, c.review},
		{"add", `<pane> ["<title>"]`, c.add},
		{"remove", `<number or pane>`, c.remove},
		{"close", `<number or pane>...`, c.close},
		{"reopen", `<pane>`, c.reopen},
		{"focus", `<number or pane> [--release]`, c.focus},
		{"status", `<design|build|pr|waiting|author|reply|merge|done> "<note>"`, c.status},
		{"pr", `<pull request URL>...`, c.pr},
		{"check", ``, c.check},
		{"clean", ``, c.clean},
		{"told", `<pane> <need id>...`, c.told},
		{"list", `[--json | --others]`, c.list},
	}
}

// Run runs one command and returns the exit code: 0 done, 1 did not work, 2 typed wrong.
func (c *CLI) Run(ctx context.Context, args []string) int {
	known := c.actions()
	if len(args) > 0 {
		if i := slices.IndexFunc(known, func(a *action) bool { return a.name == args[0] }); i >= 0 {
			known = known[i : i+1]
			err := known[0].run(ctx, args[1:])
			if err == nil {
				return exitDone
			}
			if !errors.Is(err, errUsage) {
				c.complain("cos: %s", oneline.Of(err.Error()))
				return exitFailed
			}
		}
	}
	for _, a := range known {
		c.complain("%s", strings.TrimSpace("usage: cos "+a.name+" "+a.usage))
	}
	return exitUsage
}

func (c *CLI) say(line string) { _, _ = fmt.Fprintln(c.stdout, line) }

func (c *CLI) complain(format string, args ...any) {
	_, _ = fmt.Fprintf(c.stderr, format+"\n", args...)
}
