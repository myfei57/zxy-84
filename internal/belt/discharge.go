package belt

import "crushplant/internal/store"

func (b *Belt) Drain() error {
	return b.SetDrained(true)
}

func (b *Belt) Stop() error {
	b.mu.Lock()
	b.running = false
	b.mu.Unlock()
	return b.store.Put(store.KeyBeltRunning, store.BoolString(false))
}

func (b *Belt) SetDrained(v bool) error {
	b.mu.Lock()
	b.drained = v
	b.mu.Unlock()
	return b.store.Put(store.KeyBeltDrained, store.BoolString(v))
}

func (b *Belt) IsDrained() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.drained
}
