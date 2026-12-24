package service

import (
	"context"

	"cos/internal/core/domain"
	"cos/internal/core/port/in/command"
)

func (s *SessionService) Report(ctx context.Context, cmd command.ReportCommand) (domain.Kind, error) {
	var kind domain.Kind
	err := s.sessionRepository.Update(ctx, func(ledger *domain.Ledger) error {
		if session := ledger.Find(cmd.Caller); session != nil {
			session.Report(cmd.Phase, cmd.Note)
			kind = session.Kind
		}
		return nil
	})
	return kind, err
}
