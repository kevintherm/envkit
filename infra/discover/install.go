package discover

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/kevintherm/devkit/core/boundary"
	"github.com/kevintherm/devkit/core/domain"
)

// ReadInstall identifies the executable paths in a candidate installation.
func ReadInstall(m boundary.Module, root, rawVersion, source string) (domain.Install, error) {
	version, err := installedVersion(m.Name, root, rawVersion)
	if err != nil {
		return domain.Install{}, nil
	}
	bins := make(map[string]string)
	for name, locations := range m.Bins {
		for _, location := range locations {
			if !filepath.IsLocal(location) {
				return domain.Install{}, fmt.Errorf("invalid binary location %q", location)
			}
			path := filepath.Join(root, location)
			info, err := os.Stat(path)
			if err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0111 != 0 {
				bins[name] = path
				break
			}
			if err != nil && !errors.Is(err, fs.ErrNotExist) {
				return domain.Install{}, err
			}
		}
	}
	return domain.Install{Module: m.Name, Version: version, Root: root, Source: source, Bins: bins, Library: apacheLibrary(root, m.LibraryDirs)}, nil
}

// HomebrewFormula inspects the requested formula's kegs, excluding @version racks
// unless the requested formula is itself versioned.
func HomebrewFormula(ctx context.Context, cellar string, m boundary.Module) (domain.Install, error) {
	var newest domain.Install
	err := entries(ctx, filepath.Join(cellar, m.Formula), func(entry os.DirEntry) error {
		root := filepath.Join(cellar, m.Formula, entry.Name())
		if !entry.IsDir() {
			return nil
		}
		found, err := ReadInstall(m, root, entry.Name(), "homebrew")
		if err != nil {
			return err
		}
		if m.HasInstallBinaries(found.Bins) && (newest.Root == "" || found.Version.Compare(newest.Version) > 0) {
			newest = found
		}
		return nil
	})
	return newest, err
}
