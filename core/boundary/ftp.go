package boundary

import "context"

// FTPHost hashes FTP passwords and reports who owns an FTP directory.
type FTPHost interface {
	// HashPassword returns an argon2id PHC string.
	HashPassword(password string) (string, error)
	// DirOwner fails unless dir is an existing directory.
	DirOwner(ctx context.Context, dir string) (uid, gid int, err error)
}
