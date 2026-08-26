package magnet

import "crushplant/internal/store"

func (m *Magnet) SetReady(v bool) error {
	m.mu.Lock()
	m.ready = v
	m.mu.Unlock()
	return m.store.Put(store.KeyMagnetReady, store.BoolString(v))
}

func (m *Magnet) Ready() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.ready && !m.latched
}
