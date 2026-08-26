package jaw

import (
	"errors"

	"crushplant/internal/store"
)

type FeederGate interface {
	IsStopped() bool
}

var ErrFeederRunning = errors.New("feeder still running")

func (j *Jaw) Stop(f FeederGate) error {
	if !f.IsStopped() {
		return ErrFeederRunning
	}
	j.mu.Lock()
	j.state = StateStopped
	j.mu.Unlock()
	return j.store.Put(store.KeyJawState, StateStopped)
}

func (j *Jaw) EmergencyStop(f FeederGate) error {
	if !f.IsStopped() {
		return ErrFeederRunning
	}
	j.mu.Lock()
	j.state = StateStopped
	j.mu.Unlock()
	return j.store.Put(store.KeyJawState, StateStopped)
}
