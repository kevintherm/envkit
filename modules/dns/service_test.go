package dns

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/kevintherm/devkit/core/domain"
)

func TestPlanMapsSitesToLoopback(t *testing.T) {
	in := domain.ServiceInput{ID: "dns", Port: 10053, Hosts: []string{"a.test", "b.test"},
		Paths: domain.ServicePaths{Server: "/state/server/dns"}, Install: domain.Install{Bins: map[string]string{"devkit": "/bin/devkit"}}}
	plan, err := Service().Plan(in)
	if err != nil {
		t.Fatal(err)
	}
	raw, ok := strings.CutPrefix(string(plan.Files[0].Data), domain.ManagedHeader)
	var cfg domain.DNSConfig
	if !ok || json.Unmarshal([]byte(raw), &cfg) != nil {
		t.Fatalf("bad config %q", plan.Files[0].Data)
	}
	if cfg.Records["a.test"] != "127.0.0.1" || cfg.Port != 10053 || cfg.RecordsFile != "/state/server/dns/records.hosts" {
		t.Fatalf("config = %+v", cfg)
	}
	if plan.Process.Marker != plan.Files[0].Path || plan.ExtraPorts[0].Network != "udp4" {
		t.Fatalf("plan = %+v", plan)
	}
}
