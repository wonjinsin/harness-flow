package logger_test

import (
	"strings"
	"testing"
	"time"

	"example.com/architecture-handbook/internal/pkg/logger"
)

func TestNewTransactionID(t *testing.T) {
	t.Parallel()
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	for _, tc := range []struct {
		name, prefix string
		now          time.Time
	}{
		{name: "zero-padded milliseconds in +09:00", prefix: "20261116201353004",
			now: time.Date(2026, 11, 16, 11, 13, 53, 4_000_000, time.UTC)},
		{name: "a UTC evening that is already the new year", prefix: "20270101000000000",
			now: time.Date(2026, 12, 31, 15, 0, 0, 0, time.UTC)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			id, err := logger.NewTransactionID(tc.now)
			if err != nil || len(id) != 22 || !strings.HasPrefix(id, tc.prefix) ||
				strings.Trim(id[17:], alphabet) != "" {
				t.Fatalf("NewTransactionID() = %q, %v; want %s and 5 letters or digits", id, err, tc.prefix)
			}
		})
	}
}
