// Package cloudflare is a minimal Cloudflare API v4 client for tunnels.
package cloudflare

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const defaultBase = "https://api.cloudflare.com/client/v4"

type Client struct {
	// Base overrides the API root. Empty means ENVKIT_CLOUDFLARE_API, then
	// the public API; the variable exists for proxies and lifecycle tests.
	Base string
}

type envelope struct {
	Success bool `json:"success"`
	Errors  []struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"errors"`
	Result     json.RawMessage `json:"result"`
	ResultInfo struct {
		TotalPages int `json:"total_pages"`
	} `json:"result_info"`
}

// do sends one request and decodes `result` into out. The token is sent only
// in the Authorization header and never appears in returned errors.
func (c Client) do(ctx context.Context, token, method, path string, query url.Values, body, out any) (envelope, error) {
	base := c.Base
	if base == "" {
		base = os.Getenv("ENVKIT_CLOUDFLARE_API")
	}
	if base == "" {
		base = os.Getenv("DEVKIT_CLOUDFLARE_API")
	}
	if base == "" {
		base = defaultBase
	} else if !strings.HasPrefix(base, "https://") && !strings.HasPrefix(base, "http://127.0.0.1:") {
		return envelope{}, fmt.Errorf("ENVKIT_CLOUDFLARE_API must be https or a loopback test server")
	}
	target := base + path
	if len(query) != 0 {
		target += "?" + query.Encode()
	}
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return envelope{}, err
		}
		reader = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, target, reader)
	if err != nil {
		return envelope{}, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return envelope{}, fmt.Errorf("%s %s: %w", method, path, err)
	}
	defer resp.Body.Close()
	var env envelope
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&env); err != nil {
		return env, fmt.Errorf("%s %s: HTTP %d: undecodable response", method, path, resp.StatusCode)
	}
	if !env.Success || resp.StatusCode >= 300 {
		var msgs []string
		for _, e := range env.Errors {
			msgs = append(msgs, fmt.Sprintf("%d %s", e.Code, e.Message))
		}
		return env, fmt.Errorf("%s %s: HTTP %d: %s", method, path, resp.StatusCode, strings.Join(msgs, "; "))
	}
	if out != nil && len(env.Result) != 0 {
		if err := json.Unmarshal(env.Result, out); err != nil {
			return env, fmt.Errorf("%s %s: decode result: %w", method, path, err)
		}
	}
	return env, nil
}

func seg(s string) string { return url.PathEscape(s) }
