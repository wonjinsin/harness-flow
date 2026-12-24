package cli

import (
	"slices"
	"strings"

	"cos/internal/core/domain"
	"cos/internal/pkg/apperror"
)

var (
	models  = []string{"sonnet", "opus", "haiku", "fable"}
	efforts = []string{"low", "medium", "high", "xhigh", "max"}
)

// splitChoice takes the options off the end. Anywhere else they are words: a title may look like an option.
// The first keep arguments are never options.
func splitChoice(args []string, keep int) ([]string, domain.Choice, error) {
	var choice domain.Choice
	for len(args) >= keep+2 {
		name, value := args[len(args)-2], args[len(args)-1]
		allowed, target := models, &choice.Model
		if name == "--effort" {
			allowed, target = efforts, &choice.Effort
		} else if name != "--model" {
			break
		}
		if !slices.Contains(allowed, value) {
			return nil, choice, apperror.Fail("unknown_choice", "%s takes one of %s", name, strings.Join(allowed, ", "))
		}
		*target = value
		args = args[:len(args)-2]
	}
	return args, choice, nil
}
