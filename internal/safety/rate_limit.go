package safety

import (
	"sync"
	"time"
)

// RateLimiter enforces a max number of allowed events in a sliding second.
type RateLimiter struct {
	mu     sync.Mutex
	window []time.Time
	max    int
	span   time.Duration
}

func NewRateLimiter(max int, span time.Duration) *RateLimiter {
	return &RateLimiter{
		window: make([]time.Time, 0, max),
		max:    max,
		span:   span,
	}
}

func (r *RateLimiter) Allow(now time.Time) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	cutoff := now.Add(-r.span)
	idx := 0
	for idx < len(r.window) && r.window[idx].Before(cutoff) {
		idx++
	}
	if idx > 0 {
		r.window = append(r.window[:0], r.window[idx:]...)
	}
	if len(r.window) >= r.max {
		return false
	}
	r.window = append(r.window, now)
	return true
}
