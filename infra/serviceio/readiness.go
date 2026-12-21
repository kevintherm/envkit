package serviceio

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/kevintherm/envkit/core/domain"
)

type Readiness struct{}

func (Readiness) Wait(ctx context.Context, plan domain.ServicePlan, alive func(context.Context) error) error {
	limit := 10 * time.Second
	if plan.ReadyPath != "" {
		limit = 30 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	network, addr := plan.Port.Network, net.JoinHostPort(plan.Port.Host, strconv.Itoa(int(plan.Port.Port)))
	if plan.Socket != "" {
		network, addr = "unix", plan.Socket
	}
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	var dialer net.Dialer
	dialer.Timeout = 250 * time.Millisecond
	timeout := func() error { return fmt.Errorf("wait for readiness at %s%s: %w", addr, plan.ReadyPath, ctx.Err()) }
	for {
		if err := alive(ctx); err != nil {
			// A probe cut off by our own deadline is a readiness timeout,
			// not a liveness failure.
			if ctx.Err() != nil {
				return timeout()
			}
			return err
		}
		conn, err := dialer.DialContext(ctx, network, addr)
		if err == nil {
			conn.Close()
			if plan.ReadyPath == "" || httpReady(ctx, network, addr, plan.ReadyPath) {
				return alive(ctx)
			}
		}
		select {
		case <-ctx.Done():
			return timeout()
		case <-tick.C:
		}
	}
}

func (f Files) LogTail(ctx context.Context, id domain.InstanceID, lines int) (string, error) {
	root, err := f.Layout.Open(ctx, false)
	if err != nil {
		return "", err
	}
	defer root.Close()
	path, err := f.relative(f.Layout.LogFile(string(id)))
	if err != nil {
		return "", err
	}
	file, err := root.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("invalid service log %s", path)
	}
	const limit = 16 << 10
	if _, err := file.Seek(max(info.Size()-limit, 0), io.SeekStart); err != nil {
		return "", err
	}
	data, err := io.ReadAll(io.LimitReader(file, limit))
	if err != nil {
		return "", err
	}
	rows := bytes.Split(bytes.TrimRight(data, "\n"), []byte("\n"))
	return strings.TrimSpace(string(bytes.Join(rows[max(0, len(rows)-lines):], []byte("\n")))), nil
}

func httpReady(ctx context.Context, network, addr, path string) bool {
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	client := http.DefaultClient
	host := addr
	if network == "unix" {
		transport := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			var dialer net.Dialer
			return dialer.DialContext(ctx, network, addr)
		}}
		defer transport.CloseIdleConnections()
		client = &http.Client{Transport: transport}
		host = "localhost"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+host+path, nil)
	if err != nil {
		return false
	}
	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}
