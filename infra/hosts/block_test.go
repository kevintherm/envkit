package hosts

import (
	"strings"
	"testing"
)

func TestReplacePreservesFlyEnvBlockAndIsIdempotent(t *testing.T) {
	before := "127.0.0.1 localhost\r\n#X-HOSTS-BEGIN#\r\n127.0.0.1 fly.test\r\n#X-HOSTS-END#\r\n"
	old := before + "# DEVKIT-BEGIN\r\n127.0.0.1 old.test\r\n# DEVKIT-END\r\n"
	got, err := replace(old, []string{"new.test"})
	if err != nil || !strings.HasPrefix(got, before) || strings.Contains(got, "old.test") || !strings.Contains(got, "127.0.0.1 new.test\r\n") {
		t.Fatalf("replacement = %q, %v", got, err)
	}
	again, err := replace(got, []string{"new.test"})
	if err != nil || again != got {
		t.Fatalf("repeat = %q, %v", again, err)
	}
}

func TestReplaceRejectsBadBlock(t *testing.T) {
	if _, err := replace("# DEVKIT-BEGIN\n# unrelated line\n", nil); err == nil {
		t.Fatal("accepted an unterminated block")
	}
}
