package level

import (
	"errors"
	"sync"

	"crushplant/internal/store"
)

type Status struct {
	Offset     float64 `json:"offset"`
	Hopper     float64 `json:"hopper"`
	Tonnage    float64 `json:"tonnage"`
	LastSegment string  `json:"last_segment"`
}

type Level struct {
	mu         sync.Mutex
	store      *store.Store
	offset     float64
	hopper     float64
	tonnage    float64
	lastLabel  string
}

var ErrSegmentNotFound = errors.New("scale segment not found")

func NewLevel(st *store.Store) (*Level, error) {
	l := &Level{store: st}
	if err := l.LoadState(); err != nil {
		return nil, err
	}
	return l, nil
}

func (l *Level) Status() Status {
	l.mu.Lock()
	defer l.mu.Unlock()
	return Status{
		Offset:      l.offset,
		Hopper:      l.hopper,
		Tonnage:     l.tonnage,
		LastSegment: l.lastLabel,
	}
}
