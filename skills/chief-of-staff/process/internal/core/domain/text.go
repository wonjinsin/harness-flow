package domain

import "strings"

// OneLine makes a text fit a row of the board.
func OneLine(text string) string {
	return strings.Join(strings.Fields(text), " ")
}
