package dnsserve

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLookupPrecedenceAndWildcards(t *testing.T) {
	dir := t.TempDir()
	records := filepath.Join(dir, "records.hosts")
	hosts := filepath.Join(dir, "hosts")
	if err := os.WriteFile(records, []byte("10.0.0.2 *.wild.test shared.test # comment\n::1 v6.test\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(hosts, []byte("10.0.0.9 shared.test system.test\nbogus line\n"), 0600); err != nil {
		t.Fatal(err)
	}
	tab := newTable(map[string]string{"site.test": "127.0.0.1", "shared.test": "127.0.0.1"}, []string{records, hosts})
	cases := map[string]string{
		"SITE.test.":    "127.0.0.1",
		"shared.test":   "127.0.0.1",
		"a.b.wild.test": "10.0.0.2",
		"system.test":   "10.0.0.9",
		"v6.test":       "::1",
	}
	for name, want := range cases {
		ip, ok := tab.lookup(name)
		if !ok || ip.String() != want {
			t.Errorf("lookup(%s) = %v, %v; want %s", name, ip, ok, want)
		}
	}
	if _, ok := tab.lookup("wild.test"); ok {
		t.Error("wildcard matched its own apex")
	}
	if _, ok := tab.lookup("example.com"); ok {
		t.Error("unknown name answered locally")
	}
}
