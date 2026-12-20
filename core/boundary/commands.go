package boundary

import (
	"context"
	"io"
)

// Commands runs an external tool directly, never through a shell.
type Commands interface {
	// Output returns stdout. A failure carries the tool's stderr.
	Output(ctx context.Context, bin string, args ...string) ([]byte, error)
	// Stream copies stdout and stderr to out, for long-running steps.
	Stream(ctx context.Context, out io.Writer, bin string, args ...string) error
}
