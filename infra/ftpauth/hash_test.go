package ftpauth

import (
	"context"
	"os"
	"strings"
	"testing"
)

// pureHash was produced by Pure-FTPd 1.0.54's pure-pw for "secret1".
const pureHash = "$argon2id$v=19$m=8192,t=511,p=1$ppbWxgdQdr5omdLNGbNANA$PR7RCw90dkfbxkVCq49PFVp0R6835TAbn/w6P840Q6I"

func TestHashRoundTrip(t *testing.T) {
	hash, err := Host{}.HashPassword("correct horse")
	if err != nil || !strings.HasPrefix(hash, "$argon2id$v=19$m=65536,t=2,p=1$") {
		t.Fatalf("hash = %q, %v", hash, err)
	}
	if ok, err := Verify(hash, "correct horse"); !ok || err != nil {
		t.Fatalf("Verify(own hash) = %v, %v", ok, err)
	}
	if ok, _ := Verify(hash, "wrong horse"); ok {
		t.Fatal("accepted a wrong password")
	}
}

func TestVerifyPurePWHash(t *testing.T) {
	if ok, err := Verify(pureHash, "secret1"); !ok || err != nil {
		t.Fatalf("Verify(pure-pw hash) = %v, %v", ok, err)
	}
}

func TestVerifyRejectsMalformedAndCostly(t *testing.T) {
	for _, hash := range []string{
		"", "$argon2i$v=19$m=8,t=1,p=1$c2FsdHNhbHQ$" + strings.Repeat("A", 22),
		"$argon2id$v=19$m=8,t=1,p=1,x=2$c2FsdHNhbHQ$" + strings.Repeat("A", 22),
		"$argon2id$v=19$m=4194304,t=1,p=1$c2FsdHNhbHQ$" + strings.Repeat("A", 22),
	} {
		if ok, err := Verify(hash, "x"); ok || err == nil {
			t.Errorf("Verify(%q) = %v, %v", hash, ok, err)
		}
	}
}

func TestDirOwner(t *testing.T) {
	uid, _, err := Host{}.DirOwner(context.Background(), t.TempDir())
	if err != nil || uid != os.Getuid() {
		t.Fatalf("DirOwner = %d, %v", uid, err)
	}
	file := t.TempDir() + "/f"
	if err := os.WriteFile(file, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := (Host{}).DirOwner(context.Background(), file); err == nil {
		t.Fatal("accepted a file")
	}
}
