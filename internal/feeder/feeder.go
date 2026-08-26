package feeder

import (
	"errors"
	"sync"

	"crushplant/internal/store"
)

type Status struct {
	Running bool    `json:"running"`
	Stopped bool    `json:"stopped"`
	Latched bool    `json:"latched"`
	Offset  float64 `json:"offset"`
}

type Feeder struct {
	mu      sync.Mutex
	store   *store.Store
	running bool
	stopped bool
	latched bool
	offset  float64
}

var (
	ErrAlreadyRunning = errors.New("feeder already running")
)

func NewFeeder(st *store.Store) (*Feeder, error) {
	f := &Feeder{store: st, stopped: true}
	if err := f.loadState(); err != nil {
		return nil, err
	}
	return f, nil
}

func (f *Feeder) loadState() error {
	if raw, ok := f.store.Get(store.KeyFeederStopped); ok {
		f.stopped = store.ParseBool(raw)
		f.running = !f.stopped
	}
	if raw, ok := f.store.Get(store.KeyFeederLatch); ok {
		f.latched = store.ParseBool(raw)
	}
	return nil
}

func (f *Feeder) SyncOffset(v float64) {
	f.mu.Lock()
	f.offset = v
	f.mu.Unlock()
}

func (f *Feeder) IsStopped() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.stopped
}

func (f *Feeder) IsRunning() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.running
}

func (f *Feeder) Status() Status {
	f.mu.Lock()
	defer f.mu.Unlock()
	return Status{
		Running: f.running,
		Stopped: f.stopped,
		Latched: f.latched,
		Offset:  f.offset,
	}
}
