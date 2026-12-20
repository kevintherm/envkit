package usecase

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

type fakeFTPHost struct{ uid int }

func (f fakeFTPHost) HashPassword(password string) (string, error) {
	return "$argon2id$v=19$m=65536,t=2,p=1$c2FsdA$" + password, nil
}

func (f fakeFTPHost) DirOwner(context.Context, string) (int, int, error) { return f.uid, 20, nil }

func TestFTPAccounts(t *testing.T) {
	ctx := context.Background()
	config := &memConfig{doc: map[string]json.RawMessage{}}
	ftp := FTP{Config: config, Host: fakeFTPHost{uid: 501}}
	if err := ftp.Add(ctx, "bob", "/srv/bob", "password1"); err != nil {
		t.Fatal(err)
	}
	if err := ftp.Add(ctx, "alice", "/srv/alice", "password2"); err != nil {
		t.Fatal(err)
	}
	accounts, err := ftp.Accounts(ctx)
	if err != nil || len(accounts) != 2 || accounts[0].User != "alice" || accounts[1].UID != 501 || accounts[1].GID != 20 {
		t.Fatalf("accounts = %+v, %v", accounts, err)
	}
	if err := ftp.Remove(ctx, "alice"); err != nil {
		t.Fatal(err)
	}
	if err := ftp.Remove(ctx, "alice"); err == nil {
		t.Fatal("removed a missing user")
	}
	for _, bad := range []struct{ user, dir, password string }{
		{"bob", "/srv/bob", "short"},
		{"bad:user", "/srv/x", "password1"},
		{"bob", "relative", "password1"},
		{"bob", "/srv/a:b", "password1"},
		{"bob", "/srv/x/../y", "password1"},
		{"bob", "/srv/bob", "pass\nword1"},
	} {
		if err := ftp.Add(ctx, bad.user, bad.dir, bad.password); err == nil {
			t.Errorf("Add(%q, %q, %q) succeeded", bad.user, bad.dir, bad.password)
		}
	}
	root := FTP{Config: config, Host: fakeFTPHost{uid: 0}}
	if err := root.Add(ctx, "root", "/var/root", "password1"); err == nil || !strings.Contains(err.Error(), "system user") {
		t.Fatalf("accepted a root-owned directory: %v", err)
	}
}
