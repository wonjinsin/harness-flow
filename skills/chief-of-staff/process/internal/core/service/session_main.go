package service

import (
	"context"

	"cos/internal/core/domain"
	"cos/internal/core/port/in/command"
	"cos/internal/pkg/apperror"
)

// Main opens only for a person: a session that could start another main one would work past the user.
func (s *SessionService) Main(ctx context.Context, cmd command.MainCommand) error {
	if cmd.Caller == "" || !s.console.IsTyped(ctx) {
		return apperror.Fail("no_terminal", "type `cos main` yourself, in a herdr pane")
	}
	folder, err := s.checkouts.FindOwn(ctx)
	if err != nil {
		return err
	}
	// This process ends as it becomes Claude, so the pane is remembered before.
	err = s.sessionRepository.Update(ctx, func(ledger *domain.Ledger) error {
		ledger.BecomeMain(cmd.Caller)
		return nil
	})
	if err != nil {
		return err
	}
	return s.console.BecomeMain(ctx, folder, cmd.Options)
}
