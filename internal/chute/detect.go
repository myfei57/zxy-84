package chute

const MaxSafeLevel = 120.0

func (c *Chute) SetLevel(v float64) error {
	c.mu.Lock()
	c.level = v
	blocked := c.isBlocked(v)
	c.mu.Unlock()
	if blocked && !c.IsAlarmed() {
		return c.raiseAlarm()
	}
	if !blocked && c.IsAlarmed() {
		return c.Clear()
	}
	return nil
}

func (c *Chute) isBlocked(v float64) bool {
	return v > MaxSafeLevel
}
