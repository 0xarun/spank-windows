//go:build windows && cgo

package input

import (
	"fmt"

	"github.com/gordonklaus/portaudio"
)

type portAudioReader struct {
	deviceIndex int
	stream      *portaudio.Stream
	buffer      []float32
}

func newPortAudioReader(deviceIndex, bufferSize int) sampleReader {
	return &portAudioReader{deviceIndex: deviceIndex, buffer: make([]float32, bufferSize)}
}

func (p *portAudioReader) Open() error {
	if err := portaudio.Initialize(); err != nil {
		return fmt.Errorf("portaudio initialize: %w", err)
	}
	var err error
	if p.deviceIndex >= 0 {
		devs, listErr := portaudio.Devices()
		if listErr != nil {
			_ = portaudio.Terminate()
			return fmt.Errorf("list devices: %w", listErr)
		}
		if p.deviceIndex >= len(devs) {
			_ = portaudio.Terminate()
			return fmt.Errorf("device index %d out of range", p.deviceIndex)
		}
		params := portaudio.HighLatencyParameters(devs[p.deviceIndex], nil)
		params.Input.Channels = 1
		params.SampleRate = 44100
		params.FramesPerBuffer = len(p.buffer)
		p.stream, err = portaudio.OpenStream(params, &p.buffer)
	} else {
		p.stream, err = portaudio.OpenDefaultStream(1, 0, 44100, len(p.buffer), &p.buffer)
	}
	if err != nil {
		_ = portaudio.Terminate()
		return fmt.Errorf("open stream: %w", err)
	}
	if err := p.stream.Start(); err != nil {
		_ = p.stream.Close()
		_ = portaudio.Terminate()
		return fmt.Errorf("start stream: %w", err)
	}
	return nil
}

func (p *portAudioReader) Read(dst []float32) error {
	if err := p.stream.Read(); err != nil {
		return err
	}
	copy(dst, p.buffer)
	return nil
}

func (p *portAudioReader) Close() error {
	if p.stream != nil {
		_ = p.stream.Stop()
		_ = p.stream.Close()
	}
	return portaudio.Terminate()
}
