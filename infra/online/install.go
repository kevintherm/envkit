package online

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"path/filepath"
	"time"

	"github.com/kevintherm/devkit/core/boundary"
	"github.com/kevintherm/devkit/core/domain"
	"github.com/kevintherm/devkit/infra/discover"
	"github.com/kevintherm/devkit/infra/paths"
	"github.com/kevintherm/devkit/infra/state"
)

type Installer struct {
	Paths  paths.Layout
	Client *http.Client
}

func (i Installer) Install(ctx context.Context, m boundary.Module, r domain.Release, checksums []string) (domain.Install, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()
	prefix := m.AppDir
	if prefix == "" {
		prefix = m.Name
	}
	version, err := domain.ParseVersion(string(r.Version))
	if err != nil || version != r.Version || !domain.InstanceID(prefix).Valid() || len(m.InstallBinaries()) == 0 {
		return domain.Install{}, fmt.Errorf("invalid archive target for %s %s", m.Name, r.Version)
	}
	name := prefix + "-" + string(version)
	home, err := i.Paths.Open(ctx, true)
	if err != nil {
		return domain.Install{}, err
	}
	defer home.Close()
	if err := home.MkdirAll(paths.AppsDir, 0700); err != nil {
		return domain.Install{}, err
	}
	info, err := home.Lstat(paths.AppsDir)
	if err != nil || !info.IsDir() {
		return domain.Install{}, fmt.Errorf("devkit app directory must be a directory inside DEVKIT_HOME")
	}
	apps, err := home.OpenRoot(paths.AppsDir)
	if err != nil {
		return domain.Install{}, err
	}
	defer apps.Close()

	lock, err := state.Lock(ctx, apps, "."+name+".lock")
	if err != nil {
		return domain.Install{}, err
	}
	defer lock.Close()
	dest := filepath.Join(i.Paths.Apps(), name)
	if existing, err := apps.Lstat(name); err == nil {
		if existing.IsDir() {
			found, err := discover.ReadInstall(m, dest, string(version), "devkit")
			if err == nil && found.Version == version && m.HasInstallBinaries(found.Bins) {
				return found, nil
			}
		}
		return domain.Install{}, fmt.Errorf("install destination already exists: %s", dest)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return domain.Install{}, err
	}

	assets, err := i.assets(ctx, m, r, checksums)
	if err != nil {
		return domain.Install{}, err
	}
	stageName := ".install-" + rand.Text()
	if err := apps.Mkdir(stageName, 0700); err != nil {
		return domain.Install{}, err
	}
	defer apps.RemoveAll(stageName)
	stage, err := apps.OpenRoot(stageName)
	if err != nil {
		return domain.Install{}, err
	}
	defer stage.Close()
	if err := stage.Mkdir("files", 0700); err != nil {
		return domain.Install{}, err
	}
	files, err := stage.OpenRoot("files")
	if err != nil {
		return domain.Install{}, err
	}
	defer files.Close()
	for index, asset := range assets {
		if err := i.stageAsset(ctx, stage, files, index, asset); err != nil {
			return domain.Install{}, fmt.Errorf("stage %s: %w", m.Name, err)
		}
	}
	base, found, err := findArchiveInstall(ctx, files, m, version)
	if err != nil {
		return domain.Install{}, err
	}
	if err := ctx.Err(); err != nil {
		return domain.Install{}, err
	}
	if err := apps.Rename(filepath.Join(stageName, "files", base), name); err != nil {
		return domain.Install{}, err
	}
	old := found.Root
	found.Root = dest
	for bin, filename := range found.Bins {
		relative, _ := filepath.Rel(old, filename)
		found.Bins[bin] = filepath.Join(dest, relative)
	}
	if found.Library != "" {
		relative, _ := filepath.Rel(old, found.Library)
		found.Library = filepath.Join(dest, relative)
	}
	return found, nil
}
