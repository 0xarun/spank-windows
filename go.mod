module github.com/yourname/spank-windows

go 1.22

require (
	github.com/faiface/beep v0.0.0
	github.com/gordonklaus/portaudio v0.0.0
)

replace github.com/faiface/beep => ./stubs/github.com/faiface/beep

replace github.com/gordonklaus/portaudio => ./stubs/github.com/gordonklaus/portaudio
