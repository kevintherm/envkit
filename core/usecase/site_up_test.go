package usecase

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/kevintherm/envkit/core/boundary"
	"github.com/kevintherm/envkit/core/domain"
)

func siteStack() (Sites, Services, *groupProcesses) {
	processes := &groupProcesses{running: map[domain.InstanceID]bool{}}
	plan := func(in domain.ServiceInput) (domain.ServicePlan, error) {
		return domain.ServicePlan{Process: domain.ProcessSpec{ID: in.ID}}, nil
	}
	registry := boundary.NewRegistry([]boundary.Module{
		{Name: "mysql", Service: &boundary.Service{Binary: "mysqld", Plan: plan}},
		{Name: "redis", Service: &boundary.Service{Binary: "redis-server", Plan: plan}},
		{Name: "php", Service: &boundary.Service{Binary: "php-fpm", MultiVersion: true, Plan: plan}},
		{Name: "nginx", Service: &boundary.Service{Binary: "nginx", TLSPort: 8443, Plan: plan}},
	})
	config := &memConfig{}
	s := Services{Registry: registry, Config: config, Discovery: siteDiscovery{},
		Processes: processes, Files: groupFiles{}, Ready: groupReady{}}
	return Sites{Config: config, Registry: registry}, s, processes
}

type siteDiscovery struct{}

func (siteDiscovery) Installed(_ context.Context, m boundary.Module) ([]domain.Install, error) {
	return []domain.Install{{Module: m.Name, Version: "7.4.33", Bins: map[string]string{m.Service.Binary: "/bin/" + m.Service.Binary}}}, nil
}

func TestSiteUpUsesSavedPHPVersionAndDependencies(t *testing.T) {
	ctx := context.Background()
	sites, services, processes := siteStack()
	site := domain.Site{Domain: "legacy.dev.example.com", DocumentRoot: "/public", PHP: "7.4", Services: []string{"mysql", "redis"}}
	if err := sites.Add(ctx, site); err != nil {
		t.Fatal(err)
	}
	processes.running["mysql"] = true
	rows, err := sites.Up(ctx, services, site.Domain)
	if err != nil || len(rows) != 4 || rows[0].State != domain.Skipped {
		t.Fatalf("site up = %+v, %v", rows, err)
	}
	if !slices.Equal(processes.starts, []domain.InstanceID{"redis", "php-7.4", "nginx"}) {
		t.Fatalf("started %v", processes.starts)
	}
	groups, err := services.Groups(ctx)
	if err != nil || len(groups) != 0 {
		t.Fatalf("groups = %v, %v", groups, err)
	}
}

func TestSiteUpDoesNotApplyWebConfigAfterPHPFailure(t *testing.T) {
	ctx := context.Background()
	sites, services, processes := siteStack()
	site := domain.Site{Domain: "modern.test", DocumentRoot: "/public", Services: []string{"mysql"}, PHP: "8.3"}
	if err := sites.Add(ctx, site); err != nil {
		t.Fatal(err)
	}
	processes.running["nginx"] = true
	rows, err := sites.Up(ctx, services, site.Domain)
	if !errors.Is(err, domain.ErrNotInstalled) || len(rows) != 3 || rows[1].State != domain.Failed ||
		rows[2].Target != "nginx" || rows[2].State != domain.Skipped || len(processes.stops) != 0 {
		t.Fatalf("site up = %+v, %v; stopped %v", rows, err, processes.stops)
	}
	if !slices.Equal(processes.starts, []domain.InstanceID{"mysql"}) {
		t.Fatalf("started %v", processes.starts)
	}
}

func TestSiteDependenciesRejectDuplicatePHPAndWebServers(t *testing.T) {
	ctx := context.Background()
	sites, _, _ := siteStack()
	site := domain.Site{Domain: "example.test", DocumentRoot: "/public", PHP: "7.4"}
	for _, targets := range [][]string{{"php@7.4"}, {"nginx"}, {"mysql", "mysql@7.4"}, {"redis@"}, {"unknown"}} {
		site.Services = targets
		if err := sites.Add(ctx, site); err == nil {
			t.Errorf("accepted %v", targets)
		}
	}
}
