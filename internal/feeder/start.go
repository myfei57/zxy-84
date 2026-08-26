package feeder

import (
	"errors"

	"crushplant/internal/store"
)

type JawGate interface {
	IsPersisted() bool
	IsRunning() bool
}

var (
	ErrJawStateNotPersisted = errors.New("jaw state not persisted")
	ErrJawNotRunning        = errors.New("jaw not running")
)

func (f *Feeder) StartGate(j JawGate) error {
	if !j.IsPersisted() {
		return ErrJawStateNotPersisted
	}
	if !j.IsRunning() {
		return ErrJawNotRunning
	}
	return nil
}

func (f *Feeder) Start() error {
	f.mu.Lock()
	if f.running {
		f.mu.Unlock()
		return ErrAlreadyRunning
	}
	f.running = true
	f.stopped = false
	f.mu.Unlock()
	return f.store.Put(store.KeyFeederStopped, store.BoolString(false))
}
