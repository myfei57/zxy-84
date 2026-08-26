package belt

import (
	"errors"

	"crushplant/internal/store"
)

type MagnetGate interface {
	Ready() bool
}

var (
	ErrMagnetNotReady    = errors.New("magnet not ready")
	ErrBeltAlreadyRunning = errors.New("belt already running")
)

func (b *Belt) Start(m MagnetGate) error {
	if !m.Ready() {
		return ErrMagnetNotReady
	}
	b.mu.Lock()
	if b.locked {
		b.mu.Unlock()
		return ErrBeltLocked
	}
	if b.running {
		b.mu.Unlock()
		return ErrBeltAlreadyRunning
	}
	b.running = true
	b.mu.Unlock()
	return b.store.Put(store.KeyBeltRunning, store.BoolString(true))
}

func (b *Belt) Resume(m MagnetGate) error {
	if !m.Ready() {
		return ErrMagnetNotReady
	}
	b.mu.Lock()
	if b.locked {
		b.mu.Unlock()
		return ErrBeltLocked
	}
	b.running = true
	b.mu.Unlock()
	return b.store.Put(store.KeyBeltRunning, store.BoolString(true))
}
