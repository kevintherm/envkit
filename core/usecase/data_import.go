package usecase

import (
	"context"
	"fmt"
	"strings"

	"github.com/kevintherm/devkit/core/domain"
)

// FlyEnvDataSources lists FlyEnv database data that devkit can import.
func (s Services) FlyEnvDataSources(ctx context.Context) ([]domain.FlyEnvData, error) {
	if s.FlyEnv == nil {
		return nil, nil
	}
	return s.FlyEnv.DataSources(ctx)
}

// ImportFlyEnvData copies FlyEnv's data for the module's selected version
// into devkit's empty data directory. FlyEnv's copy is only read. The data
// keeps FlyEnv's users and passwords.
func (s Services) ImportFlyEnvData(ctx context.Context, name string) (domain.DataImport, error) {
	result := domain.DataImport{Module: name}
	if name != "mysql" && name != "postgresql" {
		return result, fmt.Errorf("only mysql and postgresql data can be imported, not %q", name)
	}
	if s.FlyEnv == nil || s.Importer == nil {
		return result, fmt.Errorf("FlyEnv data import is not available")
	}
	module, err := s.Registry.Lookup(name)
	if err != nil {
		return result, err
	}
	doc, err := s.Config.Load(ctx)
	if err != nil {
		return result, err
	}
	settings, err := serviceSettings(doc["modules"], name)
	if err != nil {
		return result, err
	}
	var requested domain.Version
	if settings.Version != "" {
		if requested, err = domain.ParseVersion(settings.Version); err != nil {
			return result, err
		}
	}
	install, err := s.selectInstall(ctx, module, requested)
	if err != nil {
		return result, err
	}
	result.Version = install.Version
	// PostgreSQL data only works with the same major version. MySQL is held
	// to the same major.minor, because FlyEnv files its data that way.
	want := install.Version.MajorMinor()
	if name == "postgresql" {
		want, _, _ = strings.Cut(want, ".")
	}
	sources, err := s.FlyEnv.DataSources(ctx)
	if err != nil {
		return result, err
	}
	var found []string
	for _, src := range sources {
		if src.Module != name {
			continue
		}
		if src.Version != want {
			found = append(found, src.Version)
			continue
		}
		reason, err := s.FlyEnv.InUse(ctx, src)
		if err != nil {
			return result, err
		}
		if reason != "" {
			return result, fmt.Errorf("stop %s in FlyEnv first: %s", name, reason)
		}
		result.From = src.Dir
		id := domain.InstanceID(name)
		result.To = s.Files.Paths(id, dataKey(module.Service, install.Version)).Data
		return result, s.Files.WithLock(ctx, id, func() error {
			status, err := s.Processes.Status(ctx, id)
			if err != nil {
				return err
			}
			if status.State == "running" {
				return fmt.Errorf("stop devkit's %s first (PID %d)", name, status.PID)
			}
			return s.Importer.ImportData(ctx, src.Dir, result.To)
		})
	}
	if len(found) == 0 {
		return result, fmt.Errorf("FlyEnv has no %s data", name)
	}
	return result, fmt.Errorf("FlyEnv has %s data for %s, but devkit's %s is %s; select a matching install with "+
		"`devkit config set %s.version <version>`", name, strings.Join(found, ", "), name, install.Version, name)
}
