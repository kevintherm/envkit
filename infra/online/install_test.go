package online

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/kevintherm/envkit/core/boundary"
	"github.com/kevintherm/envkit/core/domain"
	"github.com/kevintherm/envkit/infra/discover"
	"github.com/kevintherm/envkit/infra/paths"
)

type tarEntry struct {
	name, body, link string
}

func tarball(t *testing.T, entries ...tarEntry) []byte {
	t.Helper()
	var b bytes.Buffer
	z := gzip.NewWriter(&b)
	w := tar.NewWriter(z)
	for _, entry := range entries {
		h := &tar.Header{Name: entry.name, Mode: 0755, Size: int64(len(entry.body)), Typeflag: tar.TypeReg}
		if entry.link != "" {
			h.Typeflag, h.Linkname = tar.TypeSymlink, entry.link
		}
		if err := w.WriteHeader(h); err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(entry.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestInstallArchive(t *testing.T) {
	body := tarball(t, tarEntry{name: "node-wrapper/bin/node", body: "#!/bin/sh\n"},
		tarEntry{name: "node-wrapper/lib/npm", body: "#!/bin/sh\n"},
		tarEntry{name: "node-wrapper/bin/npm", link: "../lib/npm"})
	var downloads atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		downloads.Add(1)
		w.Write(body)
	}))
	defer server.Close()
	layout := paths.Layout{Root: filepath.Join(t.TempDir(), "state")}
	i := Installer{Paths: layout, Client: server.Client()}
	m := boundary.Module{Name: "node", AppDir: "nodejs", Runtime: "node",
		Bins: map[string][]string{"node": {"bin/node"}, "npm": {"bin/npm"}}}
	r := domain.Release{Version: "22.16.0", URL: server.URL + "/node.tar.gz"}
	ctx := context.Background()
	if _, err := i.Install(ctx, m, r, []string{strings.Repeat("0", 64)}); err == nil || !strings.Contains(err.Error(), "mismatch") {
		t.Fatalf("expected digest failure, got %v", err)
	}
	found, err := (discover.Scanner{Paths: layout}).Installed(ctx, m)
	if err != nil || len(found) != 0 {
		t.Fatalf("partial install visible: %+v, %v", found, err)
	}
	sum := []string{fmt.Sprintf("%x", sha256.Sum256(body))}
	got, err := i.Install(ctx, m, r, sum)
	if err != nil || got.Root != filepath.Join(layout.Apps(), "nodejs-22.16.0") {
		t.Fatalf("install = %+v, %v", got, err)
	}
	found, err = (discover.Scanner{Paths: layout}).Installed(ctx, m)
	if err != nil || len(found) != 1 || found[0].Bins["npm"] == "" {
		t.Fatalf("discovery = %+v, %v", found, err)
	}
	if _, err := i.Install(ctx, m, r, sum); err != nil || downloads.Load() != 2 {
		t.Fatalf("retry should reuse the install: %d requests, %v", downloads.Load(), err)
	}
	entries, err := os.ReadDir(layout.Apps())
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".install-") {
			t.Fatalf("staging directory remained: %s", entry.Name())
		}
	}
}

func TestArchiveRejectsEscapes(t *testing.T) {
	tests := []struct {
		name    string
		entries []tarEntry
	}{
		{"path", []tarEntry{{name: "../../outside", body: "unsafe"}}},
		{"symlink", []tarEntry{{name: "bin/node", link: "../../outside"}}},
		{"wrapper symlink", []tarEntry{
			{name: "outside", body: "#!/bin/sh\n"},
			{name: "wrapper/bin/node", link: "../../outside"},
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			body := tarball(t, test.entries...)
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Write(body)
			}))
			defer server.Close()
			dir := t.TempDir()
			i := Installer{Paths: paths.Layout{Root: filepath.Join(dir, "state")}, Client: server.Client()}
			m := boundary.Module{Name: "node", Runtime: "node", Bins: map[string][]string{"node": {"bin/node"}}}
			r := domain.Release{Version: "22.16.0", URL: server.URL + "/node.tar.gz"}
			_, err := i.Install(context.Background(), m, r, []string{fmt.Sprintf("%x", sha256.Sum256(body))})
			if err == nil || !strings.Contains(err.Error(), "unsafe") {
				t.Fatalf("install = %v", err)
			}
		})
	}
}
