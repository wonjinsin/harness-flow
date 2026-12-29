package outport

import (
	"context"

	"cos/internal/core/domain"
)

// ShellBusy is the code of a start that gave up because the shell of the pane never became free.
const ShellBusy = "shell_busy"

// Terminal is the program that holds the tabs, the panes, and the Claude sessions in them.
type Terminal interface {
	Screen(context.Context) (*domain.Screen, error)
	// Split and NewTab return the ID of the new pane and leave the keyboard where it is.
	Split(ctx context.Context, slot domain.Slot) (string, error)
	NewTab(ctx context.Context, workspaceID, label string) (string, error)
	ClosePane(ctx context.Context, paneID string) error
	Start(ctx context.Context, launch domain.Launch) error
	Prompt(ctx context.Context, paneID, text string) error
	Focus(ctx context.Context, paneID string) error
	PressEscape(ctx context.Context, paneID string) error
}

// RuleProvider holds the rules each kind of session is started with.
type RuleProvider interface {
	// Path returns a file with the rules: they are too long to type into a shell.
	Path(ctx context.Context, kind domain.Kind) (string, error)
	// Text returns the rules themselves, for a session that runs already.
	Text(ctx context.Context, kind domain.Kind) (string, error)
}
