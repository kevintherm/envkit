package usecase

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/kevintherm/devkit/core/boundary"
)

func decodeField[T any](raw json.RawMessage) (map[string]T, error) {
	data := make(map[string]T)
	if len(raw) != 0 {
		if err := json.Unmarshal(raw, &data); err != nil {
			return nil, err
		}
	}
	if data == nil {
		data = make(map[string]T)
	}
	return data, nil
}

func updateField[T any](ctx context.Context, repo boundary.ConfigRepo, field string, update func(map[string]T) error) error {
	return repo.Update(ctx, func(doc map[string]json.RawMessage) error {
		entries, err := decodeField[T](doc[field])
		if err != nil {
			return fmt.Errorf("decode %s: %w", field, err)
		}
		if err := update(entries); err != nil {
			return err
		}
		doc[field], err = json.Marshal(entries)
		return err
	})
}
