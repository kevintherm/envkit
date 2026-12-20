package command

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestRunner(t *testing.T) {
	ctx := context.Background()
	out, err := Runner{}.Output(ctx, "/bin/sh", "-c", "echo out; echo err >&2")
	if err != nil || string(out) != "out\n" {
		t.Fatalf("Output = %q, %v", out, err)
	}
	if _, err := (Runner{}).Output(ctx, "/bin/sh", "-c", "echo boom >&2; exit 3"); err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("failure lacks stderr: %v", err)
	}
	var buf bytes.Buffer
	if err := (Runner{}).Stream(ctx, &buf, "/bin/sh", "-c", "echo a; echo b >&2"); err != nil || buf.String() != "a\nb\n" {
		t.Fatalf("Stream = %q, %v", buf.String(), err)
	}
	if _, err := (Runner{}).Output(ctx, "sh", "-c", "true"); err == nil {
		t.Fatal("ran a relative binary")
	}
}
