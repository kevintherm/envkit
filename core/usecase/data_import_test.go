package usecase

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kevintherm/envkit/core/boundary"
	"github.com/kevintherm/envkit/core/domain"
)

type versionDiscovery struct{ version domain.Version }

func (d versionDiscovery) Installed(_ context.Context, m boundary.Module) ([]domain.Install, error) {
	return []domain.Install{{Module: m.Name, Version: d.version, Bins: map[string]string{"mysqld": "/bin/mysqld", "postgres": "/bin/postgres"}}}, nil
}

type stateFiles struct{ boundary.ServiceFiles }

func (stateFiles) Paths(id domain.InstanceID, key string) domain.ServicePaths {
	return domain.ServicePaths{Data: filepath.Join("/state/data", string(id), key)}
}

func (stateFiles) WithLock(_ context.Context, _ domain.InstanceID, action func() error) error {
	return action()
}

type statusOnly struct {
	boundary.ProcessRunner
	state string
}

func (p statusOnly) Status(_ context.Context, id domain.InstanceID) (domain.Status, error) {
	return domain.Status{Instance: id, State: p.state, PID: 42}, nil
}

type fakeFlyEnv struct {
	sources []domain.FlyEnvData
	inUse   string
}

func (f fakeFlyEnv) DataSources(context.Context) ([]domain.FlyEnvData, error) { return f.sources, nil }
func (f fakeFlyEnv) InUse(context.Context, domain.FlyEnvData) (string, error) { return f.inUse, nil }

type recordImporter struct{ calls []string }

func (r *recordImporter) ImportData(_ context.Context, src, dst string) error {
	r.calls = append(r.calls, src+" -> "+dst)
	return nil
}

func importServices(version domain.Version, flyenv fakeFlyEnv, state string) (Services, *recordImporter) {
	importer := &recordImporter{}
	service := &boundary.Service{Binary: "mysqld"}
	return Services{
		Registry: boundary.NewRegistry([]boundary.Module{{Name: "mysql", Service: service},
			{Name: "postgresql", Service: &boundary.Service{Binary: "postgres", MajorData: true}}, {Name: "redis", Service: service}}),
		Discovery: versionDiscovery{version}, Processes: statusOnly{state: state}, Files: stateFiles{},
		Config: &memConfig{doc: map[string]json.RawMessage{}}, FlyEnv: flyenv, Importer: importer,
	}, importer
}

func TestImportFlyEnvData(t *testing.T) {
	ctx := context.Background()
	sources := []domain.FlyEnvData{
		{Module: "mysql", Version: "8.0", Dir: "/fly/server/mysql/data-8.0"},
		{Module: "mysql", Version: "26.10", Dir: "/fly/server/mysql/data-26.10"},
		{Module: "postgresql", Version: "16", Dir: "/fly/server/postgresql/postgresql16"},
	}
	s, importer := importServices("26.10.0", fakeFlyEnv{sources: sources}, "stopped")
	got, err := s.ImportFlyEnvData(ctx, "mysql")
	if err != nil || got.From != sources[1].Dir || got.To != "/state/data/mysql/26.10" || len(importer.calls) != 1 {
		t.Fatalf("mysql import = %+v, %v, %q", got, err, importer.calls)
	}
	s, importer = importServices("16.15", fakeFlyEnv{sources: sources}, "stopped")
	// PostgreSQL data is keyed by major version, so 16.16 later finds it too.
	if got, err := s.ImportFlyEnvData(ctx, "postgresql"); err != nil || got.From != sources[2].Dir || got.To != "/state/data/postgresql/16" {
		t.Fatalf("postgresql import = %+v, %v", got, err)
	}
	for name, tc := range map[string]struct {
		module, version, state, inUse, want string
	}{
		"version mismatch": {"mysql", "9.4.0", "stopped", "", "FlyEnv has mysql data for 8.0, 26.10"},
		"flyenv running":   {"mysql", "26.10.0", "stopped", "PID 7 uses it", "stop mysql in FlyEnv first"},
		"envkit running":   {"mysql", "26.10.0", "running", "", "stop envkit's mysql first"},
		"not a database":   {"redis", "8.0.0", "stopped", "", "only mysql and postgresql"},
		"no data":          {"postgresql", "17.1", "stopped", "", "for 16"},
	} {
		s, importer := importServices(domain.Version(tc.version), fakeFlyEnv{sources: sources, inUse: tc.inUse}, tc.state)
		_, err := s.ImportFlyEnvData(ctx, tc.module)
		if err == nil || !strings.Contains(err.Error(), tc.want) || len(importer.calls) != 0 {
			t.Errorf("%s: err = %v, calls = %q", name, err, importer.calls)
		}
	}
}
