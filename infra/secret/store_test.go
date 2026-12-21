package secret

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/kevintherm/envkit/infra/paths"
)

func TestFileStore(t *testing.T) {
	t.Setenv("ENVKIT_SECRET_STORE", "file")
	layout := paths.Layout{Root: t.TempDir()}
	store := Store{Paths: layout}
	ctx := context.Background()
	if err := store.Set(ctx, "cloudflare-api-token", "abc_123"); err != nil {
		t.Fatal(err)
	}
	got, err := store.Get(ctx, "cloudflare-api-token")
	if err != nil || got != "abc_123" {
		t.Fatalf("get = %q, %v", got, err)
	}
	info, err := os.Stat(filepath.Join(layout.Secrets(), "cloudflare-api-token"))
	if err != nil || info.Mode().Perm()&0077 != 0 {
		t.Fatalf("secret file mode = %v, %v", info, err)
	}
	if store.Set(ctx, "../x", "v") == nil || store.Set(ctx, "k", "a\"b") == nil {
		t.Fatal("accepted an unsafe name or value")
	}
}
