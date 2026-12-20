// Package ftpauth hashes and verifies FTP passwords as argon2id PHC strings,
// the format Pure-FTPd verifies through libsodium.
package ftpauth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"strings"
	"syscall"

	"golang.org/x/crypto/argon2"
)

// libsodium's "interactive" argon2id limits.
const (
	memoryKiB = 64 * 1024
	passes    = 2
	saltLen   = 16
	keyLen    = 32
)

var errMalformed = errors.New("malformed argon2id hash")

// Host implements boundary.FTPHost.
type Host struct{}

func (Host) HashPassword(password string) (string, error) {
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key := argon2.IDKey([]byte(password), salt, passes, memoryKiB, 1, keyLen)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=1$%s$%s", argon2.Version, memoryKiB, passes,
		base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(key)), nil
}

func (Host) DirOwner(_ context.Context, dir string) (int, int, error) {
	info, err := os.Stat(dir)
	if err != nil {
		return 0, 0, err
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !info.IsDir() || !ok {
		return 0, 0, fmt.Errorf("%s is not a directory", dir)
	}
	return int(stat.Uid), int(stat.Gid), nil
}

// Verify reports whether password matches hash. Cost parameters are bounded
// so that a tampered config cannot make each login allocate gigabytes.
func Verify(hash, password string) (bool, error) {
	parts := strings.Split(hash, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" || parts[2] != fmt.Sprintf("v=%d", argon2.Version) {
		return false, errMalformed
	}
	var memory, time uint32
	var threads uint8
	if n, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &time, &threads); err != nil || n != 3 ||
		fmt.Sprintf("m=%d,t=%d,p=%d", memory, time, threads) != parts[3] {
		return false, errMalformed
	}
	if memory < 8 || memory > 256*1024 || time < 1 || time > 1024 || threads < 1 || threads > 16 {
		return false, fmt.Errorf("argon2id cost m=%d,t=%d,p=%d is out of range", memory, time, threads)
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) < 8 {
		return false, errMalformed
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(want) < 16 || len(want) > 64 {
		return false, errMalformed
	}
	got := argon2.IDKey([]byte(password), salt, time, memory, threads, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}
