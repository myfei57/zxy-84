package cone

import (
	"errors"
	"sync"

	"crushplant/internal/store"
)

type Status struct {
	Current float64 `json:"current"`
	Gain    float64 `json:"gain"`
	Nominal float64 `json:"nominal"`
}

type Cone struct {
	mu      sync.Mutex
	store   *store.Store
	current float64
	gain    float64
	nominal float64
}

var ErrBeltNotDrained = errors.New("discharge belt not drained")

func NewCone(st *store.Store, nominal float64) (*Cone, error) {
	c := &Cone{store: st, nominal: nominal, gain: 1}
	if err := c.LoadState(); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *Cone) Status() Status {
	c.mu.Lock()
	defer c.mu.Unlock()
	return Status{Current: c.current, Gain: c.gain, Nominal: c.nominal}
}
