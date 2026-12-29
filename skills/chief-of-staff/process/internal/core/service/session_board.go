package service

import (
	"context"
	"time"

	"cos/internal/core/domain"
)

func (s *SessionService) List(ctx context.Context, caller string, isMain bool) (domain.Rows, error) {
	screen, err := s.terminal.Screen(ctx)
	if err != nil {
		return nil, err
	}
	var rows domain.Rows
	err = s.sessionRepository.Update(ctx, func(ledger *domain.Ledger) error {
		if isMain {
			ledger.MainPane = caller
		}
		rows = ledger.Observe(screen.Panes, ledger.Seats(screen, caller), time.Now())
		return nil
	})
	return rows, err
}
