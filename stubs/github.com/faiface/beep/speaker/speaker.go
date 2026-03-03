package speaker

import "github.com/faiface/beep"

func Init(_ beep.SampleRate, _ int) error { return nil }

func Play(streamer beep.Streamer) {
	if streamer == nil {
		return
	}
	buf := make([][2]float64, 512)
	for {
		_, ok := streamer.Stream(buf)
		if !ok {
			return
		}
	}
}
