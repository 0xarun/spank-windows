package effects

import "github.com/faiface/beep"

type Volume struct {
	Streamer beep.Streamer
	Base     float64
	Volume   float64
	Silent   bool
}

func (v *Volume) Stream(samples [][2]float64) (int, bool) {
	if v.Streamer == nil {
		return 0, false
	}
	n, ok := v.Streamer.Stream(samples)
	if v.Silent {
		for i := 0; i < n; i++ {
			samples[i][0], samples[i][1] = 0, 0
		}
	}
	return n, ok
}

func (v *Volume) Err() error {
	if v.Streamer == nil {
		return nil
	}
	return v.Streamer.Err()
}
