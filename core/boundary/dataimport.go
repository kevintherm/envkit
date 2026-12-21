package boundary

import (
	"context"

	"github.com/kevintherm/envkit/core/domain"
)

// FlyEnvData finds FlyEnv's database data directories. It only reads them.
type FlyEnvData interface {
	DataSources(ctx context.Context) ([]domain.FlyEnvData, error)
	// InUse says why a FlyEnv server may still have src open, or returns "".
	InUse(ctx context.Context, src domain.FlyEnvData) (string, error)
}

// DataImporter copies a data directory into an empty envkit data directory
// and marks it initialized, so envkit never runs initdb over it.
type DataImporter interface {
	ImportData(ctx context.Context, src, dst string) error
}
