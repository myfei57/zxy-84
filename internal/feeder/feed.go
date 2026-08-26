package feeder

import (
	"errors"

	"crushplant/internal/store"
)

type ScreenGate interface {
	IsRunning() bool
}

var (
	ErrScreenNotRunning = errors.New("screen not running")
	ErrFeederStopped    = errors.New("feeder stopped")
)

func (f *Feeder) Feed(s ScreenGate) error {
	if !s.IsRunning() {
		return ErrScreenNotRunning
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.running {
		return ErrFeederStopped
	}
	return nil
}

func (f *Feeder) FeedResume(s ScreenGate) error {
	if !s.IsRunning() {
		return ErrScreenNotRunning
	}
	f.mu.Lock()
	f.running = true
	f.stopped = false
	f.mu.Unlock()
	return f.store.Put(store.KeyFeederStopped, store.BoolString(false))
}
