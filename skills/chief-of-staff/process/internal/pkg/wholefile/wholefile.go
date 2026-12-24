// Package wholefile replaces a file as a whole, so that a reader never sees half of it.
package wholefile

import (
	"os"
	"path/filepath"

	"cos/internal/pkg/apperror"
)

func Replace(path, text string) error {
	if err := replace(path, text); err != nil {
		return apperror.Wrap(err, "file_not_written", "cannot write %s", path)
	}
	return nil
}

func replace(path, text string) error {
	folder := filepath.Dir(path)
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return err
	}
	file, err := os.CreateTemp(folder, filepath.Base(path)+".*")
	if err != nil {
		return err
	}
	_, err = file.WriteString(text)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(file.Name(), path)
	}
	if err != nil {
		_ = os.Remove(file.Name())
	}
	return err
}
