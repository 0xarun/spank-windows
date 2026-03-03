package engine

import (
	"sync"
	"time"
)

// CooldownGuard ensures a minimum duration between accepted events.
type CooldownGuard struct {
	mu       sync.Mutex
	lastFire time.Time
	cooldown time.Duration
}

func NewCooldownGuard(cooldown time.Duration) *CooldownGuard {
	return &CooldownGuard{cooldown: cooldown}
}

func (c *CooldownGuard) Allow(now time.Time) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.lastFire.IsZero() && now.Sub(c.lastFire) < c.cooldown {
		return false
	}
	c.lastFire = now
	return true
}
