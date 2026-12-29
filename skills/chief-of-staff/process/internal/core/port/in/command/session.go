// Package command holds what a caller asks cos to change.
package command

import "cos/internal/core/domain"

// MainCommand starts the main session. Options are passed on to Claude.
type MainCommand struct {
	Caller  string
	Options []string
}

// AskCommand opens a session for a request. Caller is the pane cos runs in, or empty outside herdr.
type AskCommand struct {
	Caller  string
	Repo    string
	Title   string
	Request string
	Choice  domain.Choice
}

// WorkCommand opens a session with a worktree of its own for the branch, or goes on with the one that had it.
type WorkCommand struct {
	Caller  string
	Repo    string
	Branch  string
	Title   string
	Request string
	Choice  domain.Choice
}

// ReviewCommand opens a session that reviews a pull request, or goes on with the one that did.
type ReviewCommand struct {
	Caller string
	Repo   string
	URL    string
	Title  string
	Choice domain.Choice
}

// AddCommand puts the session that the user opened in a pane on the board. Without a title it keeps its own.
type AddCommand struct {
	PaneID string
	Title  string
}

// RemoveCommand takes an added session off the board. The target is a number of the board or a pane.
type RemoveCommand struct {
	Caller string
	Target string
}

// CloseCommand closes sessions. A target is a number of the board or a pane.
type CloseCommand struct {
	Caller  string
	Targets []string
}

// ReopenCommand resumes a closed session, named by the pane it had.
type ReopenCommand struct {
	Caller string
	PaneID string
}

// FocusCommand moves the keyboard to a session. Released, the pane of the caller first lets go of what holds it.
type FocusCommand struct {
	Caller     string
	Target     string
	IsReleased bool
}

// ReportCommand is what the session in the pane of the caller says about itself.
type ReportCommand struct {
	Caller string
	Phase  domain.Phase
	Note   string
}

// OwnCommand names the pull requests that the session in the pane of the caller works on.
type OwnCommand struct {
	Caller string
	URLs   []string
}

// ToldCommand names what the session in the pane was told, by the IDs that Check gave.
type ToldCommand struct {
	PaneID  string
	NeedIDs []string
}
