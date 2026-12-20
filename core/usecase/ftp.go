package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/kevintherm/devkit/core/boundary"
	"github.com/kevintherm/devkit/core/domain"
)

// FTP manages the virtual users shared by pure-ftpd and ftp-srv. Servers
// read the list when they start, so a change applies after a restart.
type FTP struct {
	Config boundary.ConfigRepo
	Host   boundary.FTPHost
}

const ftpField = "ftp"

// FTPMinPassword is the shortest password Add accepts.
const FTPMinPassword = 8

func (f FTP) Accounts(ctx context.Context) ([]domain.FTPAccount, error) {
	doc, err := f.Config.Load(ctx)
	if err != nil {
		return nil, err
	}
	return ftpAccounts(doc[ftpField])
}

// Add creates the user or replaces its directory and password.
func (f FTP) Add(ctx context.Context, user, dir, password string) error {
	if len(password) < FTPMinPassword || strings.ContainsAny(password, "\r\n\x00") {
		return fmt.Errorf("FTP password must be at least %d characters on one line", FTPMinPassword)
	}
	if err := domain.ValidateFTPTarget(user, dir); err != nil {
		return err
	}
	account := domain.FTPAccount{User: user, Dir: dir}
	var err error
	if account.UID, account.GID, err = f.Host.DirOwner(ctx, dir); err != nil {
		return err
	}
	if account.Hash, err = f.Host.HashPassword(password); err != nil {
		return err
	}
	if err := account.Validate(); err != nil {
		return err
	}
	return updateField(ctx, f.Config, ftpField, func(accounts map[string]domain.FTPAccount) error {
		accounts[user] = account
		return nil
	})
}

func (f FTP) Remove(ctx context.Context, user string) error {
	return updateField(ctx, f.Config, ftpField, func(accounts map[string]domain.FTPAccount) error {
		if _, ok := accounts[user]; !ok {
			return fmt.Errorf("no FTP user %q", user)
		}
		delete(accounts, user)
		return nil
	})
}

func ftpAccounts(raw json.RawMessage) ([]domain.FTPAccount, error) {
	accounts, err := decodeField[domain.FTPAccount](raw)
	if err != nil {
		return nil, fmt.Errorf("decode %s: %w", ftpField, err)
	}
	out := make([]domain.FTPAccount, 0, len(accounts))
	for _, user := range slices.Sorted(maps.Keys(accounts)) {
		account := accounts[user]
		if account.User != user {
			return nil, fmt.Errorf("FTP account key %q names user %q", user, account.User)
		}
		if err := account.Validate(); err != nil {
			return nil, err
		}
		out = append(out, account)
	}
	return out, nil
}
