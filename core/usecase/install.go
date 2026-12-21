package usecase

import (
	"context"
	"fmt"
	"io"
	"slices"

	"github.com/kevintherm/envkit/core/domain"
)

type InstallOptions struct {
	Brew     bool
	URL      string
	SHA256   []string
	Progress io.Writer
}

func (i Inventory) Install(ctx context.Context, name, version string, opts InstallOptions) (domain.Install, error) {
	m, err := i.Registry.Lookup(name)
	if err != nil {
		return domain.Install{}, err
	}
	if m.Builtin != "" {
		return domain.Install{}, fmt.Errorf("%s is built into envkit", name)
	}
	if opts.Brew {
		if version != "" || opts.URL != "" || len(opts.SHA256) != 0 {
			return domain.Install{}, fmt.Errorf("--brew installs the Homebrew formula and cannot be combined with a version, --url, or --sha256")
		}
		return i.Brew.Install(ctx, opts.Progress, m)
	}
	v, err := domain.ParseVersion(version)
	if err != nil {
		return domain.Install{}, err
	}
	release := domain.Release{Version: v, URL: opts.URL}
	if opts.URL == "" {
		if m.Catalog == "" {
			return domain.Install{}, fmt.Errorf("%s has no archive catalog for this platform. Use --url with an archive and --sha256, or --brew if available", name)
		}
		releases, err := i.Catalog.Versions(ctx, m)
		if err != nil {
			return domain.Install{}, err
		}
		index := slices.IndexFunc(releases, func(r domain.Release) bool { return r.Version == v })
		if index < 0 {
			return domain.Install{}, fmt.Errorf("no download for %s %s on this platform. See envkit versions %s --online or use --brew if available", name, v, name)
		}
		release = releases[index]
	} else if len(opts.SHA256) == 0 {
		return domain.Install{}, fmt.Errorf("--url requires --sha256")
	}
	return i.Archives.Install(ctx, m, release, opts.SHA256)
}
