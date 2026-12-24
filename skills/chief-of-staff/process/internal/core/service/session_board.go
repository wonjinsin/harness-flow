package service

import (
	"context"
	"maps"
	"time"

	"cos/internal/core/domain"
)

func (s *SessionService) List(ctx context.Context, caller string) (domain.Rows, error) {
	ledger, err := s.sessionProvider.Load(ctx)
	if err != nil {
		return nil, err
	}
	panes, err := s.terminal.Panes(ctx)
	if err != nil {
		return nil, err
	}
	seats, err := s.seats(ctx, ledger, panes, caller)
	if err != nil {
		return nil, err
	}
	var rows domain.Rows
	err = s.sessionRepository.Update(ctx, func(ledger *domain.Ledger) error {
		rows = ledger.Observe(panes, seats, time.Now())
		return nil
	})
	return rows, err
}

// seats asks the terminal where the open sessions are.
func (s *SessionService) seats(ctx context.Context, ledger *domain.Ledger, panes domain.Panes,
	caller string) (domain.Seats, error) {
	seats := domain.Seats{}
	home := ledger.Home(panes, caller)
	tabs := map[string]domain.Tabs{}
	rects := map[string]domain.Rect{}
	for _, pane := range ledger.Open(panes) {
		if _, isKnown := tabs[pane.WorkspaceID]; !isKnown {
			found, err := s.terminal.Tabs(ctx, pane.WorkspaceID)
			if err != nil {
				return nil, err
			}
			tabs[pane.WorkspaceID] = found
		}
		if _, isKnown := rects[pane.ID]; !isKnown {
			layout, err := s.terminal.Layout(ctx, pane.ID)
			if err != nil {
				return nil, err
			}
			maps.Copy(rects, layout.Rects)
		}
		if tab := tabs[pane.WorkspaceID].Find(pane.TabID); tab != nil {
			seats[pane.ID] = domain.NewSeat(pane, home, tab.Number, rects[pane.ID])
		}
	}
	return seats, nil
}
