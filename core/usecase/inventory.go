package usecase

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/kevintherm/envkit/core/boundary"
	"github.com/kevintherm/envkit/core/domain"
)

type Inventory struct {
	Registry  boundary.Registry
	Discovery boundary.Discovery
	Catalog   boundary.Catalog
	Archives  boundary.ArchiveInstaller
	Brew      boundary.BrewInstaller
	Processes boundary.ProcessRunner
}

func (i Inventory) Modules() []boundary.Module {
	return i.Registry.List()
}

func (i Inventory) Installed(ctx context.Context, name string) ([]domain.Install, error) {
	m, err := i.Registry.Lookup(name)
	if err != nil {
		return nil, err
	}
	return i.Discovery.Installed(ctx, m)
}

func (i Inventory) Online(ctx context.Context, name string) ([]domain.Release, error) {
	m, err := i.Registry.Lookup(name)
	if err != nil {
		return nil, err
	}
	return i.Catalog.Versions(ctx, m)
}

type ModuleStatus struct {
	Module    string           `json:"module"`
	Installs  []domain.Install `json:"installs"`
	Instances []domain.Status  `json:"instances"`
	Error     string           `json:"error,omitempty"`
}

func (i Inventory) Status(ctx context.Context, name string) ([]ModuleStatus, error) {
	mods := i.Registry.List()
	if name != "" {
		mod, err := i.Registry.Lookup(name)
		if err != nil {
			return nil, err
		}
		mods = []boundary.Module{mod}
	}
	results := make([]ModuleStatus, 0, len(mods))
	var combined error
	for _, mod := range mods {
		installs, err := i.Discovery.Installed(ctx, mod)
		result := ModuleStatus{Module: mod.Name, Installs: installs, Instances: []domain.Status{}}
		for _, id := range instances(mod, installs) {
			status, checkErr := i.Processes.Status(ctx, id)
			result.Instances = append(result.Instances, status)
			err = errors.Join(err, checkErr)
		}
		if err != nil {
			result.Error = err.Error()
			combined = errors.Join(combined, fmt.Errorf("%s: %w", mod.Name, err))
		}
		results = append(results, result)
	}
	return results, combined
}

func instances(m boundary.Module, installs []domain.Install) []domain.InstanceID {
	if m.Service == nil {
		return nil
	}
	if !m.Service.MultiVersion {
		return []domain.InstanceID{domain.InstanceID(m.Name)}
	}
	var ids []domain.InstanceID
	for _, install := range installs {
		if install.Bins["php-fpm"] == "" {
			continue
		}
		id := domain.InstanceID("php-" + install.Version.MajorMinor())
		if !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	return ids
}
