package brew

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kevintherm/envkit/core/boundary"
)

func TestInstallUsesSharedFormulaWithoutLinkingOrUpgrading(t *testing.T) {
	dir := t.TempDir()
	cellar := filepath.Join(dir, "Cellar")
	t.Setenv("ENVKIT_TEST_CELLAR", cellar)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	script := `#!/bin/sh
set -eu
case "$*" in
  --cellar) printf '%s\n' "$ENVKIT_TEST_CELLAR" ;;
  'install --formula --skip-link redis')
    test "$HOMEBREW_NO_AUTO_UPDATE" = 1
    test "$HOMEBREW_NO_ASK" = 1
    test "$HOMEBREW_NO_INSTALL_CLEANUP" = 1
    test "$HOMEBREW_NO_INSTALL_UPGRADE" = 1
    test "$HOMEBREW_NO_INSTALLED_DEPENDENTS_CHECK" = 1
    test "$HOMEBREW_NO_SUDO" = 1
    bin="$ENVKIT_TEST_CELLAR/redis/8.12.2/bin"
    mkdir -p "$bin"
    printf '#!/bin/sh\n' > "$bin/redis-server"
    chmod +x "$bin/redis-server" ;;
  *) exit 2 ;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "brew"), []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	m := boundary.Module{Name: "redis", Formula: "redis", Bins: map[string][]string{"redis-server": {"bin/redis-server"}}}
	var progress bytes.Buffer
	got, err := (Installer{}).Install(context.Background(), &progress, m)
	if err != nil || got.Version != "8.12.2" || got.Source != "homebrew" || !strings.Contains(progress.String(), "shared Homebrew prefix") {
		t.Fatalf("install = %+v, %v, %q", got, err, &progress)
	}
	progress.Reset()
	if _, err := (Installer{}).Install(context.Background(), &progress, m); err != nil || progress.Len() != 0 {
		t.Fatalf("existing formula should be reused: %v, %q", err, &progress)
	}
}
