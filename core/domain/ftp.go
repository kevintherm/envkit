package domain

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

// FTPMinUID matches Pure-FTPd's MinUID: accounts never map to system users.
const FTPMinUID = 100

var ftpUser = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,31}$`)

// FTPAccount is one virtual FTP user, shared by pure-ftpd and ftp-srv. Hash
// is an argon2id PHC string, which Pure-FTPd verifies through libsodium.
// UID and GID are the owner of Dir; Pure-FTPd switches to them on login.
type FTPAccount struct {
	User string `json:"user"`
	Dir  string `json:"dir"`
	Hash string `json:"hash"`
	UID  int    `json:"uid"`
	GID  int    `json:"gid"`
}

// ValidateFTPTarget checks a user name and directory before devkit looks at
// the directory or hashes a password.
func ValidateFTPTarget(user, dir string) error {
	if !ftpUser.MatchString(user) {
		return fmt.Errorf("invalid FTP user %q: use up to 32 letters, digits, '.', '_' or '-'", user)
	}
	// Pure-FTPd's passwd format is colon separated.
	if !filepath.IsAbs(dir) || filepath.Clean(dir) != dir || strings.ContainsAny(dir, ":\r\n\x00") {
		return fmt.Errorf("FTP directory must be a clean absolute path without ':': %q", dir)
	}
	return nil
}

func (a FTPAccount) Validate() error {
	if err := ValidateFTPTarget(a.User, a.Dir); err != nil {
		return err
	}
	if !strings.HasPrefix(a.Hash, "$argon2id$") || strings.ContainsAny(a.Hash, ":\r\n") {
		return fmt.Errorf("FTP user %s has an invalid password hash", a.User)
	}
	if a.UID < FTPMinUID || a.GID < 0 {
		return fmt.Errorf("FTP directory %s belongs to a system user (uid %d)", a.Dir, a.UID)
	}
	return nil
}

// FTPServerConfig is the managed config of the native ftp-srv worker.
type FTPServerConfig struct {
	Port         uint16       `json:"port"`
	PassiveStart uint16       `json:"passive_start"`
	PassiveEnd   uint16       `json:"passive_end"`
	Accounts     []FTPAccount `json:"accounts"`
}
