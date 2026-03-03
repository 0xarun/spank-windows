//go:build !windows || !cgo

package input

import "errors"

type noOpReader struct{}

func newPortAudioReader(_ int, _ int) sampleReader { return &noOpReader{} }

func (n *noOpReader) Open() error {
	return errors.New("microphone mode requires windows with cgo-enabled portaudio")
}
func (n *noOpReader) Read(_ []float32) error { return errors.New("microphone stream unavailable") }
func (n *noOpReader) Close() error           { return nil }
