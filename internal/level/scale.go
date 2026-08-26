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
	label, ok := s.SegmentAt(pos)
	if !ok {
		return "", 0, ErrSegmentNotFound
	}
	l.mu.Lock()
	l.lastLabel = label
	tonnage := l.tonnage
	l.mu.Unlock()
	return label, tonnage, nil
}
