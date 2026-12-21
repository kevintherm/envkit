package online

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/kevintherm/envkit/core/boundary"
)

func TestVersions(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("invalid request %s %v", r.Method, r.Header)
		}
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"code":200,"data":[{"version":"1.9","url":"https://example.test/a"},{"version":"1.10","url":"https://example.test/b"}]}`)
	}))
	defer server.Close()
	got, err := (Catalog{Endpoint: server.URL}).Versions(context.Background(), boundary.Module{Catalog: "nginx"})
	if err != nil || len(got) != 2 || got[0].Version != "1.10" {
		t.Fatalf("versions = %v, %v", got, err)
	}
}
