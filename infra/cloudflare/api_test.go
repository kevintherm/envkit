package cloudflare

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kevintherm/devkit/core/domain"
)

func TestClientRequests(t *testing.T) {
	var ingress string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			t.Errorf("missing bearer token on %s", r.URL)
		}
		switch {
		case r.URL.Path == "/zones" && r.URL.Query().Get("page") == "1":
			fmt.Fprint(w, `{"success":true,"result":[{"id":"z1","name":"a.com"}],"result_info":{"total_pages":2}}`)
		case r.URL.Path == "/zones":
			fmt.Fprint(w, `{"success":true,"result":[{"id":"z2","name":"b.com"}],"result_info":{"total_pages":2}}`)
		case strings.HasSuffix(r.URL.Path, "/configurations"):
			data, _ := io.ReadAll(r.Body)
			ingress = string(data)
			fmt.Fprint(w, `{"success":true,"result":{}}`)
		case r.URL.Path == "/accounts/acc/cfd_tunnel":
			w.WriteHeader(http.StatusForbidden)
			fmt.Fprint(w, `{"success":false,"errors":[{"code":10000,"message":"Authentication error"}]}`)
		}
	}))
	defer srv.Close()
	c := Client{Base: srv.URL}
	ctx := context.Background()
	zones, err := c.Zones(ctx, "tok")
	if err != nil || len(zones) != 2 || zones[1].ID != "z2" {
		t.Fatalf("zones = %v, %v", zones, err)
	}
	err = c.PutIngress(ctx, "tok", "acc", "tid", []domain.TunnelRoute{{Hostname: "x.a.com", Service: "http://127.0.0.1:8080", HostHeader: "x.test"}})
	var body struct {
		Config struct{ Ingress []map[string]any }
	}
	if err != nil || json.Unmarshal([]byte(ingress), &body) != nil || len(body.Config.Ingress) != 2 ||
		body.Config.Ingress[1]["service"] != "http_status:404" || body.Config.Ingress[0]["originRequest"] == nil {
		t.Fatalf("ingress = %s, %v", ingress, err)
	}
	_, _, err = c.Tunnel(ctx, "tok", "acc", "n")
	if err == nil || !strings.Contains(err.Error(), "Authentication error") || strings.Contains(err.Error(), "tok") {
		t.Fatalf("error = %v", err)
	}
}
