package cone

type BeltDrainGate interface {
	IsDrained() bool
}

func (c *Cone) Stop(b BeltDrainGate) error {
	if !b.IsDrained() {
		return ErrBeltNotDrained
	}
	c.mu.Lock()
	c.current = 0
	c.mu.Unlock()
	return nil
}
