//go:build !windows

package input

import "errors"

type AccelerometerInput struct{}

func NewAccelerometerInput() *AccelerometerInput { return &AccelerometerInput{} }
func (a *AccelerometerInput) Start(_ chan<- Event) error {
	return errors.New("accelerometer mode is only supported on windows")
}
func (a *AccelerometerInput) Stop() error { return nil }
