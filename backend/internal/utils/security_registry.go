package utils

import (
	"context"
	"sync"
	"time"
)

type AktorState string

const (
	StateNormal       AktorState = "NORMAL"
	StateSuspicious   AktorState = "SUSPICIOUS"
	StateShadowbanned AktorState = "SHADOWBANNED"
)

type AktorSecurityProfile struct {
	ActorID      string
	StrikeCount  int
	LastStrike   time.Time
	CurrentState AktorState
	mu           sync.Mutex
}

type GlobalSecurityRegistry struct {
	registry sync.Map
}

var SecRegistry = &GlobalSecurityRegistry{}

func (g *GlobalSecurityRegistry) TrackAndEvaluateStrike(actorID string) (AktorState, int) {
	now := NowUTC()
	val, _ := g.registry.LoadOrStore(actorID, &AktorSecurityProfile{
		ActorID:      actorID,
		StrikeCount:  0,
		LastStrike:   now,
		CurrentState: StateNormal,
	})

	profile := val.(*AktorSecurityProfile)

	profile.mu.Lock()
	defer profile.mu.Unlock()

	profile.StrikeCount++
	profile.LastStrike = NowUTC()

	if profile.StrikeCount >= 4 {
		profile.CurrentState = StateShadowbanned
	} else if profile.StrikeCount > 0 {
		profile.CurrentState = StateSuspicious
	}

	return profile.CurrentState, profile.StrikeCount
}

func (g *GlobalSecurityRegistry) GetAktorState(actorID string) AktorState {
	val, exists := g.registry.Load(actorID)
	if !exists {
		return StateNormal
	}

	profile := val.(*AktorSecurityProfile)

	profile.mu.Lock()
	defer profile.mu.Unlock()

	return profile.CurrentState
}

func TarpitActor(ctx context.Context, strikeCount int) {
	if strikeCount <= 0 {
		return
	}

	delaySeconds := strikeCount
	if delaySeconds > 5 {
		delaySeconds = 5
	}

	timer := time.NewTimer(time.Duration(delaySeconds) * time.Second)
	defer timer.Stop()

	select {
	case <-timer.C:
	case <-ctx.Done():
	}
}
