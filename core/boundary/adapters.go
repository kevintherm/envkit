package boundary

import (
	"context"
	"encoding/json"

	"github.com/kevintherm/envkit/core/domain"
)

type ProcessRunner interface {
	Start(context.Context, domain.ProcessSpec) (domain.Status, error)
	Status(context.Context, domain.InstanceID) (domain.Status, error)
	Stop(context.Context, domain.InstanceID, domain.Signal) error
}

type ProcessReloader interface {
	Reload(context.Context, domain.InstanceID) error
}

type PortProbe interface {
	Check(context.Context, domain.PortSpec) error
}

type ConfigRepo interface {
	Load(context.Context) (map[string]json.RawMessage, error)
	Update(context.Context, func(map[string]json.RawMessage) error) error
}
