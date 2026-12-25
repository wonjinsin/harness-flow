// Package filelock lets one process at a time work on what a file or a folder stands for.
package filelock

import (
	"context"
	"errors"
	"os"
	"syscall"
	"time"

	"cos/internal/pkg/apperror"
)

const pause = 5 * time.Millisecond

// Wait returns once no other process holds the lock. It is let go when the file is closed or the process ends.
func Wait(ctx context.Context, file *os.File) error {
	for {
		err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			return nil
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) && !errors.Is(err, syscall.EINTR) || ctx.Err() != nil {
			return apperror.Wrap(err, "not_locked", "cannot lock %s", file.Name())
		}
		time.Sleep(pause)
	}
}
