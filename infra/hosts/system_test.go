package hosts

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kevintherm/envkit/core/domain"
)

func TestUpdateFilePreservesHostEntriesAndMode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hosts")
	base := "127.0.0.1 localhost\n#X-HOSTS-BEGIN#\n127.0.0.1 fly.test\n#X-HOSTS-END#\n"
	if err := os.WriteFile(path, []byte(base), 0640); err != nil {
		t.Fatal(err)
	}
	if err := updateFile(context.Background(), path, []domain.HostEntry{{Name: "dev.test", Address: domain.DefaultHostsAddress}}); err != nil {
		t.Fatal(err)
	}
	actual, err := os.ReadFile(path)
	if err != nil || !strings.HasPrefix(string(actual), base) || !strings.Contains(string(actual), "127.0.0.1 dev.test\n") {
		t.Fatalf("updated hosts = %q, %v", actual, err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0640 {
		t.Fatalf("mode = %v", info.Mode())
	}
}
