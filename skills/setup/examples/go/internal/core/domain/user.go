package domain

import (
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"example.com/architecture-handbook/internal/pkg/apperror"
)

type User struct {
	ID        int
	Name      string
	Email     string
	CreatedAt time.Time
}

// NewUser admits a new user under today's rules. A name holds no NUL, where SQLite's length()
// stops, and an email has at most 254 bytes.
func NewUser(id int, name, email string, now time.Time) (*User, error) {
	name = strings.TrimSpace(name)
	email = strings.ToLower(strings.TrimSpace(email))
	if id < 0 || name == "" || utf8.RuneCountInString(name) > 100 || !utf8.ValidString(name) ||
		strings.ContainsRune(name, '\x00') || now.IsZero() {
		return nil, apperror.Fail(apperror.Invalid, "invalid_user", "Invalid user")
	}
	address, err := mail.ParseAddress(email)
	if err != nil || address.Name != "" || address.Address != email || len(email) > 254 {
		return nil, apperror.Fail(apperror.Invalid, "invalid_user", "Invalid user")
	}
	return &User{ID: id, Name: name, Email: email, CreatedAt: now.UTC()}, nil
}

type Users []*User
