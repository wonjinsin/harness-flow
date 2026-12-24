package service

import (
	"context"
	"time"

	"cos/internal/core/domain"
	inport "cos/internal/core/port/in"
	"cos/internal/core/port/in/command"
)

func (s *SessionService) Review(ctx context.Context, cmd command.ReviewCommand, opened inport.Opened) error {
	folder, err := s.checkouts.Find(ctx, cmd.Repo)
	if err != nil {
		return err
	}
	return s.open(ctx, opening{
		caller: cmd.Caller,
		choose: func(ledger *domain.Ledger, panes domain.Panes) (*domain.Session, error) {
			now := time.Now()
			session, err := ledger.ReviewOf(cmd.URL, panes, now)
			if session == nil && err == nil {
				session = domain.NewReview(cmd.Repo, cmd.Title, cmd.URL, now)
				session.Folder = folder
			}
			return session, err
		},
		choice:  cmd.Choice,
		request: "Review this pull request: " + cmd.URL,
	}, opened)
}
