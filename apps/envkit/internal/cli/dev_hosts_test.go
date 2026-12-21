package cli

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/kevintherm/envkit/core/domain"
)

func TestHostWarning(t *testing.T) {
	entries := []domain.HostEntry{{Name: "app.test", Address: "127.0.0.2"}}
	lookup := func(addrs []string, err error) hostLookup {
		return func(context.Context, string) ([]string, error) { return addrs, err }
	}
	cases := []struct {
		name   string
		lookup hostLookup
		host   string
		want   string
	}{
		{"mapped", lookup([]string{"127.0.0.2"}, nil), "app.test", ""},
		{"missing", lookup(nil, errors.New("no such host")), "app.test", "app.test doesn't resolve yet"},
		{"other address", lookup([]string{"127.0.0.1"}, nil), "app.test", "resolves to 127.0.0.1"},
		{"not managed", lookup(nil, errors.New("no such host")), "other.test", ""},
	}
	for _, tc := range cases {
		got := hostWarning(context.Background(), tc.lookup, entries, tc.host)
		if (tc.want == "") != (got == "") || !strings.Contains(got, tc.want) {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
		if got != "" && !strings.Contains(got, "envkit hosts sync") {
			t.Errorf("%s: warning lacks the fix: %q", tc.name, got)
		}
	}
}
