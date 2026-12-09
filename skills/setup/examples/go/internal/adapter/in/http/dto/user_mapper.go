package dto

import (
	"example.com/architecture-handbook/internal/core/domain"
	inport "example.com/architecture-handbook/internal/core/port/in"
	"example.com/architecture-handbook/internal/core/port/in/command"
)

func (r CreateUserRequest) ToCommand() command.CreateUserCommand {
	return command.CreateUserCommand{Name: r.Name, Email: r.Email}
}

func ToUserResponse(u *domain.User) *UserResponse {
	return &UserResponse{ID: u.ID, Name: u.Name, Email: u.Email, CreatedAt: u.CreatedAt}
}

func ToUserListResponse(page inport.UserPage) UserListResponse {
	users := make(UserResponses, len(page.Users))
	for i, u := range page.Users {
		users[i] = ToUserResponse(u)
	}
	return UserListResponse{
		Users: users, Offset: page.Offset, Limit: page.Limit, HasMore: page.HasMore,
	}
}
