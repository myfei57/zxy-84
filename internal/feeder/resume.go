package feeder

import (
	"errors"

	"crushplant/internal/store"
)

type ChuteGate interface {
	IsAlarmed() bool
}

var (
	ErrFeedLatched  = errors.New("feed interlock latched")
	ErrChuteAlarmed = errors.New("chute alarmed")
)

func (f *Feeder) SetLatch(v bool) error {
	f.mu.Lock()
	f.latched = v
	f.mu.Unlock()
	return f.store.Put(store.KeyFeederLatch, store.BoolString(v))
}

func (f *Feeder) ReleaseLatch() error {
	return f.SetLatch(false)
}

func (f *Feeder) IsLatched() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.latched
}

func (f *Feeder) Resume(c ChuteGate) error {
	f.mu.Lock()
	latched := f.latched
	f.mu.Unlock()
	if latched {
		return ErrFeedLatched
	}
	if c.IsAlarmed() {
		return ErrChuteAlarmed
	}
	f.mu.Lock()
	f.running = true
	f.stopped = false
	f.mu.Unlock()
	return f.store.Put(store.KeyFeederStopped, store.BoolString(false))
}
