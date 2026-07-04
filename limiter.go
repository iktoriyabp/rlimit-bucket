package main

import (
	"errors"
	"sort"
	"sync"
	"time"
)

// Config controls the token bucket shared by every tracked key.
type Config struct {
	Rate  float64
	Burst int
}

// ErrInvalidConfig is returned when rate or burst cannot be used.
var ErrInvalidConfig = errors.New("rate must be positive and burst must be at least one")

// Validate reports whether the configuration can build a limiter.
func (c Config) Validate() error {
	if c.Rate <= 0 || c.Burst < 1 {
		return ErrInvalidConfig
	}
	return nil
}

type bucket struct {
	tokens   float64
	last     time.Time
	allowed  int64
	rejected int64
}

// KeyStat is a point in time view of one tracked key.
type KeyStat struct {
	Key      string  `json:"key"`
	Tokens   float64 `json:"tokens"`
	Allowed  int64   `json:"allowed"`
	Rejected int64   `json:"rejected"`
}

// Limiter keeps an independent token bucket per key.
type Limiter struct {
	mu      sync.Mutex
	cfg     Config
	buckets map[string]*bucket
	now     func() time.Time
}

// New builds a limiter that refills at cfg.Rate tokens per second.
func New(cfg Config) (*Limiter, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &Limiter{
		cfg:     cfg,
		buckets: make(map[string]*bucket),
		now:     time.Now,
	}, nil
}

// refill adds the tokens earned since the last touch, capped at the burst size.
func (l *Limiter) refill(b *bucket, now time.Time) {
	elapsed := now.Sub(b.last).Seconds()
	if elapsed <= 0 {
		return
	}
	b.tokens += elapsed * l.cfg.Rate
	if max := float64(l.cfg.Burst); b.tokens > max {
		b.tokens = max
	}
	b.last = now
}

// bucketFor returns the bucket for key, creating a full one on first use.
func (l *Limiter) bucketFor(key string, now time.Time) *bucket {
	b, ok := l.buckets[key]
	if !ok {
		b = &bucket{tokens: float64(l.cfg.Burst), last: now}
		l.buckets[key] = b
	}
	return b
}

// Allow takes cost tokens from key and reports whether the request passed.
// Non-positive costs are treated as a single token.
func (l *Limiter) Allow(key string, cost float64) bool {
	if cost <= 0 {
		cost = 1
	}
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	b := l.bucketFor(key, now)
	l.refill(b, now)

	if b.tokens+1e-9 >= cost {
		b.tokens -= cost
		b.allowed++
		return true
	}
	b.rejected++
	return false
}

// Reset drops the state for one key.
func (l *Limiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.buckets, key)
}

// Snapshot returns per key counters sorted by key name.
func (l *Limiter) Snapshot() []KeyStat {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	stats := make([]KeyStat, 0, len(l.buckets))
	for key, b := range l.buckets {
		l.refill(b, now)
		stats = append(stats, KeyStat{
			Key:      key,
			Tokens:   b.tokens,
			Allowed:  b.allowed,
			Rejected: b.rejected,
		})
	}
	sort.Slice(stats, func(i, j int) bool { return stats[i].Key < stats[j].Key })
	return stats
}
