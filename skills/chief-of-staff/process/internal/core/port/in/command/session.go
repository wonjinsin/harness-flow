// Package command holds what a caller asks cos to change.
package command

import "cos/internal/core/domain"

// AskCommand opens a session for a request. Caller is the pane cos runs in, or empty outside herdr.
type AskCommand struct {
	Caller  string
	Repo    string
	Title   string
	Request string
	Choice  domain.Choice
}

// ReportCommand is what the session in the pane of the caller says about itself.
type ReportCommand struct {
	Caller string
	Phase  domain.Phase
	Note   string
}
