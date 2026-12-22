package inventory

import (
	"github.com/kevintherm/envkit/core/boundary"
	"github.com/kevintherm/envkit/modules/mariadb"
	"github.com/kevintherm/envkit/modules/mongodb"
)

func extended() []boundary.Module {
	return []boundary.Module{
		{Name: "python", Kind: "runtime", Phase: 7, Runtime: "python3", Formula: "python", BrewFormula: "python@3.14", NestedApps: true,
			Bins: map[string][]string{"python3": {"bin/python3", "libexec/bin/python3"}}},
		{Name: "mariadb", Kind: "service", Phase: 7, Service: mariadb.Service(), Catalog: "mariadb", Formula: "mariadb",
			InstallNeeds: []string{"mariadb-install-db"}, Bins: map[string][]string{
				"mariadbd": {"bin/mariadbd", "sbin/mariadbd", "libexec/mariadbd"}, "mariadb-install-db": {"bin/mariadb-install-db", "scripts/mariadb-install-db"},
			}},
		{Name: "mongodb", Kind: "service", Phase: 7, Service: mongodb.Service(), Catalog: "mongodb", Formula: "mongodb-community", BrewFormula: "mongodb/brew/mongodb-community", NestedApps: true,
			Bins: map[string][]string{"mongod": {"bin/mongod", "mongod"}}},
	}
}
