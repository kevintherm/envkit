package config

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/kevintherm/envkit/infra/paths"
)

func TestUpdatePreservesUnknownFieldsAndAbortsOnError(t *testing.T) {
	ctx := context.Background()
	layout := paths.Layout{Root: t.TempDir()}
	original := `{"schema":2,"modules":{"nginx":{"extra":true}},"future":{"x":1}}`
	if err := os.WriteFile(layout.Config(), []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	repo := Repo{Paths: layout}
	if err := repo.Update(ctx, func(doc map[string]json.RawMessage) error {
		doc["sites"] = json.RawMessage("[]")
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	doc, err := repo.Load(ctx)
	if err != nil || string(doc["schema"]) != "2" || doc["future"] == nil || doc["modules"] == nil {
		t.Fatalf("load = %v, %v", doc, err)
	}
	if err := repo.Update(ctx, func(doc map[string]json.RawMessage) error {
		delete(doc, "future")
		return context.Canceled
	}); err != context.Canceled {
		t.Fatalf("update error = %v", err)
	}
	doc, err = repo.Load(ctx)
	if err != nil || doc["future"] == nil {
		t.Fatalf("aborted update changed config: %v, %v", doc, err)
	}
}
