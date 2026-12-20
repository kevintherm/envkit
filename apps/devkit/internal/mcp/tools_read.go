package mcp

import (
	"context"
	"encoding/json"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type moduleArg struct {
	Module string `json:"module" jsonschema:"devkit module name, such as nginx or php"`
}

type optionalModule struct {
	Module string `json:"module,omitempty" jsonschema:"devkit module name; omit for all modules"`
}

type versionsArg struct {
	Module string `json:"module" jsonschema:"devkit module name"`
	Online bool   `json:"online,omitempty" jsonschema:"list versions available to download instead of installed ones"`
}

type keyArg struct {
	Key string `json:"key" jsonschema:"config key such as nginx.port or mailpit.ports.smtp"`
}

type machineArg struct {
	Machine string `json:"machine,omitempty" jsonschema:"podman machine; omit for podman's default connection"`
}

type none struct{}

func addReadTools(s *sdk.Server, d Deps) {
	read := func(name, description string) *sdk.Tool {
		return &sdk.Tool{Name: name, Description: description, Annotations: readOnly}
	}
	sdk.AddTool(s, read("modules", "List the modules devkit supports"), handler(func(context.Context, none) (any, error) {
		return d.Inventory.Modules(), nil
	}))
	sdk.AddTool(s, read("status", "Show installs and running instances per module"),
		handler(func(ctx context.Context, in optionalModule) (any, error) { return d.Inventory.Status(ctx, in.Module) }))
	sdk.AddTool(s, read("versions", "List installed or downloadable versions of a module"),
		handler(func(ctx context.Context, in versionsArg) (any, error) {
			if in.Online {
				return d.Inventory.Online(ctx, in.Module)
			}
			return d.Inventory.Installed(ctx, in.Module)
		}))
	sdk.AddTool(s, read("sites", "List configured sites (virtual hosts)"), handler(func(ctx context.Context, _ none) (any, error) {
		return d.Sites.List(ctx)
	}))
	sdk.AddTool(s, read("groups", "List startup groups"), handler(func(ctx context.Context, _ none) (any, error) {
		return d.Services.Groups(ctx)
	}))
	sdk.AddTool(s, read("config_get", "Read a devkit config value"), handler(func(ctx context.Context, in keyArg) (any, error) {
		value, err := d.Services.ConfigValue(ctx, in.Key)
		if err != nil {
			return nil, err
		}
		return json.RawMessage(value), nil
	}))
	sdk.AddTool(s, read("runtime_env", "Show the binary paths and environment for a runtime"),
		handler(func(ctx context.Context, in moduleArg) (any, error) {
			return d.Services.RuntimeEnvironment(ctx, in.Module)
		}))
	sdk.AddTool(s, read("ftp_users", "List FTP users and their directories"), handler(func(ctx context.Context, _ none) (any, error) {
		accounts, err := d.FTP.Accounts(ctx)
		rows := make([]map[string]string, len(accounts))
		for i, a := range accounts {
			rows[i] = map[string]string{"user": a.User, "dir": a.Dir}
		}
		return rows, err
	}))
	sdk.AddTool(s, read("podman_machines", "List Podman machines"), handler(func(ctx context.Context, _ none) (any, error) {
		return d.Podman.Machines(ctx)
	}))
	sdk.AddTool(s, read("podman_containers", "List Podman containers"), handler(func(ctx context.Context, in machineArg) (any, error) {
		return d.Podman.Containers(ctx, in.Machine)
	}))
	sdk.AddTool(s, read("podman_images", "List Podman images"), handler(func(ctx context.Context, in machineArg) (any, error) {
		return d.Podman.Images(ctx, in.Machine)
	}))
}
