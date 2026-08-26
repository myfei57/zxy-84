package jaw

type CurrentGainSource interface {
	Gain() float64
}

func (j *Jaw) Stall(c CurrentGainSource, current float64) bool {
	j.mu.Lock()
	base := j.base
	cached := j.gain
	j.mu.Unlock()
	return current >= base*cached
}
