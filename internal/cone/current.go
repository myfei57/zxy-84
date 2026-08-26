package cone

func (c *Cone) SetCurrent(v float64) {
	c.mu.Lock()
	c.current = v
	c.mu.Unlock()
}

func (c *Cone) Current() float64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.current
}
