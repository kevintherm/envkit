package sitecheck

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"slices"
	"strconv"
	"time"

	"github.com/kevintherm/envkit/core/domain"
)

func Run(ctx context.Context, site domain.SiteCheck) []domain.Check {
	var rows []domain.Check
	verify := func(name, success string, err error) {
		item := domain.Check{Name: name, OK: err == nil, Detail: success}
		if err != nil {
			item.Detail = err.Error()
		}
		rows = append(rows, item)
	}
	lookup, stop := context.WithTimeout(ctx, 2*time.Second)
	hosts, err := net.DefaultResolver.LookupHost(lookup, site.Name)
	stop()
	if err == nil && !slices.Contains(hosts, site.HostsAddress) {
		err = fmt.Errorf("resolved to %v, expected %s; run envkit hosts sync", hosts, site.HostsAddress)
	}
	verify("hostname", site.HostsAddress, err)
	address := net.JoinHostPort(site.DialAddress, strconv.Itoa(int(site.Port)))
	transport := "HTTP listener"
	if site.TLS {
		transport = "TLS certificate and listener"
	}
	verify(transport, address, dial(ctx, address, site.Name, site.TLS))
	for _, port := range site.Upstreams {
		address := net.JoinHostPort("127.0.0.1", strconv.Itoa(int(port)))
		verify("development upstream", address, dial(ctx, address, "", false))
	}
	return rows
}

func dial(ctx context.Context, address, name string, encrypted bool) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	var dialer net.Dialer
	connect := dialer.DialContext
	if encrypted {
		client := tls.Dialer{NetDialer: &dialer, Config: &tls.Config{ServerName: name, MinVersion: tls.VersionTLS12}}
		connect = client.DialContext
	}
	conn, err := connect(ctx, "tcp4", address)
	if err != nil {
		return err
	}
	return conn.Close()
}
