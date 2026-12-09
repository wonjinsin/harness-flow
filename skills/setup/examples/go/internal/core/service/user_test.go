package service_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"example.com/architecture-handbook/internal/core/domain"
	"example.com/architecture-handbook/internal/core/port/in/command"
	"example.com/architecture-handbook/internal/core/service"
	"example.com/architecture-handbook/internal/pkg/apperror"
)

type userStore struct {
	users domain.Users
	err   error
}

func (s *userStore) Insert(_ context.Context, user *domain.User) (*domain.User, error) {
	if s.err != nil {
		return nil, s.err
	}
	stored := *user
	stored.ID = len(s.users) + 1
	s.users = append(s.users, &stored)
	return &stored, nil
}

type auditStore struct {
	audits []*domain.Audit
}

func (s *auditStore) Insert(_ context.Context, audit *domain.Audit) error {
	s.audits = append(s.audits, audit)
	return nil
}

type inlineTransactor struct{}

func (inlineTransactor) WithinTransaction(ctx context.Context, fn func(txCtx context.Context) error) error {
	return fn(ctx)
}

func TestUserService_CreateUser(t *testing.T) {
	t.Parallel()
	newService := func(users *userStore, audits *auditStore) *service.UserService {
		return service.NewUserService(nil, users, audits, inlineTransactor{})
	}
	t.Run("stores the user and its audit with one clock reading", func(t *testing.T) {
		users, audits := &userStore{}, &auditStore{}
		created, err := newService(users, audits).CreateUser(context.Background(),
			command.CreateUserCommand{Name: "Alice", Email: "alice@example.com"})
		if err != nil {
			t.Fatal(err)
		}
		if created.ID != 1 || len(users.users) != 1 || len(audits.audits) != 1 {
			t.Fatalf("created %+v with %d users and %d audits", created, len(users.users), len(audits.audits))
		}
		audit := audits.audits[0]
		if audit.UserID != created.ID || audit.Action != "user.created" || !created.CreatedAt.Equal(audit.OccurredAt) {
			t.Fatalf("audit = %+v for user %+v", audit, created)
		}
	})
	for _, tc := range []struct {
		name, code string
		storeErr   error
	}{
		{name: "rejects invalid input before any write", code: "invalid_user"},
		{name: "keeps a store error's code past the wrap", code: "email_conflict",
			storeErr: apperror.Fail(apperror.Conflict, "email_conflict", "Email already exists")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			users, audits := &userStore{err: tc.storeErr}, &auditStore{}
			name := ""
			if tc.storeErr != nil {
				name = "Alice"
			}
			created, err := newService(users, audits).CreateUser(context.Background(),
				command.CreateUserCommand{Name: name, Email: "alice@example.com"})
			var appErr *apperror.Error
			if created != nil || !errors.As(err, &appErr) || appErr.Code != tc.code ||
				!strings.HasPrefix(err.Error(), "create user: ") {
				t.Fatalf("CreateUser() = %v, %v; want nil and %s", created, err, tc.code)
			}
			if len(users.users) != 0 || len(audits.audits) != 0 {
				t.Fatalf("wrote %d users and %d audits after a rejection", len(users.users), len(audits.audits))
			}
		})
	}
}
