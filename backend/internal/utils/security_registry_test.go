package utils

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestGlobalSecurityRegistryEscalation(t *testing.T) {
	reg := &GlobalSecurityRegistry{}
	actor := "actor-test-001"

	if state := reg.GetAktorState(actor); state != StateNormal {
		t.Fatalf("expected initial state NORMAL, got %s", state)
	}

	for i := 1; i <= 3; i++ {
		state, count := reg.TrackAndEvaluateStrike(actor)
		if count != i {
			t.Fatalf("expected strike count %d, got %d", i, count)
		}
		if state != StateSuspicious {
			t.Fatalf("expected state SUSPICIOUS at strike %d, got %s", i, state)
		}
	}

	state, count := reg.TrackAndEvaluateStrike(actor)
	if count != 4 || state != StateShadowbanned {
		t.Fatalf("expected SHADOWBANNED at strike 4, got state=%s count=%d", state, count)
	}
}

func TestGlobalSecurityRegistryConcurrency(t *testing.T) {
	reg := &GlobalSecurityRegistry{}
	actor := "actor-concurrent-001"
	const workers = 25

	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			reg.TrackAndEvaluateStrike(actor)
		}()
	}
	wg.Wait()

	if state := reg.GetAktorState(actor); state != StateShadowbanned {
		t.Fatalf("expected SHADOWBANNED after %d concurrent strikes, got %s", workers, state)
	}
}

func TestTarpitActorContextCancellation(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()

	start := time.Now()
	TarpitActor(ctx, 5)
	elapsed := time.Since(start)

	if elapsed > 500*time.Millisecond {
		t.Fatalf("expected TarpitActor to abort promptly on context cancellation, took %v", elapsed)
	}
}
