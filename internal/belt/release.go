package belt

import "crushplant/internal/store"

type MagnetState interface {
	IsLatched() bool
}

func (b *Belt) SetInterlock(v bool) error {
	b.mu.Lock()
	b.locked = v
	b.mu.Unlock()
	return b.store.Put(store.KeyBeltLocked, store.BoolString(v))
}

func (b *Belt) Release(m MagnetState) error {
	b.mu.Lock()
	b.locked = false
	b.mu.Unlock()
	return b.store.Put(store.KeyBeltLocked, store.BoolString(false))
}
