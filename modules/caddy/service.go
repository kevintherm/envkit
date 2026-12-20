package caddy

import (
	"github.com/kevintherm/devkit/core/boundary"
	"github.com/kevintherm/devkit/core/domain"
	"github.com/kevintherm/devkit/modules/internal/caddyfile"
)

func Service() *boundary.Service {
	return &boundary.Service{Binary: "caddy", DefaultPort: 8082, TLSPort: 8445, Stop: domain.Terminate,
		Plan: func(in domain.ServiceInput) (domain.ServicePlan, error) {
			return caddyfile.Plan(in, "caddy", false)
		},
	}
}
