package ftpserve

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/textproto"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kevintherm/devkit/core/domain"
	"github.com/kevintherm/devkit/infra/ftpauth"
	"github.com/kevintherm/devkit/infra/paths"
)

func freePort(t *testing.T) uint16 {
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return uint16(l.Addr().(*net.TCPAddr).Port)
}

func TestServeConfinesAccountsToTheirDirectory(t *testing.T) {
	state, home, outside := t.TempDir(), t.TempDir(), t.TempDir()
	must(t, os.WriteFile(filepath.Join(home, "hello.txt"), []byte("hi"), 0600))
	must(t, os.WriteFile(filepath.Join(outside, "secret"), []byte("no"), 0600))
	must(t, os.Symlink(filepath.Join(outside, "secret"), filepath.Join(home, "escape")))
	hash, err := ftpauth.Host{}.HashPassword("password1")
	must(t, err)
	passive := freePort(t)
	cfg := domain.FTPServerConfig{Port: freePort(t), PassiveStart: passive, PassiveEnd: passive,
		Accounts: []domain.FTPAccount{{User: "alice", Dir: home, Hash: hash, UID: os.Getuid(), GID: os.Getgid()}}}
	data, err := json.Marshal(cfg)
	must(t, err)
	config := filepath.Join(state, "server", "ftp-srv", "ftp.json")
	must(t, os.MkdirAll(filepath.Dir(config), 0700))
	must(t, os.WriteFile(config, append([]byte(domain.ManagedHeader), data...), 0600))

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- Run(ctx, paths.Layout{Root: state}, config) }()
	defer func() { cancel(); <-done }()

	c := dial(t, cfg.Port)
	c.expect(t, "USER alice", 331)
	c.expect(t, "PASS wrong", 530)
	c = dial(t, cfg.Port)
	c.expect(t, "USER nobody", 331)
	c.expect(t, "PASS password1", 530)
	c = dial(t, cfg.Port)
	c.expect(t, "USER alice", 331)
	c.expect(t, "PASS password1", 230)
	if got := c.transfer(t, "RETR hello.txt", nil); got != "hi" {
		t.Fatalf("RETR hello.txt = %q", got)
	}
	if code := c.refused(t, "RETR escape"); code < 500 {
		t.Fatalf("RETR through an escaping symlink answered %d", code)
	}
	if code := c.refused(t, "RETR ../"+filepath.Base(outside)+"/secret"); code < 500 {
		t.Fatalf("RETR with .. answered %d", code)
	}
	c.transfer(t, "STOR up.txt", []byte("uploaded"))
	if got, err := os.ReadFile(filepath.Join(home, "up.txt")); err != nil || string(got) != "uploaded" {
		t.Fatalf("upload = %q, %v", got, err)
	}
}

type client struct{ *textproto.Conn }

func dial(t *testing.T, port uint16) client {
	var conn *textproto.Conn
	var err error
	for range 50 {
		if conn, err = textproto.Dial("tcp4", fmt.Sprintf("127.0.0.1:%d", port)); err == nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	must(t, err)
	t.Cleanup(func() { conn.Close() })
	_, _, err = conn.ReadResponse(220)
	must(t, err)
	return client{conn}
}

func (c client) expect(t *testing.T, cmd string, code int) string {
	t.Helper()
	must(t, c.PrintfLine("%s", cmd))
	_, msg, err := c.ReadResponse(code)
	if err != nil {
		t.Fatalf("%s: %v", cmd, err)
	}
	return msg
}

func (c client) passive(t *testing.T) net.Conn {
	msg := c.expect(t, "PASV", 227)
	var h [4]int
	var p1, p2 int
	_, err := fmt.Sscanf(msg[strings.Index(msg, "(")+1:], "%d,%d,%d,%d,%d,%d", &h[0], &h[1], &h[2], &h[3], &p1, &p2)
	must(t, err)
	conn, err := net.Dial("tcp4", fmt.Sprintf("127.0.0.1:%d", p1*256+p2))
	must(t, err)
	return conn
}

// transfer runs a data command; upload is sent when non-nil, else the reply data is returned.
func (c client) transfer(t *testing.T, cmd string, upload []byte) string {
	data := c.passive(t)
	c.expect(t, cmd, 150)
	var got []byte
	if upload != nil {
		_, err := data.Write(upload)
		must(t, err)
	} else {
		var err error
		got, err = io.ReadAll(data)
		must(t, err)
	}
	data.Close()
	_, _, err := c.ReadResponse(226)
	must(t, err)
	return string(got)
}

func (c client) refused(t *testing.T, cmd string) int {
	data := c.passive(t)
	defer data.Close()
	must(t, c.PrintfLine("%s", cmd))
	code, _, _ := c.ReadResponse(0)
	return code
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
