package frankenphp

import (
	"github.com/kevintherm/devkit/core/boundary"
	"github.com/kevintherm/devkit/core/domain"
	"github.com/kevintherm/devkit/modules/internal/caddyfile"
)

func Service() *boundary.Service {
	return &boundary.Service{Binary: "frankenphp", DefaultPort: 8083, TLSPort: 8446, Stop: domain.Terminate, EmbeddedPHP: true,
		Plan: func(in domain.ServiceInput) (domain.ServicePlan, error) {
			return caddyfile.Plan(in, "frankenphp", true)
		},
	}
}
