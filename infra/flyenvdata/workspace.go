package flyenvdata

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/kevintherm/envkit/core/domain"
)

func ReadWorkspace(ctx context.Context, path string) (domain.FlyEnvWorkspace, error) {
	var data domain.FlyEnvWorkspace
	if err := ctx.Err(); err != nil {
		return data, err
	}
	const limit = 4 << 20
	info, err := os.Stat(path)
	if err != nil {
		return data, err
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return data, fmt.Errorf("FlyEnv manifest must be a regular file no larger than 4 MiB")
	}
	file, err := os.Open(path)
	if err != nil {
		return data, err
	}
	defer file.Close()
	dec := json.NewDecoder(io.LimitReader(file, limit))
	if err := dec.Decode(&data); err != nil {
		return data, err
	}
	if err := dec.Decode(new(json.RawMessage)); err != io.EOF {
		return data, fmt.Errorf("unexpected extra FlyEnv manifest data")
	}
	return data, nil
}
