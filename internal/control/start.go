package control

import (
	"crushplant/internal/event"
	"crushplant/internal/jaw"
)

var beltLengths = []float64{10, 10, 10}

func (l *Line) StartLine() error {
	if err := l.jaw.Start(); err != nil {
		return err
	}
	if err := l.jaw.Persist(jaw.StateRunning); err != nil {
		return err
	}
	l.feeder.SyncOffset(l.level.Offset())
	l.jaw.SyncGain(l.cone.Gain())
	if err := l.magnet.SetReady(true); err != nil {
		return err
	}
	if err := l.belt.BuildMap(beltLengths); err != nil {
		return err
	}
	if err := l.feeder.StartGate(l.jaw); err != nil {
		return err
	}
	if err := l.feeder.Start(); err != nil {
		return err
	}
	if err := l.belt.Start(l.magnet); err != nil {
		return err
	}
	if err := l.screen.Start(); err != nil {
		return err
	}
	if err := l.feeder.Feed(l.screen); err != nil {
		return err
	}
	l.bus.Publish("control", event.TopicCommand, "line started")
	return nil
}

func (l *Line) StartBelt() error {
	if err := l.magnet.SetReady(true); err != nil {
		return err
	}
	if err := l.belt.Start(l.magnet); err != nil {
		return err
	}
	l.bus.Publish("control", event.TopicCommand, "belt started")
	return nil
}

func (l *Line) StartScreen() error {
	if err := l.screen.Start(); err != nil {
		return err
	}
	if err := l.feeder.Feed(l.screen); err != nil {
		return err
	}
	l.bus.Publish("control", event.TopicCommand, "screen started")
	return nil
}

func (l *Line) JawStart() error {
	if err := l.jaw.Start(); err != nil {
		return err
	}
	if err := l.jaw.Persist(jaw.StateRunning); err != nil {
		return err
	}
	l.bus.Publish("control", event.TopicCommand, "jaw started")
	return nil
}
