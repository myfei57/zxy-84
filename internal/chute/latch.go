package chute

import "crushplant/internal/store"

func (c *Chute) raiseAlarm() error {
	c.mu.Lock()
	c.alarmed = true
	hold := c.hold
	c.mu.Unlock()
	if err := c.store.Put(store.KeyChuteAlarm, store.BoolString(true)); err != nil {
		return err
	}
	if hold != nil {
		return hold(true)
	}
	return nil
}

func (c *Chute) Clear() error {
	c.mu.Lock()
	c.alarmed = false
	release := c.release
	c.mu.Unlock()
	if err := c.store.Put(store.KeyChuteAlarm, store.BoolString(false)); err != nil {
		return err
	}
	if release != nil {
		return release()
	}
	return nil
}
