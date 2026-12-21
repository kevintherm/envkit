package boundary

import (
	"context"
	"fmt"
	"slices"

	"github.com/kevintherm/envkit/core/domain"
)

type Module struct {
	Name  string `json:"name"`
	Kind  string `json:"kind"`
	Phase int    `json:"phase"`

	Service      *Service            `json:"-"`
	Runtime      string              `json:"-"`
	RuntimeHome  string              `json:"-"`
	AppDir       string              `json:"-"`
	NestedApps   bool                `json:"-"`
	Builtin      string              `json:"-"`
	LibraryDirs  []string            `json:"-"`
	Catalog      string              `json:"-"`
	BrewFormula  string              `json:"-"`
	Formula      string              `json:"-"`
	Prefixes     []string            `json:"-"`
	Bins         map[string][]string `json:"-"`
	InstallNeeds []string            `json:"-"`
}

type Registry struct {
	modules []Module
}

func NewRegistry(modules []Module) Registry {
	return Registry{modules: slices.Clone(modules)}
}

func (r Registry) List() []Module { return slices.Clone(r.modules) }

func (r Registry) Lookup(name string) (Module, error) {
	for _, m := range r.modules {
		if m.Name == name {
			return m, nil
		}
	}
	return Module{}, fmt.Errorf("%w %q", domain.ErrUnknownModule, name)
}

type Discovery interface {
	Installed(context.Context, Module) ([]domain.Install, error)
}

type Catalog interface {
	Versions(context.Context, Module) ([]domain.Release, error)
}
