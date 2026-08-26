package cone

import "time"

const GainBaselineKind = "cone.gain"

func (c *Cone) Recalibrate(baseCurrent float64) error {
	gain := c.nominal / baseCurrent
	c.mu.Lock()
	c.gain = gain
	c.mu.Unlock()
	return c.store.SaveBaseline(GainBaselineKind, gain, time.Now().Unix())
}

func (c *Cone) Gain() float64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.gain
}

func (c *Cone) LoadState() error {
	base, ok, err := c.store.LoadBaseline(GainBaselineKind)
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}
	c.mu.Lock()
	c.gain = base.Value
	c.mu.Unlock()
	return nil
}
