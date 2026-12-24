package service

import (
	"context"
	"time"
)

func (s *SessionService) Check(ctx context.Context) error {
	ledger, err := s.sessionProvider.Load(ctx)
	if err != nil {
		return err
	}
	panes, err := s.terminal.Panes(ctx)
	if err != nil {
		return err
	}
	for _, session := range ledger.StaleWork(panes, time.Now()) {
		if err := s.cleanWorktree(ctx, session, panes); err != nil {
			return err
		}
	}
	return nil
}
