package boundary

import (
	"context"
	"io"

	"github.com/kevintherm/devkit/core/domain"
)

type ArchiveInstaller interface {
	Install(context.Context, Module, domain.Release, []string) (domain.Install, error)
}

type BrewInstaller interface {
	Install(context.Context, io.Writer, Module) (domain.Install, error)
}

// InstallBinaries lists the executables needed to use the module's service and runtime.
func (m Module) InstallBinaries() []string {
	var names []string
	if m.Service != nil {
		names = append(names, m.Service.Binary)
	}
	if m.Runtime != "" && (m.Service == nil || m.Service.Binary != m.Runtime) {
		names = append(names, m.Runtime)
	}
	names = append(names, m.InstallNeeds...)
	if len(names) == 0 && len(m.Bins) == 1 {
		for name := range m.Bins {
			names = append(names, name)
		}
	}
	return names
}

func (m Module) HasInstallBinaries(bins map[string]string) bool {
	names := m.InstallBinaries()
	for _, name := range names {
		if bins[name] == "" {
			return false
		}
	}
	return len(names) > 0
}
