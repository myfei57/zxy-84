package jaw

import "crushplant/internal/store"

func (j *Jaw) Persist(state string) error {
	if err := j.store.Put(store.KeyJawState, state); err != nil {
		return err
	}
	j.mu.Lock()
	j.state = state
	j.mu.Unlock()
	return nil
}

func (j *Jaw) IsPersisted() bool {
	raw, ok := j.store.Get(store.KeyJawState)
	j.mu.Lock()
	defer j.mu.Unlock()
	return ok && raw == j.state
}

func (j *Jaw) LoadState() error {
	raw, ok := j.store.Get(store.KeyJawState)
	if !ok {
		return nil
	}
	j.mu.Lock()
	j.state = raw
	j.mu.Unlock()
	return nil
}
