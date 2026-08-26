package cone

func (c *Cone) Recalibrate(baseCurrent float64) error {
	gain := c.nominal / baseCurrent
	c.mu.Lock()
	c.gain = gain
	c.mu.Unlock()
	return nil
}

func (c *Cone) Gain() float64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.gain
}

func (c *Cone) LoadState() error {
	return nil
}
