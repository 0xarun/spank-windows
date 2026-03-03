package input

import (
	"bufio"
	"errors"
	"io"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

// KeyboardInput is a debug input; press space and enter to trigger.
type KeyboardInput struct {
	stopCh  chan struct{}
	doneCh  chan struct{}
	started atomic.Bool
	once    sync.Once
}

func NewKeyboardInput() *KeyboardInput {
	return &KeyboardInput{stopCh: make(chan struct{}), doneCh: make(chan struct{})}
}

func (k *KeyboardInput) Start(out chan<- Event) error {
	if !k.started.CompareAndSwap(false, true) {
		return errors.New("keyboard input already started")
	}
	go func() {
		defer close(k.doneCh)
		r := bufio.NewReader(os.Stdin)
		for {
			select {
			case <-k.stopCh:
				return
			default:
			}
			b, err := r.ReadByte()
			if err != nil {
				if errors.Is(err, io.EOF) {
					time.Sleep(30 * time.Millisecond)
					continue
				}
				return
			}
			if b == ' ' {
				publish(out, Event{Source: "keyboard", Amplitude: 1, Time: time.Now()})
			}
		}
	}()
	return nil
}

func (k *KeyboardInput) Stop() error {
	k.once.Do(func() { close(k.stopCh) })
	if k.started.Load() {
		<-k.doneCh
	}
	return nil
}
