package level

const (
	HopperHigh = 80.0
	HopperLow  = 20.0
)

func (l *Level) TargetRate() float64 {
	l.mu.Lock()
	hopper := l.hopper
	l.mu.Unlock()
	return l.RateFor(hopper)
}

func (l *Level) RateFor(hopper float64) float64 {
	switch {
	case hopper >= HopperHigh:
		return 25
	case hopper <= HopperLow:
		return 70
	default:
		return 45
	}
}
