package screen

import "crushplant/internal/store"

func (s *Screen) IsRunning() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.running
}

func (s *Screen) Stop() error {
	s.mu.Lock()
	s.running = false
	s.mu.Unlock()
	return s.store.Put(store.KeyScreenRunning, store.BoolString(false))
}
