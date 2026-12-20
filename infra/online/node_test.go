package online

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kevintherm/devkit/core/boundary"
)

func TestNodeIndexFiltersPlatform(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("request method = %s", r.Method)
		}
		_, _ = w.Write([]byte(`[
			{"version":"v22.0.0","files":["linux-arm64","linux-x64","osx-arm64-tar","osx-x64-tar"]},
			{"version":"v23.0.0","files":["win-x64-zip"]}
		]`))
	}))
	defer server.Close()
	got, err := (Catalog{NodeIndex: server.URL}).Versions(context.Background(), boundary.Module{Catalog: "node"})
	if err != nil || len(got) != 1 || got[0].Version != "22.0.0" || !strings.HasPrefix(got[0].URL, nodeDist+"v22.0.0/node-v22.0.0-") {
		t.Fatalf("versions = %v, %v", got, err)
	}
}
