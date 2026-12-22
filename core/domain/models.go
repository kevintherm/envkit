package domain

import (
	"errors"
	"regexp"
	"time"
)

type InstanceID string

func (id InstanceID) Valid() bool {
	ok, _ := regexp.MatchString(`^[a-z0-9][a-z0-9.-]{0,95}$`, string(id))
	return ok
}

type Install struct {
	Module  string            `json:"module"`
	Version Version           `json:"version"`
	Root    string            `json:"root"`
	Source  string            `json:"source"`
	Bins    map[string]string `json:"bins"`
	Library string            `json:"-"`
}

type Release struct {
	Version Version `json:"version"`
	URL     string  `json:"url"`
}

type Site struct {
	Domain       string      `json:"domain"`
	Server       string      `json:"server,omitempty"`
	Aliases      []string    `json:"aliases,omitempty"`
	DocumentRoot string      `json:"document_root"`
	PHP          Version     `json:"php,omitempty"`
	TLS          bool        `json:"tls"`
	CA           string      `json:"ca,omitempty"`
	Dev          *DevProject `json:"dev,omitempty"`
	Proxy        []ProxyRule `json:"proxy,omitempty"`
	Services     []string    `json:"services,omitempty"`
}

type Group struct {
	Name              string       `json:"name"`
	Instances         []InstanceID `json:"instances"`
	ContinueOnFailure bool         `json:"continue_on_failure,omitempty"`
}

type PortSpec struct {
	Network string `json:"network"`
	Host    string `json:"host"`
	Port    uint16 `json:"port"`
}

type ProcessSpec struct {
	ID     InstanceID
	Bin    string
	Args   []string
	Marker string
	Env    map[string]string
	// Elevation, when set, starts the binary through sudo. The binary must
	// daemonize and write its PID to Elevation.PIDFile.
	Elevation *Elevation
}

type Elevation struct {
	// Reason tells the user why sudo is needed.
	Reason  string
	PIDFile string
}

type Signal string

const (
	Terminate Signal = "TERM"
	Interrupt Signal = "INT"
	Quit      Signal = "QUIT"
)

const StopTimeout = 10 * time.Second

type Status struct {
	Instance InstanceID `json:"instance"`
	State    string     `json:"state"`
	PID      int        `json:"pid,omitempty"`
}

type Outcome struct {
	State  string `json:"state"`
	Reason string `json:"reason,omitempty"`
}

const (
	OK      = "ok"
	Failed  = "failed"
	Skipped = "skipped"
	Unknown = "unknown"
)

var (
	ErrAlreadyRunning = errors.New("already running")
	ErrPortInUse      = errors.New("port in use")
	ErrNotOwned       = errors.New("process ownership could not be verified")
	ErrNotInstalled   = errors.New("module is not installed")
	ErrUnknownModule  = errors.New("unknown module")
)
