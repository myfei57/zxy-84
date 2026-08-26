package screen

import (
	"sync"

	"crushplant/internal/store"
)

type Status struct {
	Running bool `json:"running"`
}

type Screen struct {
	mu      sync.Mutex
	store   *store.Store
	running bool
}

func NewScreen(st *store.Store) (*Screen, error) {
	s := &Screen{store: st}
	if err := s.LoadState(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Screen) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	return Status{Running: s.running}
}
