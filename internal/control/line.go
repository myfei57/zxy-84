package control

import (
	"crushplant/internal/belt"
	"crushplant/internal/chute"
	"crushplant/internal/cone"
	"crushplant/internal/event"
	"crushplant/internal/feeder"
	"crushplant/internal/jaw"
	"crushplant/internal/level"
	"crushplant/internal/magnet"
	"crushplant/internal/screen"
	"crushplant/internal/store"
)

type Line struct {
	store  *store.Store
	bus    *event.Bus
	feeder *feeder.Feeder
	jaw    *jaw.Jaw
	belt   *belt.Belt
	magnet *magnet.Magnet
	screen *screen.Screen
	chute  *chute.Chute
	cone   *cone.Cone
	level  *level.Level
}

func NewLine(
	st *store.Store,
	bus *event.Bus,
	f *feeder.Feeder,
	j *jaw.Jaw,
	b *belt.Belt,
	m *magnet.Magnet,
	s *screen.Screen,
	c *chute.Chute,
	cn *cone.Cone,
	l *level.Level,
) *Line {
	return &Line{
		store:  st,
		bus:    bus,
		feeder: f,
		jaw:    j,
		belt:   b,
		magnet: m,
		screen: s,
		chute:  c,
		cone:   cn,
		level:  l,
	}
}

func (l *Line) Wire() {
	l.chute.SetFeedControl(l.feeder.SetLatch, l.feeder.ReleaseLatch)
	l.magnet.SetBeltRelease(func() error {
		return l.belt.Release(l.magnet)
	})
}

func (l *Line) MagnetReset() error {
	if err := l.magnet.Reset(); err != nil {
		return err
	}
	l.bus.Publish("control", event.TopicCommand, "magnet reset")
	return nil
}

func (l *Line) ChuteReset() error {
	if err := l.chute.Reset(); err != nil {
		return err
	}
	l.bus.Publish("control", event.TopicCommand, "chute reset")
	return nil
}

func (l *Line) Snapshot() error {
	return l.store.SaveSnapshot(store.KeyLineSnapshot)
}
