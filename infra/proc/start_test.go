package proc

import (
	"context"
	"testing"
	"time"
)

func TestAwaitMarkerDuringCommandTitleChange(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	const marker = "/envkit/server/nginx/nginx.conf"
	var reads int
	got, err := awaitMarker(ctx, 42, marker, func(context.Context, int) (snapshot, error) {
		reads++
		if reads == 1 {
			return snapshot{started: "start", command: "nginx: master process"}, nil
		}
		return snapshot{started: "start", command: "nginx: master process /bin/nginx -c " + marker}, nil
	})
	if err != nil || !hasMarker(got.command, marker) || reads != 2 {
		t.Fatalf("snapshot = %+v, error = %v, reads = %d", got, err, reads)
	}
}
