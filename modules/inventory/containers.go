package inventory

import "github.com/kevintherm/devkit/core/boundary"

// containers lists the P6 podman tool. devkit drives the user's podman CLI;
// FlyEnv used podman from PATH as well.
func containers() []boundary.Module {
	return []boundary.Module{
		{Name: "podman", Kind: "tool", Phase: 6, Formula: "podman",
			Bins: map[string][]string{"podman": {"bin/podman"}}},
	}
}
