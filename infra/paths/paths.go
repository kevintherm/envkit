// Package paths resolves every on-disk location envkit uses.
//
// Everything envkit writes lives under one root (ENVKIT_HOME, default
// ~/Library/EnvKit on macOS, ~/.local/share/envkit elsewhere). FlyEnv's own
// directories are only ever read.
package paths

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

const AppsDir = "app"

type Layout struct {
	Root string
}

func Resolve() Layout {
	override := os.Getenv("ENVKIT_HOME")
	if override == "" {
		override = os.Getenv("DEVKIT_HOME")
	}
	if override != "" {
		abs, err := filepath.Abs(override)
		if err == nil {
			return Layout{Root: abs}
		}
		return Layout{Root: override}
	}
	home, _ := os.UserHomeDir()
	parent, name, oldName := filepath.Join(home, ".local", "share"), "envkit", "devkit"
	if runtime.GOOS == "darwin" {
		parent, name, oldName = filepath.Join(home, "Library"), "EnvKit", "DevKit"
	}
	root := filepath.Join(parent, name)
	if _, err := os.Lstat(root); errors.Is(err, fs.ErrNotExist) {
		oldRoot := filepath.Join(parent, oldName)
		if _, err := os.Lstat(oldRoot); !errors.Is(err, fs.ErrNotExist) {
			root = oldRoot
		}
	}
	return Layout{Root: root}
}

func (l Layout) Config() string { return filepath.Join(l.Root, "config.json") }

// Run holds pid files and unix sockets. Kept short: macOS caps socket paths at 104 bytes.
func (l Layout) Run() string               { return filepath.Join(l.Root, "run") }
func (l Layout) DevRun() string            { return filepath.Join(l.Run(), "dev") }
func (l Layout) Boot() string              { return filepath.Join(l.Root, "boot") }
func (l Layout) Logs() string              { return filepath.Join(l.Root, "logs") }
func (l Layout) Data(name string) string   { return filepath.Join(l.Root, "data", name) }
func (l Layout) Server(name string) string { return filepath.Join(l.Root, "server", name) }
func (l Layout) Sites() string             { return filepath.Join(l.Root, "server", "nginx", "sites") }
func (l Layout) Rewrites() string          { return filepath.Join(l.Root, "server", "nginx", "rewrite") }
func (l Layout) CA() string                { return filepath.Join(l.Root, "ca") }

func (l Layout) Apps() string                 { return filepath.Join(l.Root, AppsDir) }
func (l Layout) DefaultWWW() string           { return filepath.Join(l.Root, "www", "default") }
func (l Layout) PidFile(id string) string     { return filepath.Join(l.Run(), id+".pid") }
func (l Layout) LogFile(id string) string     { return filepath.Join(l.Logs(), id+".log") }
func (l Layout) Socket(name string) string    { return filepath.Join(l.Run(), name+".sock") }
func (l Layout) SiteLog(domain string) string { return filepath.Join(l.Logs(), "sites", domain+".log") }

// FlyEnvRoot is the existing FlyEnv data directory, used read-only.
func FlyEnvRoot() string {
	if v := os.Getenv("FLYENV_HOME"); v != "" {
		return v
	}
	home, _ := os.UserHomeDir()
	if runtime.GOOS == "darwin" {
		return filepath.Join(home, "Library", "FlyEnv")
	}
	return filepath.Join(home, ".config", "FlyEnv")
}

func FlyEnvApps(root string) string {
	if root == "" {
		return ""
	}
	return filepath.Join(root, "app")
}

func FlyEnvEnv(root, module string) string {
	return filepath.Join(root, "env", module)
}

func HomebrewCellars() []string {
	cellars := []string{}
	if cellar := os.Getenv("HOMEBREW_CELLAR"); filepath.IsAbs(cellar) {
		cellars = append(cellars, cellar)
	}
	if prefix := os.Getenv("HOMEBREW_PREFIX"); filepath.IsAbs(prefix) {
		cellars = append(cellars, filepath.Join(prefix, "Cellar"))
	}
	if brew, err := exec.LookPath("brew"); err == nil && filepath.IsAbs(brew) {
		bin := filepath.Dir(brew)
		if filepath.Base(bin) == "bin" {
			cellars = append(cellars, filepath.Join(filepath.Dir(bin), "Cellar"))
		}
	}
	return append(cellars, "/opt/homebrew/Cellar", "/usr/local/Cellar", "/home/linuxbrew/.linuxbrew/Cellar")
}

func (l Layout) NativePID(id string) string   { return filepath.Join(l.Run(), id+"-native.pid") }
func (l Layout) ServiceLock(id string) string { return filepath.Join(l.Run(), id+".service.lock") }

func (l Layout) RootCA() string                     { return filepath.Join(l.CA(), "root.crt") }
func (l Layout) RootCAPair() string                 { return filepath.Join(l.CA(), "root.pem") }
func (l Layout) SiteCertificate(name string) string { return filepath.Join(l.CA(), name+".site.pem") }
func FlyEnvVhosts(root string) string               { return filepath.Join(root, "server", "vhost", "nginx") }

func ResolveSystemHosts() (string, error) {
	path, err := filepath.EvalSymlinks("/etc/hosts")
	if err != nil {
		return "", err
	}
	if path != "/etc/hosts" && (runtime.GOOS != "darwin" || path != "/private/etc/hosts") {
		return "", fmt.Errorf("unexpected system hosts path %q", path)
	}
	return path, nil
}

func FlyEnvRewrites(root string) string { return filepath.Join(root, "server", "vhost", "rewrite") }

func SystemApacheRoot() string { return "/usr" }

func RuntimeRoots(name string) []string {
	home, _ := os.UserHomeDir()
	switch name {
	case "python":
		root := os.Getenv("PYENV_ROOT")
		if root == "" && home != "" {
			root = filepath.Join(home, ".pyenv")
		}
		if filepath.IsAbs(root) {
			return []string{filepath.Join(root, "versions")}
		}
	case "node":
		root := os.Getenv("NVM_DIR")
		if root == "" && home != "" {
			root = filepath.Join(home, ".nvm")
		}
		if filepath.IsAbs(root) {
			return []string{filepath.Join(root, "versions", "node")}
		}
	case "java":
		roots := []string{"/usr/lib/jvm"}
		if runtime.GOOS == "darwin" {
			roots = []string{"/Library/Java/JavaVirtualMachines"}
		}
		if home != "" {
			roots = append(roots, filepath.Join(home, ".sdkman", "candidates", "java"))
			if runtime.GOOS == "darwin" {
				roots = append(roots, filepath.Join(home, "Library", "Java", "JavaVirtualMachines"))
			}
		}
		return roots
	case "rust":
		if root := os.Getenv("RUSTUP_HOME"); filepath.IsAbs(root) {
			return []string{filepath.Join(root, "toolchains")}
		}
		if home != "" {
			return []string{filepath.Join(home, ".rustup", "toolchains")}
		}
	}
	return nil
}

const RoadRunnerProjectFile = ".rr.yaml"

func StandardGoRoot() string { return "/usr/local/go" }

// Mkcert keeps mkcert-issued site pairs apart from envkit's own CA directory.
func (l Layout) Mkcert() string                       { return filepath.Join(l.Root, "certs", "mkcert") }
func (l Layout) MkcertCertificate(name string) string { return filepath.Join(l.Mkcert(), name+".pem") }
func (l Layout) Secrets() string                      { return filepath.Join(l.Root, "secrets") }
