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
	// Main turns the terminal of the caller into the main session. It returns only when that fails.
	Main(ctx context.Context, cmd command.MainCommand) error
	Ask(ctx context.Context, cmd command.AskCommand, opened Opened) error
	Work(ctx context.Context, cmd command.WorkCommand, opened Opened) error
	Review(ctx context.Context, cmd command.ReviewCommand, opened Opened) error
	// Add puts a session that cos did not open on the board, and Remove takes it off. Neither touches its pane.
	Add(ctx context.Context, cmd command.AddCommand) error
	Remove(ctx context.Context, cmd command.RemoveCommand) error
	Close(ctx context.Context, cmd command.CloseCommand, closed Closed) error
	Reopen(ctx context.Context, cmd command.ReopenCommand, opened Opened) error
	Focus(ctx context.Context, cmd command.FocusCommand) error
	// Report returns the kind of the session that reported, or "" in a pane that cos did not open.
	Report(ctx context.Context, cmd command.ReportCommand) (domain.Kind, error)
	// Own makes pull requests the work of the session in the pane of the caller, and returns its kind like Report.
	Own(ctx context.Context, cmd command.OwnCommand) (domain.Kind, error)
	// Told remembers what a session was told, so that it is no news any more.
	Told(ctx context.Context, cmd command.ToldCommand) error
	// Clean removes the worktrees of sessions that closed long ago, and fails with those it could not remove.
	Clean(ctx context.Context) error
	// Check asks GitHub about the pull requests of the sessions. It returns what open sessions have not heard yet, and
	// the closed ones that got a comment.
	Check(ctx context.Context) (news, late domain.NewsList, err error)
	// List returns the board. IsMain says that the caller is the main session, which is remembered.
	List(ctx context.Context, caller string, isMain bool) (domain.Rows, error)
	// Others returns the panes of the sessions that can be added.
	Others(ctx context.Context) (domain.Panes, error)
}
