package outport

import "context"

// Console is the terminal that cos was typed in.
type Console interface {
	// IsTyped reports whether a person can type there. A Claude session that runs cos has no terminal.
	IsTyped(context.Context) bool
	// BecomeMain turns this process into the Claude of the main session. It returns only when that fails.
	BecomeMain(ctx context.Context, folder string, options []string) error
}
