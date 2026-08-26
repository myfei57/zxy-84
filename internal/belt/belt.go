package belt

import (
	"errors"
	"sync"

	"crushplant/internal/store"
)

type Status struct {
	Running  bool    `json:"running"`
	Locked   bool    `json:"locked"`
	Drained  bool    `json:"drained"`
	Position float64 `json:"position"`
	Length   float64 `json:"length"`
	Segments int     `json:"segments"`
}

type Belt struct {
	mu       sync.Mutex
	store    *store.Store
	running  bool
	locked   bool
	drained  bool
	position float64
	length   float64
	segments []ScaleSegment
}

var ErrBeltLocked = errors.New("belt interlock locked")

func NewBelt(st *store.Store) (*Belt, error) {
	b := &Belt{store: st}
	if err := b.loadState(); err != nil {
		return nil, err
	}
	return b, nil
}

func (b *Belt) loadState() error {
	if raw, ok := b.store.Get(store.KeyBeltRunning); ok {
		b.running = store.ParseBool(raw)
	}
	if raw, ok := b.store.Get(store.KeyBeltLocked); ok {
		b.locked = store.ParseBool(raw)
	}
	if raw, ok := b.store.Get(store.KeyBeltDrained); ok {
		b.drained = store.ParseBool(raw)
	}
	return b.loadMap()
}

func (b *Belt) SetPosition(v float64) {
	b.mu.Lock()
	b.position = v
	b.mu.Unlock()
}

func (b *Belt) Status() Status {
	b.mu.Lock()
	defer b.mu.Unlock()
	return Status{
		Running:  b.running,
		Locked:   b.locked,
		Drained:  b.drained,
		Position: b.position,
		Length:   b.length,
		Segments: len(b.segments),
	}
}
