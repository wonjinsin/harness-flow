// Command cos opens Claude sessions in herdr panes and keeps track of them.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"cos/internal/adapter/in/cli"
	"cos/internal/adapter/out/checkout/git"
	"cos/internal/adapter/out/console/claude"
	"cos/internal/adapter/out/persistence/jsonfile"
	"cos/internal/adapter/out/pulls/github"
	"cos/internal/adapter/out/rules/textfile"
	"cos/internal/adapter/out/terminal/herdr"
	"cos/internal/config"
	"cos/internal/core/service"
)

func main() {
	os.Exit(run())
}

func run() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "cos: %s\n", err)
		return 1
	}
	ledgerPath := filepath.Join(cfg.StateFolder, "ledger.json")
	sessions := service.NewSessionService(service.SessionDependencies{
		SessionProvider:   jsonfile.NewSessionProvider(ledgerPath),
		SessionRepository: jsonfile.NewSessionRepository(ledgerPath),
		Terminal:          herdr.NewTerminal(cfg.HerdrSocket),
		RuleProvider:      textfile.NewRuleProvider(cfg.StateFolder),
		Checkouts:         git.NewCheckouts(cfg.ReposRoot, cfg.SkillFolder),
		PullProvider:      github.NewPullProvider(),
		Console:           claude.NewConsole(cfg.SkillFolder),
	})
	return cli.New(cli.Dependencies{
		Sessions: sessions,
		Caller:   cfg.Caller,
		IsMain:   cfg.IsMain,
		Stdout:   os.Stdout,
		Stderr:   os.Stderr,
	}).Run(ctx, os.Args[1:])
}
