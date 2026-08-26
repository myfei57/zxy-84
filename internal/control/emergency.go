package control

import "crushplant/internal/event"

func (l *Line) EmergencyStop() error {
	if err := l.feeder.Stop(); err != nil {
		return err
	}
	if err := l.jaw.EmergencyStop(l.feeder); err != nil {
		return err
	}
	l.bus.Publish("control", event.TopicAlarm, "emergency stop")
	return nil
}
