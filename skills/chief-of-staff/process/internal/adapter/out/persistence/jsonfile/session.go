// Package jsonfile remembers the sessions in one JSON file that one process changes at a time.
package jsonfile

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"cos/internal/core/domain"
	outport "cos/internal/core/port/out"
	"cos/internal/pkg/apperror"
	"cos/internal/pkg/wholefile"
)

const lockPause = 5 * time.Millisecond

type SessionProvider struct {
	path string
}

var _ outport.SessionProvider = (*SessionProvider)(nil)

func NewSessionProvider(path string) *SessionProvider { return &SessionProvider{path: path} }

func (p *SessionProvider) Load(context.Context) (*domain.Ledger, error) {
	ledger, _, err := read(p.path)
	return ledger, err
}

type SessionRepository struct {
	path string
}

var _ outport.SessionRepository = (*SessionRepository)(nil)

func NewSessionRepository(path string) *SessionRepository { return &SessionRepository{path: path} }

func (r *SessionRepository) Update(ctx context.Context, change func(*domain.Ledger) error) error {
	unlock, err := lock(ctx, r.path+".lock")
	if err != nil {
		return err
	}
	defer unlock()
	ledger, before, err := read(r.path)
	if err != nil {
		return err
	}
	if err := change(ledger); err != nil {
		return err
	}
	after, err := encode(ledger)
	if err != nil {
		return apperror.Wrap(err, "ledger_not_encoded", "cannot write %s", r.path)
	}
	if bytes.Equal(after, before) || before == nil && len(ledger.Sessions) == 0 {
		return nil
	}
	return wholefile.Replace(r.path, string(after))
}

// read returns the ledger with the text it came from; the text is nil when there is no file.
func read(path string) (*domain.Ledger, []byte, error) {
	text, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return &domain.Ledger{}, nil, nil
	}
	if err != nil {
		return nil, nil, apperror.Wrap(err, "ledger_not_read", "cannot read %s", path)
	}
	ledger, err := decode(text)
	if err != nil {
		return nil, nil, apperror.Fail("ledger_broken", "%s is not valid JSON, move it away to start over", path)
	}
	return ledger, text, nil
}

// lock waits until no other process holds the file. The system lets go of it when the process ends.
func lock(ctx context.Context, path string) (func(), error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, apperror.Wrap(err, "ledger_not_locked", "cannot lock %s", path)
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, apperror.Wrap(err, "ledger_not_locked", "cannot lock %s", path)
	}
	for {
		err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			return func() { _ = file.Close() }, nil
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) && !errors.Is(err, syscall.EINTR) || ctx.Err() != nil {
			_ = file.Close()
			return nil, apperror.Wrap(err, "ledger_not_locked", "cannot lock %s", path)
		}
		time.Sleep(lockPause)
	}
}
