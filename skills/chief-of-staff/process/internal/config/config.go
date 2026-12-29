// Package config reads what cos is told by its environment and by where it was built.
package config

import (
	"os"
	"path/filepath"

	"cos/internal/pkg/apperror"
)

type Config struct {
	// Caller is the pane cos runs in, or empty outside herdr.
	Caller string
	// IsMain says that cos runs in the main session, which its console marks.
	IsMain bool
	// HerdrSocket is where the herdr of that pane listens.
	HerdrSocket string
	// StateFolder keeps the ledger and the rules of the sessions.
	StateFolder string
	// ReposRoot holds the repositories of the user; empty means beside the repository of cos.
	ReposRoot string
	// SkillFolder is the chief-of-staff skill that this binary was built in.
	SkillFolder string
}

func Load() (Config, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Config{}, apperror.Wrap(err, "no_home", "cos needs a home folder")
	}
	binary, err := os.Executable()
	if err == nil {
		// PATH holds a link to the binary, so its real folder is where the skill is.
		binary, err = filepath.EvalSymlinks(binary)
	}
	if err != nil {
		return Config{}, apperror.Wrap(err, "no_binary", "cos cannot find itself")
	}
	return Config{
		Caller:      os.Getenv("HERDR_PANE_ID"),
		IsMain:      os.Getenv("COS_MAIN") != "",
		HerdrSocket: os.Getenv("HERDR_SOCKET_PATH"),
		StateFolder: filepath.Join(home, ".local", "state", "cos"),
		ReposRoot:   os.Getenv("COS_REPOS_ROOT"),
		SkillFolder: filepath.Dir(filepath.Dir(filepath.Dir(binary))),
	}, nil
}
