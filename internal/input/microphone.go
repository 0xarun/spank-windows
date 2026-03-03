package input

import (
	"errors"
	"math"
	"sync"
	"sync/atomic"
	"time"
)

type sampleReader interface {
	Open() error
	Read([]float32) error
	Close() error
}

// MicrophoneInput reads PCM samples and emits impact events.
type MicrophoneInput struct {
	Sensitivity float64
	DeviceIndex int

	reader sampleReader
	buf    []float32

	stopCh  chan struct{}
	doneCh  chan struct{}
	started atomic.Bool
	once    sync.Once
}

func NewMicrophoneInput(sensitivity float64, deviceIndex int) *MicrophoneInput {
	return &MicrophoneInput{
		Sensitivity: sensitivity,
		DeviceIndex: deviceIndex,
		buf:         make([]float32, 256),
		stopCh:      make(chan struct{}),
		doneCh:      make(chan struct{}),
	}
}

func (m *MicrophoneInput) Start(out chan<- Event) error {
	if !m.started.CompareAndSwap(false, true) {
		return errors.New("microphone input already started")
	}
	if m.reader == nil {
		m.reader = newPortAudioReader(m.DeviceIndex, len(m.buf))
	}
	if err := m.reader.Open(); err != nil {
		m.started.Store(false)
		return err
	}

	go func() {
		defer close(m.doneCh)
		defer m.reader.Close()

		baseline := 0.01
		alpha := 0.05
		lastFire := time.Time{}
		rateLimiter := 0
		secBucket := time.Now().Unix()

		for {
			select {
			case <-m.stopCh:
				return
			default:
			}

			if err := m.reader.Read(m.buf); err != nil {
				time.Sleep(20 * time.Millisecond)
				continue
			}
			rms := computeRMS(m.buf)
			baseline = (1-alpha)*baseline + alpha*rms
			if !threshold(rms, baseline, m.Sensitivity) {
				continue
			}
			now := time.Now()
			if !lastFire.IsZero() && now.Sub(lastFire) < 300*time.Millisecond {
				continue
			}
			lastFire = now
			if now.Unix() != secBucket {
				secBucket = now.Unix()
				rateLimiter = 0
			}
			if rateLimiter >= 3 {
				continue
			}
			rateLimiter++
			publish(out, Event{Source: "mic", Amplitude: rms, Time: now})
		}
	}()
	return nil
}

func (m *MicrophoneInput) Stop() error {
	m.once.Do(func() { close(m.stopCh) })
	if m.started.Load() {
		<-m.doneCh
	}
	return nil
}

func computeRMS(samples []float32) float64 {
	if len(samples) == 0 {
		return 0
	}
	var sum float64
	for _, s := range samples {
		v := float64(s)
		sum += v * v
	}
	return math.Sqrt(sum / float64(len(samples)))
}

func threshold(amplitude, baseline, sensitivity float64) bool {
	if baseline < 0.0001 {
		baseline = 0.0001
	}
	return amplitude >= baseline*sensitivity
}

func publish(ch chan<- Event, ev Event) {
	select {
	case ch <- ev:
	default:
	}
}
