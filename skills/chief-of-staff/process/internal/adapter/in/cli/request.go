package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"unicode/utf8"

	"cos/internal/pkg/apperror"
)

// The text goes to herdr as an argument, which macOS caps at 1 MiB including the environment.
const maxRequest = 256 << 10

// scratchpads is where Claude Code gives its sessions a folder for files of their own.
func scratchpads() string { return fmt.Sprintf("/private/tmp/claude-%d/", os.Getuid()) }

// readRequest reads the request for a new session. cos may run without asking the user, so it passes on only
// what a Claude session wrote to its scratchpad.
func readRequest(path, root string) (string, error) {
	file, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if errors.Is(err, syscall.ELOOP) {
		return "", apperror.Fail("request_refused", "refused: %s is a symlink", path)
	}
	if err != nil {
		return "", apperror.Wrap(errors.Unwrap(err), "request_not_read", "%s", path)
	}
	defer func() { _ = file.Close() }()
	real, err := checkPlace(file, root)
	if err != nil {
		return "", err
	}
	data, err := io.ReadAll(io.LimitReader(file, maxRequest+1))
	if err != nil {
		return "", apperror.Wrap(err, "request_not_read", "%s", real)
	}
	text := strings.TrimRight(string(data), "\n")
	switch {
	case len(data) > maxRequest:
		return "", apperror.Fail("request_refused", "refused: %s has more than %d bytes", real, maxRequest)
	case !utf8.ValidString(text):
		return "", apperror.Fail("request_refused", "refused: %s is not UTF-8", real)
	case text == "" || strings.Contains(text, "\x00"):
		return "", apperror.Fail("request_refused", "refused: %s is empty or contains NUL", real)
	}
	return text, nil
}

var pullLink = regexp.MustCompile(`\Ahttps://github\.com/[\w.-]+/[\w.-]+/pull/\d+\z`)

func checkPull(link string) error {
	if !pullLink.MatchString(link) {
		return apperror.Fail("no_pull_link", "%s is not a link to a pull request", link)
	}
	return nil
}

// checkPlace returns the real path of the open file when it is a plain file in a scratchpad.
func checkPlace(file *os.File, root string) (string, error) {
	real, err := filepath.EvalSymlinks(file.Name())
	if err == nil {
		real, err = filepath.Abs(real)
	}
	if err != nil {
		return "", apperror.Wrap(err, "request_not_read", "%s", file.Name())
	}
	opened, err := file.Stat()
	if err != nil {
		return "", apperror.Wrap(err, "request_not_read", "%s", real)
	}
	if !opened.Mode().IsRegular() {
		return "", apperror.Fail("request_refused", "refused: %s is not a regular file", real)
	}
	// A symlinked folder cannot smuggle in another file: what was opened has to be what is at the real path.
	named, err := os.Lstat(real)
	inside, isUnderRoot := strings.CutPrefix(real, root)
	if err != nil || !os.SameFile(opened, named) || !isUnderRoot || !strings.Contains("/"+inside, "/scratchpad/") {
		return "", apperror.Fail("request_refused", "refused: %s is not in a scratchpad under %s", real, root)
	}
	return real, nil
}
