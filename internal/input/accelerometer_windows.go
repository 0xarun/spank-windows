//go:build windows

package input

import (
	"errors"
	"sync/atomic"
)

// AccelerometerInput is a Windows-only placeholder.
type AccelerometerInput struct {
	started atomic.Bool
}

func NewAccelerometerInput() *AccelerometerInput { return &AccelerometerInput{} }

func (a *AccelerometerInput) Start(_ chan<- Event) error {
	if !a.started.CompareAndSwap(false, true) {
		return errors.New("accelerometer input already started")
	}
	return errors.New("accelerometer input unavailable: no supported device provider configured")
}

func (a *AccelerometerInput) Stop() error {
	a.started.Store(false)
	return nil
}
