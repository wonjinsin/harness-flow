package service

import (
	"context"
	"fmt"
	"time"

	"example.com/architecture-handbook/internal/core/domain"
	inport "example.com/architecture-handbook/internal/core/port/in"
	"example.com/architecture-handbook/internal/core/port/in/command"
	outport "example.com/architecture-handbook/internal/core/port/out"
	"example.com/architecture-handbook/internal/pkg/apperror"
)

type UserService struct {
	userProvider    outport.UserProvider
	userRepository  outport.UserRepository
	auditRepository outport.AuditRepository
	transactor      outport.Transactor
}

var _ inport.UserUseCase = (*UserService)(nil)

func NewUserService(userProvider outport.UserProvider, userRepository outport.UserRepository,
	auditRepository outport.AuditRepository, transactor outport.Transactor) *UserService {
	return &UserService{userProvider: userProvider, userRepository: userRepository,
		auditRepository: auditRepository, transactor: transactor}
}

func (s *UserService) CreateUser(ctx context.Context,
	cmd command.CreateUserCommand) (*domain.User, error) {
	now := time.Now()
	user, err := domain.NewUser(0, cmd.Name, cmd.Email, now) // 0: the store assigns the ID
	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}
	var created *domain.User
	err = s.transactor.WithinTransaction(ctx, func(txCtx context.Context) error {
		var err error
		created, err = s.userRepository.Insert(txCtx, user)
		if err != nil {
			return err
		}
		return s.auditRepository.Insert(txCtx, domain.NewUserCreatedAudit(created.ID, now))
	})
	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}
	return created, nil // read only after the transaction returned no error
}

func (s *UserService) GetUser(ctx context.Context, id int) (*domain.User, error) {
	if id < 1 {
		return nil, apperror.Fail(apperror.Invalid, "invalid_user_id", "Invalid user ID")
	}
	user, err := s.userProvider.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	return user, nil
}

func (s *UserService) ListUsers(ctx context.Context,
	q inport.ListUsersQuery) (inport.UserPage, error) {
	q, err := q.Normalize()
	if err != nil {
		return inport.UserPage{}, fmt.Errorf("list users: %w", err)
	}
	users, err := s.userProvider.List(ctx, q.Offset, q.Limit+1)
	if err != nil {
		return inport.UserPage{}, fmt.Errorf("list users: %w", err)
	}
	return inport.NewUserPage(users, q), nil
}
