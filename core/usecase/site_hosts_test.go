package usecase

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"github.com/kevintherm/envkit/core/boundary"
	"github.com/kevintherm/envkit/core/domain"
)

func TestSiteHostsFollowWebServerAddress(t *testing.T) {
	ctx := context.Background()
	config := &memConfig{doc: map[string]json.RawMessage{
		"sites": json.RawMessage(`{
			"a.test":{"domain":"a.test","document_root":"/a","aliases":["www.a.test"]},
			"b.test":{"domain":"b.test","document_root":"/b","server":"nginx"},
			"c.test":{"domain":"c.test","document_root":"/c","server":"apache"}
		}`),
	}}
	registry := boundary.NewRegistry([]boundary.Module{
		{Name: "nginx", Service: &boundary.Service{TLSPort: 8443}},
		{Name: "apache", Service: &boundary.Service{TLSPort: 8444}},
	})
	services := Services{Config: config, Registry: registry}
	if err := services.SetConfig(ctx, "nginx.hosts-address", "192.0.2.1"); err == nil {
		t.Fatal("accepted a non-loopback address")
	}
	if err := services.SetConfig(ctx, "nginx.hosts-address", "127.0.0.2"); err != nil {
		t.Fatal(err)
	}
	value, err := services.ConfigValue(ctx, "nginx.hosts-address")
	if err != nil || string(value) != `"127.0.0.2"` {
		t.Fatalf("lookup = %s, %v", value, err)
	}
	sites := Sites{Config: config, Registry: registry}
	got, err := sites.HostEntries(ctx)
	want := []domain.HostEntry{
		{Name: "a.test", Address: "127.0.0.2"},
		{Name: "www.a.test", Address: "127.0.0.2"},
		{Name: "b.test", Address: "127.0.0.2"},
		{Name: "c.test", Address: "127.0.0.1"},
	}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("host entries = %+v, %v", got, err)
	}
}
