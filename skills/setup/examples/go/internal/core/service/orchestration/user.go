package orchestration

import (
	"context"
	"fmt"
	"time"

	"example.com/architecture-handbook/internal/core/domain"
	inport "example.com/architecture-handbook/internal/core/port/in"
	"example.com/architecture-handbook/internal/core/port/in/command"
	outport "example.com/architecture-handbook/internal/core/port/out"
)

type UserOrchestrator struct {
	userProvider    outport.UserProvider
	userRepository  outport.UserRepository
	auditRepository outport.AuditRepository
	transactor      outport.Transactor
}

var _ inport.UserUseCase = (*UserOrchestrator)(nil)

func NewUserOrchestrator(userProvider outport.UserProvider, userRepository outport.UserRepository, auditRepository outport.AuditRepository, transactor outport.Transactor) *UserOrchestrator {
	return &UserOrchestrator{
		userProvider:    userProvider,
		userRepository:  userRepository,
		auditRepository: auditRepository,
		transactor:      transactor,
	}
}

func (s *UserOrchestrator) CreateUser(ctx context.Context, input command.CreateUserCommand) (*domain.User, error) {
	user, err := domain.NewUser(input.Name, input.Email, time.Now())
	if err != nil {
		return nil, err
	}
	var created *domain.User
	err = s.transactor.WithinTransaction(ctx, func(txCtx context.Context) error {
		var err error
		created, err = s.userRepository.Insert(txCtx, user)
		if err != nil {
			return err
		}
		return s.auditRepository.RecordUserCreated(txCtx, created)
	})
	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}
	return created, nil
}

func (s *UserOrchestrator) GetUser(ctx context.Context, id int) (*domain.User, error) {
	if id < 1 {
		return nil, fmt.Errorf("%w: user ID must be positive", domain.ErrInvalidInput)
	}
	user, err := s.userProvider.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	return user, nil
}
