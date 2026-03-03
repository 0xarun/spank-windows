package portaudio

import "errors"

type DeviceInfo struct{}

type Stream struct{}

type StreamDeviceParameters struct {
	Channels int
}

type StreamParameters struct {
	Input           StreamDeviceParameters
	SampleRate      float64
	FramesPerBuffer int
}

func Initialize() error { return nil }
func Terminate() error  { return nil }

func Devices() ([]*DeviceInfo, error) { return nil, nil }

func HighLatencyParameters(in, out *DeviceInfo) StreamParameters {
	_ = out
	_ = in
	return StreamParameters{}
}

func OpenStream(_ StreamParameters, _ interface{}) (*Stream, error) {
	return &Stream{}, nil
}

func OpenDefaultStream(_, _ int, _ float64, _ int, _ interface{}) (*Stream, error) {
	return &Stream{}, nil
}

func (s *Stream) Start() error { return nil }
func (s *Stream) Stop() error  { return nil }
func (s *Stream) Close() error { return nil }
func (s *Stream) Read() error  { return errors.New("stub portaudio reader") }
