// Package textfile keeps the rules of the sessions in text files that Claude reads as it starts.
package textfile

import (
	"context"
	"embed"
	"os"
	"path/filepath"

	"cos/internal/core/domain"
	outport "cos/internal/core/port/out"
	"cos/internal/pkg/apperror"
	"cos/internal/pkg/wholefile"
)

//go:embed text
var texts embed.FS

type RuleProvider struct {
	folder string
}

var _ outport.RuleProvider = (*RuleProvider)(nil)

func NewRuleProvider(folder string) *RuleProvider { return &RuleProvider{folder: folder} }

func (p *RuleProvider) Path(ctx context.Context, kind domain.Kind) (string, error) {
	text, err := p.Text(ctx, kind)
	if err != nil {
		return "", err
	}
	path := filepath.Join(p.folder, string(kind)+"-rules.md")
	if kept, err := os.ReadFile(path); err == nil && string(kept) == text {
		return path, nil
	}
	return path, wholefile.Replace(path, text)
}

func (p *RuleProvider) Text(_ context.Context, kind domain.Kind) (string, error) {
	text, err := texts.ReadFile("text/" + string(kind) + ".md")
	if err != nil {
		return "", apperror.Wrap(err, "no_rules", "cos has no rules for %s sessions", kind)
	}
	return string(text), nil
}
