package audio

import (
	"errors"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/faiface/beep"
	"github.com/faiface/beep/effects"
	"github.com/faiface/beep/speaker"
	"github.com/faiface/beep/wav"
	"github.com/yourname/spank-windows/internal/safety"
)

// Player preloads wav audio and plays safely with concurrency limits.
type Player struct {
	buffer    *beep.Buffer
	format    beep.Format
	volume    float64
	playSem   chan struct{}
	available atomic.Bool
	initOnce  sync.Once
	initErr   error
}

func NewPlayer(path string, requestedVolume float64) (*Player, error) {
	p := &Player{
		volume:  safety.ClampVolume(requestedVolume),
		playSem: make(chan struct{}, 2),
	}

	f, err := os.Open(path)
	if err != nil {
		return p, fmt.Errorf("open wav: %w", err)
	}
	defer f.Close()

	streamer, format, err := wav.Decode(f)
	if err != nil {
		return p, fmt.Errorf("decode wav: %w", err)
	}
	defer streamer.Close()

	p.format = format
	p.buffer = beep.NewBuffer(format)
	p.buffer.Append(streamer)
	p.available.Store(true)
	return p, nil
}

func (p *Player) initSpeaker() error {
	p.initOnce.Do(func() {
		if !p.available.Load() {
			p.initErr = errors.New("sound asset unavailable")
			return
		}
		p.initErr = speaker.Init(p.format.SampleRate, p.format.SampleRate.N(time.Second/20))
	})
	return p.initErr
}

func (p *Player) Play() error {
	if !p.available.Load() {
		return errors.New("sound playback disabled: missing or invalid asset")
	}
	if err := p.initSpeaker(); err != nil {
		return err
	}
	select {
	case p.playSem <- struct{}{}:
	default:
		return nil
	}

	stream := p.buffer.Streamer(0, p.buffer.Len())
	limited := newSoftLimiter(stream, 0.8)
	vol := &effects.Volume{Streamer: limited, Base: 2, Volume: p.volume - 1, Silent: false}
	speaker.Play(beep.Seq(vol, beep.Callback(func() { <-p.playSem })))
	return nil
}
