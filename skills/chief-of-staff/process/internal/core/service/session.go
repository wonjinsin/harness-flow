// Package service puts the steps of each command of cos in order.
package service

import (
	inport "cos/internal/core/port/in"
	outport "cos/internal/core/port/out"
)

// SessionDependencies is what SessionService works with.
type SessionDependencies struct {
	SessionProvider   outport.SessionProvider
	SessionRepository outport.SessionRepository
	Terminal          outport.Terminal
	RuleProvider      outport.RuleProvider
	Checkouts         outport.Checkouts
}

type SessionService struct {
	sessionProvider   outport.SessionProvider
	sessionRepository outport.SessionRepository
	terminal          outport.Terminal
	ruleProvider      outport.RuleProvider
	checkouts         outport.Checkouts
}

var _ inport.SessionUseCase = (*SessionService)(nil)

func NewSessionService(d SessionDependencies) *SessionService {
	return &SessionService{
		sessionProvider:   d.SessionProvider,
		sessionRepository: d.SessionRepository,
		terminal:          d.Terminal,
		ruleProvider:      d.RuleProvider,
		checkouts:         d.Checkouts,
	}
}
