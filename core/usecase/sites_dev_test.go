package usecase

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/kevintherm/envkit/core/boundary"
	"github.com/kevintherm/envkit/core/domain"
)

func TestDevSitesRejectSharedPorts(t *testing.T) {
	ctx := context.Background()
	config := &memConfig{doc: map[string]json.RawMessage{}}
	registry := boundary.NewRegistry([]boundary.Module{{Name: "nginx", Service: &boundary.Service{TLSPort: 8443}}})
	sites := Sites{Config: config, Registry: registry}
	dev := func(domainName string, frontend, backend uint16) domain.Site {
		return domain.Site{Domain: domainName, TLS: true, Dev: &domain.DevProject{
			Frontend: "/src/" + domainName + "/web", Backend: "/src/" + domainName + "/api", Package: ".",
			FrontendPort: frontend, BackendPort: backend,
		}}
	}
	if err := sites.Add(ctx, dev("one.test", 15173, 13001)); err != nil {
		t.Fatal(err)
	}
	if err := sites.Add(ctx, dev("two.test", 15174, 13001)); err == nil || !strings.Contains(err.Error(), "13001") {
		t.Fatalf("shared backend port: %v", err)
	}
	if err := sites.Add(ctx, dev("two.test", 15174, 13002)); err != nil {
		t.Fatal(err)
	}
	if _, err := sites.Development(ctx, "two.test"); err != nil {
		t.Fatal(err)
	}
	if _, err := sites.Development(ctx, "missing.test"); err == nil {
		t.Fatal("found an unregistered development site")
	}
	updated := dev("two.test", 15174, 13002)
	updated.Dev.BackendPaths = []string{"/api", "/storage"}
	if err := sites.ReplaceDevelopment(ctx, updated); err != nil {
		t.Fatal(err)
	}
	if got, _ := sites.Development(ctx, "two.test"); len(got.Dev.Routes()) != 2 {
		t.Fatalf("replace kept routes %v", got.Dev.Routes())
	}
	if err := sites.ReplaceDevelopment(ctx, dev("two.test", 15174, 13001)); err == nil {
		t.Fatal("replace ignored another site's port")
	}
	if err := sites.ReplaceDevelopment(ctx, dev("three.test", 15175, 13003)); err == nil {
		t.Fatal("replace created a new site")
	}
}
