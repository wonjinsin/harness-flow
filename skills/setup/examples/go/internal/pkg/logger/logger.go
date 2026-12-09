package logger

import (
	"context"
	"crypto/rand"
	"time"
)

var location = time.FixedZone("KST", 9*60*60)

type transactionIDKey struct{}
type errorKey struct{}

func NewTransactionID(now time.Time) (string, error) {
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	stamp := now.In(location).Format("20060102150405.000")
	id := []byte(stamp[:14] + stamp[15:])
	var b [1]byte
	for len(id) < 22 {
		if _, err := rand.Read(b[:]); err != nil {
			return "", err
		}
		if b[0] < 248 { // 248 = 4 * 62 keeps every character equally likely
			id = append(id, alphabet[b[0]%62])
		}
	}
	return string(id), nil
}

func WithTransactionID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, transactionIDKey{}, id)
}

func TransactionID(ctx context.Context) string {
	id, _ := ctx.Value(transactionIDKey{}).(string)
	return id
}

// WithErrorSlot returns ctx with a slot for SetError and a function that reads the slot.
func WithErrorSlot(ctx context.Context) (context.Context, func() error) {
	slot := new(error)
	return context.WithValue(ctx, errorKey{}, slot), func() error { return *slot }
}

// SetError hands err to the logging middleware; without a slot it does nothing.
func SetError(ctx context.Context, err error) {
	if slot, ok := ctx.Value(errorKey{}).(*error); ok {
		*slot = err
	}
}
