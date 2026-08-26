package screen

import "crushplant/internal/store"

func (s *Screen) Start() error {
	s.mu.Lock()
	s.running = true
	s.mu.Unlock()
	return s.store.Put(store.KeyScreenRunning, store.BoolString(true))
}

func (s *Screen) LoadState() error {
	if raw, ok := s.store.Get(store.KeyScreenRunning); ok {
		s.mu.Lock()
		s.running = store.ParseBool(raw)
		s.mu.Unlock()
	}
	return nil
}
