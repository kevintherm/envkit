package brew

import (
	"context"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/kevintherm/envkit/core/boundary"
	"github.com/kevintherm/envkit/core/domain"
	"github.com/kevintherm/envkit/infra/command"
	"github.com/kevintherm/envkit/infra/discover"
	"github.com/kevintherm/envkit/infra/paths"
)

type Installer struct{}

func (Installer) Install(ctx context.Context, progress io.Writer, m boundary.Module) (domain.Install, error) {
	formula := m.BrewFormula
	if formula == "" {
		formula = m.Formula
	}
	if formula == "" {
		return domain.Install{}, fmt.Errorf("%s has no configured Homebrew formula", m.Name)
	}
	m.Formula = filepath.Base(formula)
	bin, err := exec.LookPath("brew")
	if err != nil {
		return domain.Install{}, fmt.Errorf("Homebrew must be installed and available on PATH: %w", err)
	}
	runner := command.Runner{Env: []string{
		"HOMEBREW_NO_AUTO_UPDATE=1",
		"HOMEBREW_NO_ASK=1",
		"HOMEBREW_NO_INSTALL_CLEANUP=1",
		"HOMEBREW_NO_INSTALL_UPGRADE=1",
		"HOMEBREW_NO_INSTALLED_DEPENDENTS_CHECK=1",
		"HOMEBREW_NO_SUDO=1",
	}}
	output, err := runner.Output(ctx, bin, "--cellar")
	if err != nil {
		return domain.Install{}, err
	}
	cellar := strings.TrimSpace(string(output))
	if !filepath.IsAbs(cellar) {
		return domain.Install{}, fmt.Errorf("Homebrew reported an invalid Cellar path")
	}
	layout := paths.Layout{Root: cellar}
	if err := layout.Validate(); err != nil {
		return domain.Install{}, err
	}
	if err := (paths.Layout{Root: filepath.Join(cellar, m.Formula)}).Validate(); err != nil {
		return domain.Install{}, err
	}

	find := func() (domain.Install, error) {
		return discover.HomebrewFormula(ctx, cellar, m)
	}
	found, err := find()
	if err != nil || found.Root != "" {
		return found, err
	}
	if progress == nil {
		progress = io.Discard
	}
	fmt.Fprintf(progress, "Installing %s into the shared Homebrew prefix\n", formula)
	if err := runner.Stream(ctx, progress, bin, "install", "--formula", "--skip-link", formula); err != nil {
		return domain.Install{}, err
	}
	found, err = find()
	if err != nil {
		return domain.Install{}, err
	}
	if found.Root == "" {
		return domain.Install{}, fmt.Errorf("Homebrew installed %s but envkit could not find the expected executables", m.Formula)
	}
	return found, nil
}
