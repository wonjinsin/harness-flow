// Package program runs other programs, always from a list of arguments and never for longer than a limit.
package program

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"cos/internal/pkg/apperror"
	"cos/internal/pkg/oneline"
)

// endLimit is how long a program that is given up may take to end, and a child of it to let go of its output.
const endLimit = time.Second

type Call struct {
	Args  []string
	Limit time.Duration
	// Env is added to the environment of cos.
	Env []string
}

type Result struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

// Output returns what the program printed. An exit code other than 0 is a failure.
func Output(ctx context.Context, call Call) (string, error) {
	result, err := Run(ctx, call)
	if err != nil {
		return "", err
	}
	if result.ExitCode != 0 {
		return "", Failure(call, result)
	}
	return result.Stdout, nil
}

// Run returns how the program ended, whatever its exit code. It fails when the program did not run to its end.
func Run(ctx context.Context, call Call) (Result, error) {
	ctx, cancel := context.WithTimeout(ctx, call.Limit)
	defer cancel()
	name := filepath.Base(call.Args[0])
	cmd := exec.CommandContext(ctx, call.Args[0], call.Args[1:]...)
	cmd.Env = append(os.Environ(), call.Env...)
	// A program that is asked to end can clean up, as git does. One that does not listen is killed after the delay.
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	cmd.WaitDelay = endLimit
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	var exit *exec.ExitError
	switch {
	case errors.Is(err, exec.ErrNotFound):
		return Result{}, apperror.Fail("program_missing", "%s is not installed", name)
	case ctx.Err() != nil:
		return Result{}, apperror.Fail("program_hung", "%s gave no answer in %v", name, call.Limit)
	case err != nil && !errors.As(err, &exit):
		return Result{}, apperror.Wrap(err, "program_not_run", "%s", name)
	}
	return Result{Stdout: stdout.String(), Stderr: stderr.String(), ExitCode: cmd.ProcessState.ExitCode()}, nil
}

// Failure names the program and the first thing it said about why it failed.
func Failure(call Call, result Result) error {
	name := filepath.Base(call.Args[0])
	for line := range strings.Lines(result.Stderr) {
		if why := oneline.Of(line); why != "" {
			return apperror.Fail("program_failed", "%s: %s", name, why)
		}
	}
	return apperror.Fail("program_failed", "%s: exit %d", name, result.ExitCode)
}
