package main

import (
	"errors"
	"testing"
	"time"
)

// newTestLimiter builds a limiter with a manually advanced clock.
func newTestLimiter(t *testing.T, rate float64, burst int) (*Limiter, *time.Time) {
	t.Helper()
	limiter, err := New(Config{Rate: rate, Burst: burst})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	clock := time.Date(2024, 3, 1, 12, 0, 0, 0, time.UTC)
	limiter.now = func() time.Time { return clock }
	return limiter, &clock
}

func TestValidate(t *testing.T) {
	bad := []Config{
		{Rate: 0, Burst: 1},
		{Rate: 1, Burst: 0},
		{Rate: -2, Burst: 5},
	}
	for _, cfg := range bad {
		if err := cfg.Validate(); !errors.Is(err, ErrInvalidConfig) {
			t.Fatalf("Validate(%+v) = %v, want ErrInvalidConfig", cfg, err)
		}
	}
	if err := (Config{Rate: 2, Burst: 3}).Validate(); err != nil {
		t.Fatalf("valid config rejected: %v", err)
	}
}

func TestBurstExhaustion(t *testing.T) {
	limiter, _ := newTestLimiter(t, 1, 3)
	for i := 0; i < 3; i++ {
		if !limiter.Allow("10.0.0.1", 1) {
			t.Fatalf("request %d should pass", i+1)
		}
	}
	if limiter.Allow("10.0.0.1", 1) {
		t.Fatal("fourth request should be rejected")
	}
}

func TestRefillOverTime(t *testing.T) {
	limiter, clock := newTestLimiter(t, 2, 4)
	if !limiter.Allow("k", 4) {
		t.Fatal("first burst should pass")
	}
	if limiter.Allow("k", 1) {
		t.Fatal("empty bucket should reject")
	}
	*clock = clock.Add(500 * time.Millisecond)
	if !limiter.Allow("k", 1) {
		t.Fatal("one token should have refilled")
	}
	if limiter.Allow("k", 1) {
		t.Fatal("only one token was earned")
	}
}

func TestKeysTrackSeparately(t *testing.T) {
	limiter, _ := newTestLimiter(t, 1, 1)
	if !limiter.Allow("a", 1) || !limiter.Allow("b", 1) {
		t.Fatal("each key starts with a full bucket")
	}
	if limiter.Allow("a", 1) {
		t.Fatal("key a should be empty while b is spent too")
	}
	if limiter.Allow("b", 1) {
		t.Fatal("key b should be empty as well")
	}
}

func TestSnapshotCounters(t *testing.T) {
	limiter, _ := newTestLimiter(t, 1, 2)
	limiter.Allow("zeta", 1)
	limiter.Allow("zeta", 1)
	limiter.Allow("zeta", 1)
	limiter.Allow("alpha", 1)

	stats := limiter.Snapshot()
	if len(stats) != 2 {
		t.Fatalf("got %d stats, want 2", len(stats))
	}
	if stats[0].Key != "alpha" || stats[1].Key != "zeta" {
		t.Fatalf("stats not sorted by key: %+v", stats)
	}
	if stats[1].Allowed != 2 || stats[1].Rejected != 1 {
		t.Fatalf("unexpected counters: %+v", stats[1])
	}
}

func TestReset(t *testing.T) {
	limiter, _ := newTestLimiter(t, 1, 1)
	limiter.Allow("k", 1)
	limiter.Allow("k", 1)
	limiter.Reset("k")
	if !limiter.Allow("k", 1) {
		t.Fatal("reset key should get a fresh bucket")
	}
	if got := len(limiter.Snapshot()); got != 1 {
		t.Fatalf("got %d keys after reset, want 1", got)
	}
}
