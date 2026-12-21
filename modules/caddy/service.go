package caddy

import (
	"github.com/kevintherm/envkit/core/boundary"
	"github.com/kevintherm/envkit/core/domain"
	"github.com/kevintherm/envkit/modules/internal/caddyfile"
)

func Service() *boundary.Service {
	return &boundary.Service{Binary: "caddy", DefaultPort: 8082, TLSPort: 8445, Stop: domain.Terminate,
		Plan: func(in domain.ServiceInput) (domain.ServicePlan, error) {
			return caddyfile.Plan(in, "caddy", false)
		},
	}
}
