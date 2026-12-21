// Package secret stores API tokens outside config.json.
package secret

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/kevintherm/envkit/infra/paths"
	"github.com/kevintherm/envkit/infra/state"
)

// Store uses the macOS login Keychain, or a 0600 file under ENVKIT_HOME on
// other systems and when ENVKIT_SECRET_STORE=file (tests and smoke runs).
type Store struct{ Paths paths.Layout }

var keyName = regexp.MustCompile(`^[a-z0-9-]{1,64}$`)

func (s Store) keychain() bool {
	backend := os.Getenv("ENVKIT_SECRET_STORE")
	if backend == "" {
		backend = os.Getenv("DEVKIT_SECRET_STORE")
	}
	return runtime.GOOS == "darwin" && backend != "file"
}

// service scopes Keychain items per ENVKIT_HOME, so scratch homes never
// read or overwrite the real one. Keep the original namespace for existing items.
func (s Store) service() string { return "devkit " + s.Paths.Root }

func (s Store) Get(ctx context.Context, key string) (string, error) {
	if !keyName.MatchString(key) {
		return "", fmt.Errorf("invalid secret name %q", key)
	}
	if !s.keychain() {
		data, err := os.ReadFile(filepath.Join(s.Paths.Secrets(), key))
		return strings.TrimSpace(string(data)), err
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "security", "find-generic-password", "-s", s.service(), "-a", key, "-w").Output()
	if err != nil {
		return "", fmt.Errorf("keychain item %q not found", key)
	}
	return strings.TrimSpace(string(out)), nil
}

func (s Store) Set(ctx context.Context, key, value string) error {
	if !keyName.MatchString(key) {
		return fmt.Errorf("invalid secret name %q", key)
	}
	if value == "" || strings.ContainsAny(value, "\"\\\r\n\x00") {
		return errors.New("secret contains unsupported characters")
	}
	if s.keychain() {
		// `security -i` reads the command from stdin, keeping the value out of argv.
		ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, "security", "-i")
		cmd.Stdin = strings.NewReader(fmt.Sprintf("add-generic-password -U -s \"%s\" -a \"%s\" -w \"%s\"\n", s.service(), key, value))
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("store keychain item: %w: %s", err, strings.TrimSpace(string(out)))
		}
		return nil
	}
	root, err := s.Paths.Open(ctx, true)
	if err != nil {
		return err
	}
	defer root.Close()
	dir := filepath.Base(s.Paths.Secrets())
	if err := root.MkdirAll(dir, 0700); err != nil {
		return err
	}
	sub, err := root.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer sub.Close()
	return state.Replace(ctx, sub, key, []byte(value+"\n"))
}
