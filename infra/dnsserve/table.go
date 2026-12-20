package dnsserve

import (
	"bufio"
	"io"
	"net"
	"os"
	"strings"
	"sync"
	"time"
)

// table answers local names. Site records win over the user's records file,
// which wins over the system hosts file. Files are re-read at most every
// refresh interval, so edits apply without a restart.
type table struct {
	sites   map[string]net.IP
	files   []string
	refresh time.Duration

	mu     sync.Mutex
	loaded time.Time
	extra  map[string]net.IP
}

func newTable(sites map[string]string, files []string) *table {
	t := &table{sites: make(map[string]net.IP, len(sites)), files: files, refresh: 30 * time.Second}
	for name, ip := range sites {
		t.sites[canonical(name)] = net.ParseIP(ip)
	}
	return t
}

func canonical(name string) string { return strings.TrimSuffix(strings.ToLower(name), ".") }

func (t *table) lookup(name string) (net.IP, bool) {
	name = canonical(name)
	if ip, ok := match(t.sites, name); ok {
		return ip, true
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if time.Since(t.loaded) > t.refresh {
		t.extra = map[string]net.IP{}
		// Earlier files win, so read them last.
		for i := len(t.files) - 1; i >= 0; i-- {
			if f, err := os.Open(t.files[i]); err == nil {
				parseHosts(f, t.extra)
				f.Close()
			}
		}
		t.loaded = time.Now()
	}
	return match(t.extra, name)
}

// match tries the exact name, then "*.parent" wildcards from the closest up.
func match(records map[string]net.IP, name string) (net.IP, bool) {
	if ip, ok := records[name]; ok {
		return ip, true
	}
	for rest := name; ; {
		_, parent, found := strings.Cut(rest, ".")
		if !found || parent == "" {
			return nil, false
		}
		if ip, ok := records["*."+parent]; ok {
			return ip, true
		}
		rest = parent
	}
}

func parseHosts(r io.Reader, into map[string]net.IP) {
	scanner := bufio.NewScanner(io.LimitReader(r, 4<<20))
	for scanner.Scan() {
		line, _, _ := strings.Cut(scanner.Text(), "#")
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		ip := net.ParseIP(fields[0])
		if ip == nil {
			continue
		}
		for _, name := range fields[1:] {
			into[canonical(name)] = ip
		}
	}
}
