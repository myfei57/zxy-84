package level

func (l *Level) SetHopper(v float64) {
	l.mu.Lock()
	l.hopper = v
	l.mu.Unlock()
}

func (l *Level) Hopper() float64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.hopper
}
