package domain

import "time"

type Audit struct {
	UserID     int
	Action     string
	OccurredAt time.Time
}

func NewUserCreatedAudit(userID int, now time.Time) *Audit {
	return &Audit{UserID: userID, Action: "user.created", OccurredAt: now.UTC()}
}
