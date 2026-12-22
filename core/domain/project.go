package domain

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
)

const ProjectTarget = "project:"

type Project struct {
	Name      string             `json:"name"`
	Directory string             `json:"directory"`
	Runtimes  map[string]Version `json:"runtimes,omitempty"`
	Command   []string           `json:"command"`
	EnvFile   string             `json:"env_file,omitempty"`
	Ports     []uint16           `json:"ports,omitempty"`
}

func (p Project) Instance() InstanceID { return InstanceID("project." + p.Name) }

func (p Project) Validate() error {
	if !InstanceID(p.Name).Valid() || !p.Instance().Valid() {
		return fmt.Errorf("invalid project name %q", p.Name)
	}
	if !filepath.IsAbs(p.Directory) || strings.ContainsAny(p.Directory, "\x00\r\n") {
		return fmt.Errorf("invalid project directory %q", p.Directory)
	}
	if len(p.Command) == 0 || p.Command[0] == "" || strings.HasPrefix(p.Command[0], "-") {
		return fmt.Errorf("project %s requires a command", p.Name)
	}
	for _, arg := range p.Command {
		if strings.ContainsRune(arg, 0) {
			return fmt.Errorf("invalid NUL in project command")
		}
	}
	if strings.ContainsAny(p.EnvFile, "\x00\r\n") {
		return fmt.Errorf("invalid project environment file path")
	}
	for i, port := range p.Ports {
		if port < 1024 || slices.Contains(p.Ports[:i], port) {
			return fmt.Errorf("invalid or duplicate project port %d", port)
		}
	}
	for name, version := range p.Runtimes {
		if !InstanceID(name).Valid() {
			return fmt.Errorf("invalid runtime name %q", name)
		}
		if _, err := ParseVersion(string(version)); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	return nil
}
