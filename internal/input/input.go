package input

import "time"

// Event represents a detected impact-like event from any input source.
type Event struct {
	Source    string
	Amplitude float64
	Time      time.Time
}

// InputSource emits events until stopped.
type InputSource interface {
	Start(chan<- Event) error
	Stop() error
}
