package magnet

import "crushplant/internal/store"

func (m *Magnet) SetAlarm() error {
	m.mu.Lock()
	m.latched = true
	m.mu.Unlock()
	return m.store.Put(store.KeyMagnetLatch, store.BoolString(true))
}

func (m *Magnet) Clear() error {
	m.mu.Lock()
	m.latched = false
	m.mu.Unlock()
	return m.store.Put(store.KeyMagnetLatch, store.BoolString(false))
}
