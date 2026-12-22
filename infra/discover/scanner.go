package discover

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/kevintherm/envkit/core/boundary"
	"github.com/kevintherm/envkit/core/domain"
	"github.com/kevintherm/envkit/infra/paths"
)

type Scanner struct {
	Paths   paths.Layout
	FlyEnv  string
	Cellars []string
}

func (s Scanner) Installed(ctx context.Context, m boundary.Module) ([]domain.Install, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if m.Builtin != "" {
		return []domain.Install{{Module: m.Name, Source: "builtin", Root: filepath.Dir(m.Builtin),
			Bins: map[string]string{m.Service.Binary: m.Builtin}}}, nil
	}
	found := make([]domain.Install, 0)
	seen := make(map[string]bool)
	add := func(dir, rawVersion, source string) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		real, err := filepath.EvalSymlinks(dir)
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		if seen[real] {
			return nil
		}
		install, err := ReadInstall(m, real, rawVersion, source)
		if err != nil {
			return err
		}
		if len(install.Bins) > 0 {
			seen[real] = true
			found = append(found, install)
		}
		return nil
	}

	for _, root := range []struct{ dir, source string }{
		{s.Paths.Apps(), "envkit"}, {paths.FlyEnvApps(s.FlyEnv), "flyenv"},
	} {
		if err := scanApps(ctx, root.dir, root.source, m, add); err != nil {
			return found, err
		}
	}
	for _, cellar := range s.Cellars {
		if err := scanCellar(ctx, cellar, m.Formula, add); err != nil {
			return found, err
		}
	}
	if s.FlyEnv != "" {
		name := m.Name
		if m.AppDir != "" {
			name = m.AppDir
		}
		target, err := filepath.EvalSymlinks(paths.FlyEnvEnv(s.FlyEnv, name))
		if err == nil {
			err = add(target, filepath.Base(target), "flyenv")
		}
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return found, err
		}
	}
	if err := scanRuntimeRoots(ctx, m.Name, add); err != nil {
		return found, err
	}
	if err := scanSystemPackage(ctx, m, add); err != nil {
		return found, err
	}
	if m.Name == "apache" {
		if err := scanSystemApache(ctx, add); err != nil {
			return found, err
		}
	}
	if m.Name == "podman" {
		if err := scanSystemPodman(ctx, add); err != nil {
			return found, err
		}
	}
	slices.SortFunc(found, func(a, b domain.Install) int {
		if order := b.Version.Compare(a.Version); order != 0 {
			return order
		}
		return strings.Compare(a.Root, b.Root)
	})
	return found, nil
}

type addInstall func(dir, version, source string) error

func scanApps(ctx context.Context, dir, source string, m boundary.Module, add addInstall) error {
	appDir := m.AppDir
	if appDir == "" {
		appDir = m.Name
	}
	names := append([]string{m.Name}, m.Prefixes...)
	if !slices.Contains(names, appDir) {
		names = append(names, appDir)
	}
	return entries(ctx, dir, func(entry os.DirEntry) error {
		if entry.Name() == appDir && m.NestedApps {
			nested := filepath.Join(dir, entry.Name())
			return entries(ctx, nested, func(version os.DirEntry) error {
				return add(filepath.Join(nested, version.Name()), version.Name(), source)
			})
		}
		for _, prefix := range names {
			if version, ok := strings.CutPrefix(entry.Name(), prefix+"-"); ok {
				if err := add(filepath.Join(dir, entry.Name()), version, source); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func scanCellar(ctx context.Context, cellar, formula string, add addInstall) error {
	if formula == "" {
		return nil
	}
	return entries(ctx, cellar, func(entry os.DirEntry) error {
		name := entry.Name()
		if name != formula && !strings.HasPrefix(name, formula+"@") {
			return nil
		}
		dir := filepath.Join(cellar, name)
		return entries(ctx, dir, func(keg os.DirEntry) error {
			return add(filepath.Join(dir, keg.Name()), keg.Name(), "homebrew")
		})
	})
}

func entries(ctx context.Context, dir string, visit func(os.DirEntry) error) error {
	if err := ctx.Err(); err != nil || dir == "" {
		return err
	}
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("scan %s: %w", dir, err)
	}
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := visit(entry); err != nil {
			return err
		}
	}
	return nil
}
