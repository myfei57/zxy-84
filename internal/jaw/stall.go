package jaw

type CurrentGainSource interface {
	Gain() float64
}

func (j *Jaw) Stall(c CurrentGainSource, current float64) bool {
	return current >= j.StallThreshold(c)
}

func (j *Jaw) StallThreshold(c CurrentGainSource) float64 {
	j.mu.Lock()
	base := j.base
	j.mu.Unlock()
	return base * c.Gain()
}
