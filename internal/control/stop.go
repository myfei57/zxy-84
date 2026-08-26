package control

import "crushplant/internal/event"

func (l *Line) StopLine() error {
	if err := l.feeder.Stop(); err != nil {
		return err
	}
	if err := l.jaw.Stop(l.feeder); err != nil {
		return err
	}
	if err := l.belt.Drain(); err != nil {
		return err
	}
	if err := l.cone.Stop(l.belt); err != nil {
		return err
	}
	if err := l.screen.Stop(); err != nil {
		return err
	}
	if err := l.belt.Stop(); err != nil {
		return err
	}
	l.bus.Publish("control", event.TopicCommand, "line stopped")
	return nil
}
