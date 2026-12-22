package boundary

import (
	"context"

	"github.com/kevintherm/envkit/core/domain"
)

type Service struct {
	Binary        string
	DefaultPort   uint16
	TLSPort       uint16
	MultiVersion  bool
	EmbeddedPHP   bool
	RootConfig    bool
	ProjectConfig bool
	// Ports names extra listeners and their defaults, settable as ports.<name>.
	Ports map[string]uint16
	// Hosts asks for every configured site hostname in ServiceInput.Hosts.
	Hosts bool
	// FTPAccounts asks for the virtual FTP users in ServiceInput.FTPAccounts.
	FTPAccounts bool
	// MajorData keys data by major version only, for servers whose second
	// version number is a patch release (PostgreSQL 10 and later).
	MajorData bool
	Stop      domain.Signal
	Plan      func(domain.ServiceInput) (domain.ServicePlan, error)
}

type ServiceFiles interface {
	// Paths keys the data directory by dataKey; see usecase.dataKey.
	Paths(id domain.InstanceID, dataKey string) domain.ServicePaths
	WithLock(context.Context, domain.InstanceID, func() error) error
	Prepare(context.Context, domain.ServicePlan) error
	UpdateConfig(context.Context, domain.ServicePlan, func(changed bool) error) error
	ProjectConfig(context.Context, string) ([]byte, error)
	LogTail(context.Context, domain.InstanceID, int) (string, error)
}

type Readiness interface {
	Wait(context.Context, domain.ServicePlan, func(context.Context) error) error
}

type SiteImporter interface {
	Sites(context.Context) ([]domain.Site, error)
}

type CertificateAuthority interface {
	Init(context.Context) (string, error)
	Issue(context.Context, domain.Site) (string, error)
}

// Provisioner prepares remote state before a service starts and returns
// environment variables for the process. Implementations live in usecase.
type Provisioner interface {
	Provision(context.Context, domain.ServiceInput) (map[string]string, error)
}

// ExternalIssuer issues a site certificate with an external tool binary and
// returns the path of a combined certificate and key PEM under envkit state.
type ExternalIssuer interface {
	Issue(ctx context.Context, bin string, site domain.Site) (string, error)
	Root(ctx context.Context, bin string) (string, error)
}
