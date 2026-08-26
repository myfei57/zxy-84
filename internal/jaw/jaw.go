package jaw

import (
	"sync"

	"crushplant/internal/store"
)

const (
	StateStopped = "stopped"
	StateRunning = "running"
)

type Status struct {
	State string  `json:"state"`
	Gain  float64 `json:"gain"`
	Base  float64 `json:"base"`
}

type Jaw struct {
	mu    sync.Mutex
	store *store.Store
	state string
	gain  float64
	base  float64
}

func NewJaw(st *store.Store, baseCurrent float64) (*Jaw, error) {
	j := &Jaw{store: st, state: StateStopped, base: baseCurrent, gain: 1}
	if err := j.LoadState(); err != nil {
		return nil, err
	}
	return j, nil
}

func (j *Jaw) State() string {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.state
}

func (j *Jaw) IsRunning() bool {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.state == StateRunning
}

func (j *Jaw) SyncGain(v float64) {
	j.mu.Lock()
	j.gain = v
	j.mu.Unlock()
}

func (j *Jaw) Status() Status {
	j.mu.Lock()
	defer j.mu.Unlock()
	return Status{State: j.state, Gain: j.gain, Base: j.base}
}
