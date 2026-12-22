package usecase

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/kevintherm/envkit/core/boundary"
	"github.com/kevintherm/envkit/core/domain"
)

type RuntimeEnvironment struct {
	Version domain.Version    `json:"version"`
	BinDir  string            `json:"bin_dir"`
	Vars    map[string]string `json:"vars,omitempty"`
}

func (s Services) RuntimeEnvironment(ctx context.Context, name string) (RuntimeEnvironment, error) {
	return s.runtimeEnvironment(ctx, name, "")
}

func (s Services) runtimeEnvironment(ctx context.Context, name string, version domain.Version) (RuntimeEnvironment, error) {
	module, err := s.Registry.Lookup(name)
	if err != nil {
		return RuntimeEnvironment{}, err
	}
	if module.Runtime == "" {
		return RuntimeEnvironment{}, fmt.Errorf("%s has no shell environment", name)
	}
	if version == "" {
		doc, err := s.Config.Load(ctx)
		if err != nil {
			return RuntimeEnvironment{}, err
		}
		settings, err := serviceSettings(doc["modules"], name)
		if err != nil {
			return RuntimeEnvironment{}, err
		}
		if settings.Version != "" {
			if version, err = domain.ParseVersion(settings.Version); err != nil {
				return RuntimeEnvironment{}, err
			}
		}
	}
	install, err := s.installWithBinary(ctx, module, module.Runtime, version)
	if err != nil {
		return RuntimeEnvironment{}, err
	}
	bin := install.Bins[module.Runtime]
	env := RuntimeEnvironment{Version: install.Version, BinDir: filepath.Dir(bin)}
	if module.RuntimeHome != "" {
		env.Vars = map[string]string{module.RuntimeHome: filepath.Dir(env.BinDir)}
	}
	return env, nil
}

func (s Services) selectInstall(ctx context.Context, module boundary.Module, version domain.Version) (domain.Install, error) {
	return s.installWithBinary(ctx, module, module.Service.Binary, version)
}

func (s Services) installWithBinary(ctx context.Context, module boundary.Module, binary string, version domain.Version) (domain.Install, error) {
	installs, err := s.Discovery.Installed(ctx, module)
	if err != nil {
		return domain.Install{}, err
	}
	for _, install := range installs {
		if install.Bins[binary] == "" {
			continue
		}
		if version == "" || install.Version == version || matchingSeries(install.Version, version) {
			return install, nil
		}
	}
	return domain.Install{}, fmt.Errorf("%w: %s %s %s", domain.ErrNotInstalled, module.Name, binary, version)
}

func matchingSeries(installed, selected domain.Version) bool {
	requested := string(selected)
	if strings.ContainsAny(requested, "-+_") {
		return false
	}
	actual, _, _ := strings.Cut(string(installed), "_")
	return actual == requested || strings.HasPrefix(actual, requested+".") ||
		(strings.Count(requested, ".") == 1 && installed.MajorMinor() == requested)
}
