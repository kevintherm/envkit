package cli

import (
	"context"
	"fmt"
	"io"
	"net"
	"slices"
	"strings"
	"time"

	"github.com/kevintherm/envkit/core/domain"
	"github.com/kevintherm/envkit/core/usecase"
)

type hostLookup func(context.Context, string) ([]string, error)

// warnUnresolvedHost tells the user when a browser can't reach the site yet.
// It never blocks the session: the proxy still works for clients that resolve
// the name another way.
func warnUnresolvedHost(ctx context.Context, sites usecase.Sites, hostname string, out io.Writer) {
	entries, err := sites.HostEntries(ctx)
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if message := hostWarning(ctx, net.DefaultResolver.LookupHost, entries, hostname); message != "" {
		fmt.Fprintln(out, message)
	}
}

func hostWarning(ctx context.Context, lookup hostLookup, entries []domain.HostEntry, hostname string) string {
	want := ""
	for _, entry := range entries {
		if entry.Name == hostname {
			want = entry.Address
		}
	}
	if want == "" {
		return ""
	}
	got, err := lookup(ctx, hostname)
	if err == nil && slices.Contains(got, want) {
		return ""
	}
	found := "doesn't resolve yet"
	if err == nil && len(got) > 0 {
		found = "resolves to " + strings.Join(got, ", ")
	}
	return fmt.Sprintf("Warning: %s %s, so a browser can't open it. Run envkit hosts sync to map it to %s.", hostname, found, want)
}
