package usecase

import (
	"context"
	"strings"
	"testing"

	"github.com/kevintherm/devkit/core/boundary"
	"github.com/kevintherm/devkit/core/domain"
)

type installCatalog []domain.Release

func (c installCatalog) Versions(context.Context, boundary.Module) ([]domain.Release, error) {
	return c, nil
}

type installArchive struct{ release domain.Release }

func (a *installArchive) Install(_ context.Context, m boundary.Module, r domain.Release, _ []string) (domain.Install, error) {
	a.release = r
	return domain.Install{Module: m.Name, Version: r.Version}, nil
}

func TestInstallRequiresExactCatalogRelease(t *testing.T) {
	archive := &installArchive{}
	i := Inventory{
		Registry: boundary.NewRegistry([]boundary.Module{{Name: "node", Catalog: "node"}}),
		Catalog: installCatalog{
			{Version: "22.16.1", URL: "https://example.test/new"},
			{Version: "22.16.0", URL: "https://example.test/exact"},
		},
		Archives: archive,
	}
	ctx := context.Background()
	got, err := i.Install(ctx, "node", "v22.16.0", InstallOptions{})
	if err != nil || got.Version != "22.16.0" || !strings.HasSuffix(archive.release.URL, "/exact") {
		t.Fatalf("install = %+v, %+v, %v", got, archive.release, err)
	}
	for _, version := range []string{"22", "../22"} {
		archive.release = domain.Release{}
		if _, err := i.Install(ctx, "node", version, InstallOptions{}); err == nil || archive.release.URL != "" {
			t.Fatalf("accepted %q: %v", version, err)
		}
	}
}
