package level

type ScaleMapSource interface {
	SegmentAt(pos float64) (string, bool)
}

func (l *Level) SetTonnage(v float64) {
	l.mu.Lock()
	l.tonnage = v
	l.mu.Unlock()
}

func (l *Level) ScaleRead(s ScaleMapSource, pos float64) (string, float64, error) {
	l.mu.Lock()
	label := l.lastLabel
	tonnage := l.tonnage
	l.mu.Unlock()
	if label == "" {
		return "", 0, ErrSegmentNotFound
	}
	return label, tonnage, nil
}
