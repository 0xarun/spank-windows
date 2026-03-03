package beep

type Streamer interface {
	Stream(samples [][2]float64) (n int, ok bool)
	Err() error
}

type SampleRate int

func (sr SampleRate) N(d interface{ Nanoseconds() int64 }) int {
	return int(int64(sr) * d.Nanoseconds() / 1_000_000_000)
}

type Format struct{ SampleRate SampleRate }

type Buffer struct {
	format Format
	len    int
}

func NewBuffer(f Format) *Buffer { return &Buffer{format: f} }
func (b *Buffer) Append(s Streamer) {
	tmp := make([][2]float64, 512)
	for {
		n, ok := s.Stream(tmp)
		b.len += n
		if !ok {
			break
		}
	}
}
func (b *Buffer) Streamer(_, _ int) Streamer { return &silenceStreamer{remaining: b.len} }
func (b *Buffer) Len() int                   { return b.len }

type silenceStreamer struct{ remaining int }

func (s *silenceStreamer) Stream(samples [][2]float64) (int, bool) {
	if s.remaining <= 0 {
		return 0, false
	}
	n := len(samples)
	if n > s.remaining {
		n = s.remaining
	}
	s.remaining -= n
	for i := 0; i < n; i++ {
		samples[i] = [2]float64{0, 0}
	}
	return n, s.remaining > 0
}
func (s *silenceStreamer) Err() error { return nil }

type callbackStreamer struct {
	fn   func()
	done bool
}

func Callback(fn func()) Streamer { return &callbackStreamer{fn: fn} }
func (c *callbackStreamer) Stream(_ [][2]float64) (int, bool) {
	if !c.done {
		c.done = true
		if c.fn != nil {
			c.fn()
		}
	}
	return 0, false
}
func (c *callbackStreamer) Err() error { return nil }

type seqStreamer struct {
	streamers []Streamer
	idx       int
}

func Seq(streamers ...Streamer) Streamer { return &seqStreamer{streamers: streamers} }
func (s *seqStreamer) Stream(samples [][2]float64) (int, bool) {
	for s.idx < len(s.streamers) {
		n, ok := s.streamers[s.idx].Stream(samples)
		if n > 0 || ok {
			return n, true
		}
		s.idx++
	}
	return 0, false
}
func (s *seqStreamer) Err() error { return nil }
