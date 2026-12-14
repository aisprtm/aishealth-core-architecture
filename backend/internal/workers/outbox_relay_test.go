package workers

import (
	"context"
	"testing"
	"time"
)

func TestStartOutboxRelayNilGuards(t *testing.T) {
	// Ensures StartOutboxRelay exits cleanly instead of panicking on nil dependencies.
	StartOutboxRelay(context.Background(), nil, nil)
}

func TestWaitForOutboxRelayContext(t *testing.T) {
	t.Run("returns false immediately when context is canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		if waitForOutboxRelayContext(ctx, 5*time.Second) {
			t.Fatal("expected false on canceled context")
		}
	})

	t.Run("returns true when timer completes normally", func(t *testing.T) {
		ctx := context.Background()
		if !waitForOutboxRelayContext(ctx, 10*time.Millisecond) {
			t.Fatal("expected true after timer elapsed")
		}
	})
}
