// Package claude starts the main session in the terminal cos was typed in.
package claude

import (
	"context"
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	outport "cos/internal/core/port/out"
	"cos/internal/pkg/apperror"
)

// fullscreen is the layout of Claude Code that has room for the board beside the conversation.
const fullscreen = "CLAUDE_CODE_NO_FLICKER"

// mainRules tells the main session what it is. It has a place for the path of the skill.
//
//go:embed text/main.md
var mainRules string

type Console struct {
	skillFolder string
}

var _ outport.Console = (*Console)(nil)

// NewConsole takes the folder of the chief-of-staff skill, which also holds the mod with the board.
func NewConsole(skillFolder string) *Console { return &Console{skillFolder: skillFolder} }

func (c *Console) IsTyped(ctx context.Context) bool {
	test := exec.CommandContext(ctx, "/bin/test", "-t", "0")
	test.Stdin = os.Stdin
	return test.Run() == nil
}

func (c *Console) BecomeMain(_ context.Context, folder string, options []string) error {
	binary, err := exec.LookPath("claude")
	if err != nil {
		return apperror.Fail("program_missing", "claude is not installed")
	}
	if err := os.Chdir(folder); err != nil {
		return apperror.Wrap(err, "no_folder", "cannot work in %s", folder)
	}
	skill := filepath.Join(c.skillFolder, "SKILL.md")
	args := append([]string{"claude", "--plugin-dir", filepath.Join(c.skillFolder, "mod"),
		"--append-system-prompt", strings.TrimSpace(fmt.Sprintf(mainRules, skill))}, options...)
	env := append(os.Environ(), "COS_MAIN=1")
	if _, isChosen := os.LookupEnv(fullscreen); !isChosen {
		env = append(env, fullscreen+"=1")
	}
	return apperror.Wrap(syscall.Exec(binary, args, env), "program_not_run", "claude")
}
