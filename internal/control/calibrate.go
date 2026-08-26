package control

import (
	"crushplant/internal/belt"
	"crushplant/internal/event"
)

func (l *Line) LevelRecalibrate(offset float64) error {
	if err := l.level.Recalibrate(offset); err != nil {
		return err
	}
	l.bus.Publish("level", event.TopicState, "level recalibrated")
	return nil
}

func (l *Line) ConeRecalibrate(baseCurrent float64) error {
	if err := l.cone.Recalibrate(baseCurrent); err != nil {
		return err
	}
	l.bus.Publish("cone", event.TopicState, "cone recalibrated")
	return nil
}

func (l *Line) BeltExtend(extra float64) error {
	if err := l.belt.Extend(extra); err != nil {
		return err
	}
	l.bus.Publish("belt", event.TopicState, "belt extended")
	return nil
}

func (l *Line) ChuteSetLevel(v float64) error {
	if err := l.chute.SetLevel(v); err != nil {
		return err
	}
	l.bus.Publish("chute", event.TopicState, "chute level updated")
	return nil
}

func (l *Line) Belt() *belt.Belt {
	return l.belt
}

func (l *Line) FeedRate() float64 {
	return l.feeder.Speed(l.level)
}

func (l *Line) ScaleRead(pos float64) (string, float64, error) {
	return l.level.ScaleRead(l.belt, pos)
}

func (l *Line) LevelRate() float64 {
	return l.level.TargetRate()
}
