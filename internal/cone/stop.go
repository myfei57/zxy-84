package cone

type BeltDrainGate interface {
	IsDrained() bool
}

func (c *Cone) Stop(b BeltDrainGate) error {
	c.mu.Lock()
	c.current = 0
	c.mu.Unlock()
	return nil
}
