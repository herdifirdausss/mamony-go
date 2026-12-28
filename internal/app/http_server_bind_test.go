package app

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestRunReportsBindConflict(t *testing.T) {
	t.Parallel()

	const ephemeral = "127.0.0.1:0"
	// Hold the OS-assigned port throughout the test to make the conflict
	// deterministic without relying on fixed ports or timing.
	occupied, err := net.Listen("tcp4", ephemeral)
	if err != nil {
		t.Fatalf("occupy loopback port: %v", err)
	}
	t.Cleanup(func() {
		if err := occupied.Close(); err != nil {
			t.Error(err)
		}
	})
	addr := occupied.Addr().String()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	for _, tc := range []struct {
		listener string
		cfg      Config
	}{
		{"public", Config{PublicAddr: addr, PrivateAddr: ephemeral}},
		{"private", Config{PublicAddr: ephemeral, PrivateAddr: addr}},
	} {
		t.Run(tc.listener, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()

			err := Run(ctx, logger, tc.cfg)
			if !errors.Is(err, syscall.EADDRINUSE) {
				t.Fatalf("Run error = %v, want address already in use", err)
			}
			if prefix := "bind " + tc.listener + ": "; !strings.HasPrefix(err.Error(), prefix) {
				t.Fatalf("Run error = %v, want %q prefix", err, prefix)
			}
		})
	}
}
