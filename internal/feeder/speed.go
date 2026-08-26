package feeder

type LevelOffsetSource interface {
	Offset() float64
}

func (f *Feeder) Speed(l LevelOffsetSource) float64 {
	return f.BaseRate() + l.Offset()*0.8
}

func (f *Feeder) BaseRate() float64 {
	return 40
}
