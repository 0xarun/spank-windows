package engine

import (
	"context"
	"log"
	"time"

	"github.com/yourname/spank-windows/internal/input"
	"github.com/yourname/spank-windows/internal/safety"
)

// Player is consumed by the detection engine.
type Player interface {
	Play() error
}

// Detector applies safety guards and forwards accepted events to audio playback.
type Detector struct {
	events    <-chan input.Event
	cooldown  *CooldownGuard
	rateLimit *safety.RateLimiter
	player    Player
}

func NewDetector(events <-chan input.Event, cooldown time.Duration, player Player) *Detector {
	return &Detector{
		events:    events,
		cooldown:  NewCooldownGuard(cooldown),
		rateLimit: safety.NewRateLimiter(3, time.Second),
		player:    player,
	}
}

func (d *Detector) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case ev, ok := <-d.events:
			if !ok {
				return
			}
			now := ev.Time
			if now.IsZero() {
				now = time.Now()
			}
			if !d.cooldown.Allow(now) || !d.rateLimit.Allow(now) {
				continue
			}
			if err := d.player.Play(); err != nil {
				log.Printf("audio playback skipped: %v", err)
			}
		}
	}
}

// PublishEvent tries to send an event without blocking.
func PublishEvent(ch chan<- input.Event, ev input.Event) {
	select {
	case ch <- ev:
	default:
	}
}
