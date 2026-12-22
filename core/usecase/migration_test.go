package usecase

import (
	"context"
	"reflect"
	"testing"

	"github.com/kevintherm/envkit/core/boundary"
	"github.com/kevintherm/envkit/core/domain"
)

func TestFlyEnvWorkspacePreviewAndImport(t *testing.T) {
	ctx := context.Background()
	repo := &memConfig{}
	services := Services{Config: repo, Registry: boundary.NewRegistry([]boundary.Module{
		{Name: "node", Runtime: "node"}, {Name: "redis", Service: &boundary.Service{}},
	})}
	workspace := domain.FlyEnvWorkspace{
		Projects: []domain.FlyEnvProject{{ID: "web", Path: "/src/web", Module: "nodejs", Version: "22.4.0", RunCommand: `npm run dev -- "two words"`, IsService: true, ProjectPort: 5173}},
		Groups: []domain.FlyEnvGroup{{Name: "Dev Stack", ContinueOnFailure: true, Items: []domain.FlyEnvGroupItem{
			{Type: "service-version", Module: "redis", VersionPath: "/opt/homebrew/Cellar/redis/8.0.4"},
			{Type: "language-project", Module: "nodejs", ProjectID: "web"},
		}}},
	}
	preview, err := services.MigrateFlyEnv(ctx, Sites{}, workspace, false)
	if err != nil || len(preview) != 2 || preview[1].Status != "ready" || len(repo.doc) != 0 {
		t.Fatalf("preview = %+v, config = %v, err = %v", preview, repo.doc, err)
	}
	if _, err := services.MigrateFlyEnv(ctx, Sites{}, workspace, true); err != nil {
		t.Fatal(err)
	}
	p, err := services.Project(ctx, "node-web")
	if err != nil || p.Runtimes["node"] != "22.4.0" || !reflect.DeepEqual(p.Command, []string{"npm", "run", "dev", "--", "two words"}) {
		t.Fatalf("project = %+v, err = %v", p, err)
	}
	groups, err := services.Groups(ctx)
	want := []domain.InstanceID{"redis@8.0.4", "project:node-web"}
	if err != nil || len(groups) != 1 || !reflect.DeepEqual(groups[0].Instances, want) || !groups[0].ContinueOnFailure {
		t.Fatalf("groups = %+v, err = %v", groups, err)
	}
}

func TestWorkspaceCommandRequiresManualTranslationForShellOperations(t *testing.T) {
	for _, command := range []string{`echo "$TOKEN"`, `go build && ./api`, `PORT=5000 npm run dev`, `echo *.go`, `echo > file`, `bash -lc 'npm run dev'`} {
		if _, err := commandWords(command); err == nil {
			t.Errorf("translated shell command %q", command)
		}
	}
}
