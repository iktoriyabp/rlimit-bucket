package main

import (
	"testing"
	"time"
)

func TestRefillCapsAtBurst(t *testing.T) {
	limiter, clock := newTestLimiter(t, 50, 2)
	*clock = clock.Add(10 * time.Second)
	if !limiter.Allow("edge", 2) {
		t.Fatal("refilled bucket should allow a full burst")
	}
	if limiter.Allow("edge", 1) {
		t.Fatal("bucket should be empty after the burst")
	}
}

func TestRefillIgnoresBackwardsClock(t *testing.T) {
	limiter, clock := newTestLimiter(t, 5, 1)
	limiter.Allow("k", 1)
	*clock = clock.Add(-2 * time.Second)
	if limiter.Allow("k", 1) {
		t.Fatal("a backwards clock must not create tokens")
	}
	*clock = clock.Add(2 * time.Second)
	if limiter.Allow("k", 1) {
		t.Fatal("no elapsed forward time means no tokens")
	}
}
