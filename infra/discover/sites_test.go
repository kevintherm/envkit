package discover

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/kevintherm/envkit/infra/paths"
)

func TestImportRecognizesFlyEnvPHPFrontController(t *testing.T) {
	fly := t.TempDir()
	for _, dir := range []string{paths.FlyEnvVhosts(fly), paths.FlyEnvRewrites(fly)} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	rewrite := filepath.Join(paths.FlyEnvRewrites(fly), "1.conf")
	path := filepath.Join(paths.FlyEnvVhosts(fly), "1.conf")
	vhost := fmt.Sprintf("server {\n listen 443 ssl;\n server_name sample.test alias.test;\n root \"/project/public\";\n include enable-php-83.conf;\n include %q;\n}\n", rewrite)
	if err := os.WriteFile(path, []byte(vhost), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rewrite, []byte("location / {\ntry_files $uri $uri/ /index.php?$query_string;\n}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	scanner := Scanner{FlyEnv: fly}
	got, err := scanner.Sites(context.Background())
	if err != nil || len(got) != 1 || got[0].Domain != "sample.test" || got[0].PHP != "8.3" || !got[0].TLS || len(got[0].Aliases) != 1 {
		t.Fatalf("sites = %+v, %v", got, err)
	}
	if err := os.WriteFile(rewrite, []byte("rewrite ^/old /new redirect;\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if sites, err := scanner.Sites(context.Background()); err == nil || len(sites) != 0 {
		t.Fatalf("custom rewrite accepted: %+v, %v", sites, err)
	}
}
