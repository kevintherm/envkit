package serviceio

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync/atomic"
	"testing"

	"github.com/kevintherm/envkit/core/domain"
)

func TestReadyPathWaitsForHTTP200(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ready" || calls.Add(1) < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
		}
	}))
	defer srv.Close()
	host, port, _ := net.SplitHostPort(srv.Listener.Addr().String())
	n, _ := strconv.Atoi(port)
	plan := domain.ServicePlan{Port: domain.PortSpec{Network: "tcp4", Host: host, Port: uint16(n)}, ReadyPath: "/ready"}
	if err := (Readiness{}).Wait(context.Background(), plan, func(context.Context) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if calls.Load() < 3 {
		t.Fatalf("ready after %d probes; 503 was accepted", calls.Load())
	}
}
