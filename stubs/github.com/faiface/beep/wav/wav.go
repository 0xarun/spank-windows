package wav

import (
	"errors"
	"io"

	"github.com/faiface/beep"
)

type stream struct {
	remaining int
}

func (s *stream) Stream(samples [][2]float64) (int, bool) {
	if s.remaining <= 0 {
		return 0, false
	}
	n := len(samples)
	if n > s.remaining {
		n = s.remaining
	}
	s.remaining -= n
	return n, s.remaining > 0
}

func (s *stream) Err() error   { return nil }
func (s *stream) Close() error { return nil }

type ReadCloserStreamer interface {
	beep.Streamer
	Close() error
}

func Decode(r io.Reader) (ReadCloserStreamer, beep.Format, error) {
	if r == nil {
		return nil, beep.Format{}, errors.New("nil reader")
	}
	return &stream{remaining: 2048}, beep.Format{SampleRate: 44100}, nil
}
