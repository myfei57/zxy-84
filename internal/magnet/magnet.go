package magnet

import (
	"sync"

	"crushplant/internal/store"
)

type Status struct {
	Ready   bool `json:"ready"`
	Latched bool `json:"latched"`
}

type Magnet struct {
	mu      sync.Mutex
	store   *store.Store
	ready   bool
	latched bool
	release func() error
}

func NewMagnet(st *store.Store) (*Magnet, error) {
	m := &Magnet{store: st}
	if err := m.LoadState(); err != nil {
		return nil, err
	}
	return m, nil
}

func (m *Magnet) SetBeltRelease(fn func() error) {
	m.mu.Lock()
	m.release = fn
	m.mu.Unlock()
}

func (m *Magnet) LoadState() error {
	if raw, ok := m.store.Get(store.KeyMagnetReady); ok {
		m.ready = store.ParseBool(raw)
	}
	if raw, ok := m.store.Get(store.KeyMagnetLatch); ok {
		m.latched = store.ParseBool(raw)
	}
	return nil
}

func (m *Magnet) IsLatched() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.latched
}

func (m *Magnet) Status() Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	return Status{Ready: m.ready, Latched: m.latched}
}
