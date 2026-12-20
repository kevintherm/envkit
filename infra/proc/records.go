package proc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/kevintherm/devkit/core/domain"
	"github.com/kevintherm/devkit/infra/paths"
)

type Runner struct {
	Paths paths.Layout
	// Elevate runs a command through sudo after telling the user why. Only
	// services with a ProcessSpec.Elevation use it.
	Elevate func(ctx context.Context, reason string, args ...string) error
}

type record struct {
	PID     int
	Started string
	Marker  string
	// Elevated marks a root process: devkit signals it through sudo.
	Elevated bool `json:",omitempty"`
}

func (r Runner) open(ctx context.Context, id domain.InstanceID, create bool) (*os.Root, error) {
	if !id.Valid() {
		return nil, fmt.Errorf("invalid instance ID %q", id)
	}
	root, err := r.Paths.Open(ctx, create)
	if err != nil {
		return nil, err
	}
	run := filepath.Base(r.Paths.Run())
	if create {
		if err := root.MkdirAll(run, 0700); err != nil {
			root.Close()
			return nil, err
		}
	}
	dir, err := root.OpenRoot(run)
	root.Close()
	return dir, err
}

func readRecord(dir *os.Root, name string) (record, error) {
	var rec record
	data, err := dir.ReadFile(name)
	if err != nil {
		return rec, err
	}
	if err := json.Unmarshal(data, &rec); err != nil {
		return rec, fmt.Errorf("decode %s: %w", name, err)
	}
	if rec.PID < 2 || rec.Started == "" || rec.Marker == "" {
		return rec, fmt.Errorf("invalid process record %s", name)
	}
	return rec, nil
}

func (r Runner) Status(ctx context.Context, id domain.InstanceID) (domain.Status, error) {
	result := domain.Status{Instance: id, State: "stopped"}
	dir, err := r.open(ctx, id, false)
	if errors.Is(err, fs.ErrNotExist) {
		return result, nil
	}
	if err != nil {
		result.State = domain.Unknown
		return result, err
	}
	defer dir.Close()
	rec, err := readRecord(dir, filepath.Base(r.Paths.PidFile(string(id))))
	if errors.Is(err, fs.ErrNotExist) {
		return result, nil
	}
	var running bool
	if err == nil {
		running, err = r.verify(ctx, rec)
	}
	if err != nil {
		result.State = domain.Unknown
	}
	if running {
		result.State, result.PID = "running", rec.PID
	}
	return result, err
}
