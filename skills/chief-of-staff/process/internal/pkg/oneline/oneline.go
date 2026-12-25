// Package oneline makes a text fit one line.
package oneline

import "strings"

func Of(text string) string { return strings.Join(strings.Fields(text), " ") }
