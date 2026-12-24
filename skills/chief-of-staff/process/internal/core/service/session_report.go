package service

import (
	"context"

	"cos/internal/core/domain"
	"cos/internal/core/port/in/command"
)

func (s *SessionService) Report(ctx context.Context, cmd command.ReportCommand) (domain.Kind, error) {
	return s.updateOwn(ctx, cmd.Caller, func(session *domain.Session) { session.Report(cmd.Phase, cmd.Note) })
}

func (s *SessionService) Own(ctx context.Context, cmd command.OwnCommand) (domain.Kind, error) {
	return s.updateOwn(ctx, cmd.Caller, func(session *domain.Session) { session.OwnPulls(cmd.URLs) })
}

// updateOwn changes the session in the pane of the caller, if cos opened one there, and returns its kind.
func (s *SessionService) updateOwn(ctx context.Context, caller string,
	change func(*domain.Session)) (domain.Kind, error) {
	var kind domain.Kind
	err := s.sessionRepository.Update(ctx, func(ledger *domain.Ledger) error {
		if session := ledger.Find(caller); session != nil {
			change(session)
			kind = session.Kind
		}
		return nil
	})
	return kind, err
}
