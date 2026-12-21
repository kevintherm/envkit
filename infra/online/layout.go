package online

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/kevintherm/envkit/core/boundary"
	"github.com/kevintherm/envkit/core/domain"
	"github.com/kevintherm/envkit/infra/discover"
)

func findArchiveInstall(ctx context.Context, files *os.Root, m boundary.Module, version domain.Version) (string, domain.Install, error) {
	if err := checkArchiveLinks(ctx, files); err != nil {
		return "", domain.Install{}, err
	}
	// Assign the wrapper directory the final package name without relocating
	// its individual files or breaking relative links.
	base := "."
	for {
		dir := filepath.Join(files.Name(), base)
		found, err := discover.ReadInstall(m, dir, string(version), "envkit")
		if err != nil {
			return "", domain.Install{}, err
		}
		if m.HasInstallBinaries(found.Bins) {
			if found.Version != version {
				return "", domain.Install{}, fmt.Errorf("expected %s %s but archive identifies itself as %s", m.Name, version, found.Version)
			}
			candidate, err := files.OpenRoot(base)
			if err != nil {
				return "", domain.Install{}, err
			}
			defer candidate.Close()
			if err := checkArchiveLinks(ctx, candidate); err != nil {
				return "", domain.Install{}, err
			}
			for _, binary := range m.InstallBinaries() {
				name, err := filepath.Rel(dir, found.Bins[binary])
				if err != nil {
					return "", domain.Install{}, err
				}
				if err := checkExecutable(candidate, name); err != nil {
					return "", domain.Install{}, err
				}
			}
			return base, found, nil
		}
		entries, err := fs.ReadDir(files.FS(), base)
		if err != nil {
			return "", domain.Install{}, err
		}
		var child string
		for _, entry := range entries {
			if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") || entry.Name() == "__MACOSX" {
				continue
			}
			if child != "" {
				child = ""
				break
			}
			child = entry.Name()
		}
		if child == "" {
			return "", domain.Install{}, fmt.Errorf("archive for %s does not contain the expected executables: %s", m.Name, strings.Join(m.InstallBinaries(), ", "))
		}
		base = filepath.Join(base, child)
	}
}

func checkArchiveLinks(ctx context.Context, root *os.Root) error {
	return fs.WalkDir(root.FS(), ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if entry.Type() != fs.ModeSymlink {
			return nil
		}
		target, err := root.Readlink(name)
		if err != nil {
			return err
		}
		if err := checkLinkTarget(name, target); err != nil {
			return err
		}
		if _, err := root.Stat(name); err != nil {
			return fmt.Errorf("archive symlink %q does not resolve within the package: %w", name, err)
		}
		return nil
	})
}
