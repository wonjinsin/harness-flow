package program_test

import (
	"context"
	"os"
	"testing"
	"time"

	"cos/internal/pkg/apperror"
	"cos/internal/pkg/program"
)

func TestOutput(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, code, text string
		args             []string
	}{
		{"a program that hangs is given up", "program_hung", "sleep gave no answer in 100ms", []string{"sleep", "5"}},
		{"a child that holds the output is given up", "program_hung", "sh gave no answer in 100ms",
			[]string{"sh", "-c", "sleep 5 & sleep 5"}},
		{"a missing program is named", "program_missing", "no-such-program is not installed", []string{"no-such-program"}},
		{"a failure says why", "program_failed", "sh: no luck",
			[]string{"sh", "-c", "echo >&2; echo ' no  luck' >&2; exit 3"}},
		{"a failure without a word tells its code", "program_failed", "sh: exit 3", []string{"sh", "-c", "exit 3"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			started := time.Now()
			_, err := program.Output(context.Background(), program.Call{Args: tc.args, Limit: 100 * time.Millisecond})
			if !apperror.Has(err, tc.code) || err.Error() != tc.text {
				t.Errorf("Output() = %v; want %s: %s", err, tc.code, tc.text)
			}
			if took := time.Since(started); took > 3*time.Second {
				t.Errorf("took %v", took)
			}
		})
	}
	t.Run("a program that is given up can clean up", func(t *testing.T) {
		mark := t.TempDir() + "/cleaned"
		script := "trap 'touch " + mark + "; exit' TERM; while :; do sleep 0.05; done"
		_, err := program.Output(context.Background(), program.Call{
			Args:  []string{"sh", "-c", script},
			Limit: 300 * time.Millisecond,
		})
		if _, missing := os.Stat(mark); missing != nil || !apperror.Has(err, "program_hung") {
			t.Errorf("Output() = %v; cleaned up: %v", err, missing == nil)
		}
	})
}
