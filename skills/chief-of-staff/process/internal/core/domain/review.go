package domain

import (
	"cmp"
	"path"
	"time"

	"cos/internal/pkg/apperror"
)

// NewReview makes a session that reviews one pull request. Without a title it is named after the pull request.
func NewReview(repo, title, url string, now time.Time) *Session {
	s := NewSession(Review, repo, title, now)
	s.Title = cmp.Or(s.Title, repo+" #"+path.Base(url))
	s.Pulls = Pulls{{URL: url, State: Unread}}
	return s
}

// ReviewOf returns the closed session that goes on with the review; nil means that a new one starts.
func (l *Ledger) ReviewOf(url string, panes Panes, now time.Time) (*Session, error) {
	open, closed := l.last(panes, now, func(s *Session) bool { return s.Kind == Review && s.Pulls.Find(url) != nil })
	if open != nil {
		return nil, apperror.Fail("already_reviews", "%s already reviews %s", open.PaneID, url)
	}
	return closed, nil
}
