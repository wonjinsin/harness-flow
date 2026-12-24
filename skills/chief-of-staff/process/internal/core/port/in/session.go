// Package inport holds what callers can ask of cos.
package inport

import (
	"context"

	"cos/internal/core/domain"
	"cos/internal/core/port/in/command"
)

// Opened hears about the pane of a session before Claude starts in it, which can take a minute. Resumed is the pane
// of the closed session that goes on there, or empty.
type Opened func(paneID, resumed string)

// Closed hears about each pane as it closes.
type Closed func(paneID string)

type SessionUseCase interface {
	Ask(ctx context.Context, cmd command.AskCommand, opened Opened) error
	Work(ctx context.Context, cmd command.WorkCommand, opened Opened) error
	Close(ctx context.Context, cmd command.CloseCommand, closed Closed) error
	Reopen(ctx context.Context, cmd command.ReopenCommand, opened Opened) error
	Focus(ctx context.Context, cmd command.FocusCommand) error
	// Report returns the kind of the session that reported, or "" in a pane that cos did not open.
	Report(ctx context.Context, cmd command.ReportCommand) (domain.Kind, error)
	Check(ctx context.Context) error
	List(ctx context.Context, caller string) (domain.Rows, error)
}
