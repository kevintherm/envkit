// Package ftpserve is the native FTP server behind the ftp-srv module.
package ftpserve

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"strconv"
	"sync"

	ftpserver "github.com/fclairamb/ftpserverlib"
	"github.com/kevintherm/devkit/core/domain"
	"github.com/kevintherm/devkit/infra/ftpauth"
	"github.com/kevintherm/devkit/infra/paths"
)

var errLogin = errors.New("invalid username or password")

// Run serves FTP on loopback until ctx ends.
func Run(ctx context.Context, layout paths.Layout, config string) error {
	cfg, err := load(ctx, layout, config)
	if err != nil {
		return err
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))
	// Unknown users are checked against a throwaway hash, so they cost as much as known ones.
	decoy, err := ftpauth.Host{}.HashPassword(rand.Text())
	if err != nil {
		return err
	}
	d := &driver{cfg: cfg, decoy: decoy, sessions: map[uint32]*os.Root{}, log: log}
	server := ftpserver.NewFtpServer(d)
	server.Logger = log
	if err := server.Listen(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- server.Serve() }()
	select {
	case err = <-done:
	case <-ctx.Done():
		err = server.Stop()
		<-done
	}
	d.closeAll()
	return err
}

type driver struct {
	cfg      domain.FTPServerConfig
	decoy    string
	log      *slog.Logger
	mu       sync.Mutex
	sessions map[uint32]*os.Root
}

func (d *driver) GetSettings() (*ftpserver.Settings, error) {
	return &ftpserver.Settings{
		ListenAddr: net.JoinHostPort("127.0.0.1", strconv.Itoa(int(d.cfg.Port))),
		PublicHost: "127.0.0.1",
		PassiveTransferPortRange: ftpserver.PortRange{
			Start: int(d.cfg.PassiveStart), End: int(d.cfg.PassiveEnd)},
		IdleTimeout: 900, ConnectionTimeout: 30,
		// Active mode would let a client aim data connections at other hosts.
		DisableActiveMode: true,
	}, nil
}

func (d *driver) ClientConnected(ftpserver.ClientContext) (string, error) {
	return "devkit ftp-srv", nil
}

func (d *driver) ClientDisconnected(cc ftpserver.ClientContext) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if root := d.sessions[cc.ID()]; root != nil {
		root.Close()
		delete(d.sessions, cc.ID())
	}
}

func (d *driver) AuthUser(cc ftpserver.ClientContext, user, pass string) (ftpserver.ClientDriver, error) {
	for _, account := range d.cfg.Accounts {
		if account.User != user {
			continue
		}
		ok, err := ftpauth.Verify(account.Hash, pass)
		if err != nil {
			d.log.Warn("bad password hash", "user", user, "err", err)
		}
		if !ok {
			return nil, errLogin
		}
		root, err := os.OpenRoot(account.Dir)
		if err != nil {
			d.log.Warn("cannot open FTP directory", "user", user, "err", err)
			return nil, fmt.Errorf("directory for %s is unavailable", user)
		}
		d.mu.Lock()
		if old := d.sessions[cc.ID()]; old != nil {
			old.Close()
		}
		d.sessions[cc.ID()] = root
		d.mu.Unlock()
		return rootFS{root: root}, nil
	}
	_, _ = ftpauth.Verify(d.decoy, pass)
	return nil, errLogin
}

func (d *driver) GetTLSConfig() (*tls.Config, error) { return nil, nil }

func (d *driver) closeAll() {
	d.mu.Lock()
	defer d.mu.Unlock()
	for id, root := range d.sessions {
		root.Close()
		delete(d.sessions, id)
	}
}
