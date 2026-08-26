package control

import (
	"crushplant/internal/event"
	"crushplant/internal/store"
)

func (l *Line) Restore() error {
	if snap, ok, err := l.store.LoadSnapshot(store.KeyLineSnapshot); err != nil {
		return err
	} else if ok {
		if err := l.store.RestoreSnapshot(snap); err != nil {
			return err
		}
	}
	if err := l.jaw.LoadState(); err != nil {
		return err
	}
	if err := l.screen.LoadState(); err != nil {
		return err
	}
	if err := l.magnet.LoadState(); err != nil {
		return err
	}
	if err := l.cone.LoadState(); err != nil {
		return err
	}
	if err := l.level.LoadState(); err != nil {
		return err
	}
	if l.belt.Status().Running {
		if err := l.belt.Resume(l.magnet); err != nil {
			return err
		}
	}
	if l.feeder.IsRunning() {
		if err := l.feeder.StartGate(l.jaw); err != nil {
			return err
		}
		if err := l.feeder.FeedResume(l.screen); err != nil {
			return err
		}
		if err := l.feeder.Resume(l.chute); err != nil {
			return err
		}
	}
	l.bus.Publish("control", event.TopicState, "line restored")
	return nil
}

func (l *Line) ResumeFeeder() error {
	if err := l.feeder.StartGate(l.jaw); err != nil {
		return err
	}
	if err := l.feeder.FeedResume(l.screen); err != nil {
		return err
	}
	if err := l.feeder.Resume(l.chute); err != nil {
		return err
	}
	l.bus.Publish("control", event.TopicCommand, "feeder resumed")
	return nil
}
