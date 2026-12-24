package domain

import "strings"

// Launch is how to start Claude in a pane.
type Launch struct {
	PaneID    string
	Name      string
	Folder    string
	RulesPath string
	Choice    Choice
}

// Launch returns how to start the session.
func (s *Session) Launch(rulesPath string, choice Choice) Launch {
	return Launch{
		PaneID:    s.PaneID,
		Name:      strings.ReplaceAll(strings.ToLower(string(s.Kind)+"-"+s.PaneID), ":", "-"),
		Folder:    s.Folder,
		RulesPath: rulesPath,
		Choice:    s.Choose(choice),
	}
}
