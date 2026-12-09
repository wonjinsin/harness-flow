package inport

import (
	"context"

	"example.com/architecture-handbook/internal/core/domain"
	"example.com/architecture-handbook/internal/core/port/in/command"
	"example.com/architecture-handbook/internal/pkg/apperror"
)

type ListUsersQuery struct {
	Offset int
	Limit  int
}

func (q ListUsersQuery) Normalize() (ListUsersQuery, error) {
	if q.Offset < 0 || q.Offset > 100000 || q.Limit < 0 || q.Limit > 100 {
		return ListUsersQuery{}, apperror.Fail(apperror.Invalid, "invalid_page", "Invalid page")
	}
	if q.Limit == 0 {
		q.Limit = 50
	}
	return q, nil
}

type UserPage struct {
	Users   domain.Users
	Offset  int
	Limit   int
	HasMore bool
}

func NewUserPage(users domain.Users, q ListUsersQuery) UserPage {
	more := len(users) > q.Limit
	if more {
		users = users[:q.Limit]
	}
	return UserPage{Users: users, Offset: q.Offset, Limit: q.Limit, HasMore: more}
}

type UserUseCase interface {
	CreateUser(context.Context, command.CreateUserCommand) (*domain.User, error)
	GetUser(context.Context, int) (*domain.User, error)
	ListUsers(context.Context, ListUsersQuery) (UserPage, error)
}
