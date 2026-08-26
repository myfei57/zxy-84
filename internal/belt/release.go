package belt

import (
	"errors"

	"crushplant/internal/store"
)

type MagnetState interface {
	IsLatched() bool
}

var ErrMagnetAlarmed = errors.New("magnet alarmed")

func (b *Belt) SetInterlock(v bool) error {
	b.mu.Lock()
	b.locked = v
	b.mu.Unlock()
	return b.store.Put(store.KeyBeltLocked, store.BoolString(v))
}

func (b *Belt) Release(m MagnetState) error {
	if m.IsLatched() {
		return ErrMagnetAlarmed
	}
	b.mu.Lock()
	b.locked = false
	b.mu.Unlock()
	return b.store.Put(store.KeyBeltLocked, store.BoolString(false))
}
