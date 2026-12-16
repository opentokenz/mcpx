package mcpproxy

import (
	"context"
	"errors"
	"testing"
	"time"

	"mcpx/internal/config"
)

func TestServerTimeoutUsesConfiguredSeconds(t *testing.T) {
	const fallback = 30 * time.Second
	for _, tc := range []struct {
		name       string
		timeoutSec int
		want       time.Duration
	}{
		{name: "unset", timeoutSec: 0, want: fallback},
		{name: "negative", timeoutSec: -5, want: fallback},
		{name: "configured", timeoutSec: 600, want: 600 * time.Second},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := serverTimeout(config.MCPServer{TimeoutSec: tc.timeoutSec}, fallback)
			if got != tc.want {
				t.Fatalf("serverTimeout(%d) = %v, want %v", tc.timeoutSec, got, tc.want)
			}
		})
	}
}

func TestClientSessionAppliesServerCallTimeout(t *testing.T) {
	srv := slowUpstreamServer(t)
	srv.TimeoutSec = 1

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	session, err := OpenClientSession(ctx, srv, nil)
	if err != nil {
		t.Fatalf("connect upstream: %v", err)
	}
	defer session.Close()

	started := time.Now()
	_, err = session.CallTool(ctx, "sleep_tool", map[string]any{"seconds": 5}, nil)
	if err == nil {
		t.Fatal("tools/call succeeded despite the 1s per-server timeout")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("tools/call error = %v, want deadline exceeded", err)
	}
	if elapsed := time.Since(started); elapsed > 4*time.Second {
		t.Fatalf("tools/call returned after %v, want the 1s per-server timeout", elapsed)
	}
}

func TestOpenClientSessionAppliesServerConnectTimeout(t *testing.T) {
	srv := silentUpstreamServer(t)
	srv.TimeoutSec = 1

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	started := time.Now()
	session, err := OpenClientSession(ctx, srv, nil)
	if err == nil {
		session.Close()
		t.Fatal("connect succeeded against an upstream that never answers initialize")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("connect error = %v, want deadline exceeded", err)
	}
	if elapsed := time.Since(started); elapsed > 4*time.Second {
		t.Fatalf("connect returned after %v, want the 1s per-server timeout", elapsed)
	}
}
