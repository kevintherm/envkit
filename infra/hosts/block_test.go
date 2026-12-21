package hosts

import (
	"strings"
	"testing"

	"github.com/kevintherm/envkit/core/domain"
)

func TestReplacePreservesFlyEnvBlockAndIsIdempotent(t *testing.T) {
	before := "127.0.0.1 localhost\r\n#X-HOSTS-BEGIN#\r\n127.0.0.1 fly.test\r\n#X-HOSTS-END#\r\n"
	old := before + "# DEVKIT-BEGIN\r\n127.0.0.1 old.test\r\n# DEVKIT-END\r\n"
	got, err := replace(old, []domain.HostEntry{{Name: "new.test", Address: domain.DefaultHostsAddress}})
	if err != nil || !strings.HasPrefix(got, before) || strings.Contains(got, "old.test") || !strings.Contains(got, "127.0.0.1 new.test\r\n") {
		t.Fatalf("replacement = %q, %v", got, err)
	}
	again, err := replace(got, []domain.HostEntry{{Name: "new.test", Address: domain.DefaultHostsAddress}})
	if err != nil || again != got {
		t.Fatalf("repeat = %q, %v", again, err)
	}
}

func TestReplaceRejectsBadBlock(t *testing.T) {
	if _, err := replace("# DEVKIT-BEGIN\n# unrelated line\n", nil); err == nil {
		t.Fatal("accepted an unterminated block")
	}
}

func TestReplaceSharesLoopbackAddressAcrossManagedNames(t *testing.T) {
	base := "127.0.0.1 localhost\n#X-HOSTS-BEGIN#\n127.0.0.1 fly.test\n#X-HOSTS-END#\n"
	got, err := replace(base, []domain.HostEntry{
		{Name: "www.demo.test", Address: "127.0.0.2"},
		{Name: "insight.test", Address: "127.0.0.2"},
		{Name: "apache.test", Address: "127.0.0.1"},
		{Name: "insight.test", Address: "127.0.0.2"},
	})
	want := base + "# DEVKIT-BEGIN\n127.0.0.1 apache.test\n127.0.0.2 insight.test\n127.0.0.2 www.demo.test\n# DEVKIT-END\n"
	if err != nil || got != want {
		t.Fatalf("replace = %q, %v; want %q", got, err, want)
	}
}

func TestReplaceRejectsNonLoopbackAndConflictingAddresses(t *testing.T) {
	for _, entries := range [][]domain.HostEntry{
		{{Name: "demo.test", Address: "192.0.2.1"}},
		{{Name: "demo.test", Address: "127.0.0.1"}, {Name: "demo.test", Address: "127.0.0.2"}},
	} {
		if _, err := replace("", entries); err == nil {
			t.Fatalf("accepted %+v", entries)
		}
	}
}
