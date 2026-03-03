package audio

import "github.com/faiface/beep"

type softLimiter struct {
	stream beep.Streamer
	limit  float64
}

func newSoftLimiter(s beep.Streamer, limit float64) beep.Streamer {
	return &softLimiter{stream: s, limit: limit}
}

func (s *softLimiter) Stream(samples [][2]float64) (n int, ok bool) {
	n, ok = s.stream.Stream(samples)
	for i := 0; i < n; i++ {
		samples[i][0] = clamp(samples[i][0], -s.limit, s.limit)
		samples[i][1] = clamp(samples[i][1], -s.limit, s.limit)
	}
	return n, ok
}

func (s *softLimiter) Err() error { return nil }

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
