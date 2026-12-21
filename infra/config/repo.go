package config

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/kevintherm/envkit/infra/paths"
	"github.com/kevintherm/envkit/infra/state"
)

type Repo struct {
	Paths paths.Layout
}

func (r Repo) Load(ctx context.Context) (map[string]json.RawMessage, error) {
	root, err := r.Paths.Open(ctx, false)
	if errors.Is(err, fs.ErrNotExist) {
		return defaults(), nil
	}
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return load(root, filepath.Base(r.Paths.Config()))
}

func (r Repo) Update(ctx context.Context, update func(map[string]json.RawMessage) error) error {
	root, err := r.Paths.Open(ctx, true)
	if err != nil {
		return err
	}
	defer root.Close()
	name := filepath.Base(r.Paths.Config())
	lock, err := state.Lock(ctx, root, name+".lock")
	if err != nil {
		return err
	}
	defer lock.Close()
	doc, err := load(root, name)
	if err != nil {
		return err
	}
	if err := update(doc); err != nil {
		return err
	}
	if err := validate(doc); err != nil {
		return err
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	return state.Replace(ctx, root, name, append(data, '\n'))
}

func load(root *os.Root, name string) (map[string]json.RawMessage, error) {
	data, err := root.ReadFile(name)
	if errors.Is(err, fs.ErrNotExist) {
		return defaults(), nil
	}
	if err != nil {
		return nil, err
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("decode %s: %w", name, err)
	}
	return doc, validate(doc)
}

func validate(doc map[string]json.RawMessage) error {
	var schema int
	if err := json.Unmarshal(doc["schema"], &schema); err != nil || schema < 1 {
		return fmt.Errorf("config requires a positive integer schema")
	}
	return nil
}

func defaults() map[string]json.RawMessage {
	return map[string]json.RawMessage{"schema": json.RawMessage("1")}
}
