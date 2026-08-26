package level

import "time"

const OffsetBaselineKind = "level.offset"

func (l *Level) Recalibrate(offset float64) error {
	l.mu.Lock()
	l.offset = offset
	l.mu.Unlock()
	return l.store.SaveBaseline(OffsetBaselineKind, offset, time.Now().Unix())
}

func (l *Level) Offset() float64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.offset
}

func (l *Level) LoadState() error {
	base, ok, err := l.store.LoadBaseline(OffsetBaselineKind)
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}
	l.mu.Lock()
	l.offset = base.Value
	l.mu.Unlock()
	return nil
}
