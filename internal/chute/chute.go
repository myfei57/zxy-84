package chute

import (
	"sync"

	"crushplant/internal/store"
)

type Status struct {
	Alarmed bool    `json:"alarmed"`
	Level   float64 `json:"level"`
}

type Chute struct {
	mu      sync.Mutex
	store   *store.Store
	alarmed bool
	level   float64
	hold    func(bool) error
	release func() error
}

func NewChute(st *store.Store) (*Chute, error) {
	c := &Chute{store: st}
	if raw, ok := st.Get(store.KeyChuteAlarm); ok {
		c.alarmed = store.ParseBool(raw)
	}
	return c, nil
}

func (c *Chute) SetFeedControl(hold func(bool) error, release func() error) {
	c.mu.Lock()
	c.hold = hold
	c.release = release
	c.mu.Unlock()
}

func (c *Chute) IsAlarmed() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.alarmed
}

func (c *Chute) Status() Status {
	c.mu.Lock()
	defer c.mu.Unlock()
	return Status{Alarmed: c.alarmed, Level: c.level}
}
