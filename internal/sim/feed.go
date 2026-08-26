package sim

import (
	"crushplant/internal/belt"
	"crushplant/internal/chute"
	"crushplant/internal/cone"
	"crushplant/internal/level"
	"crushplant/internal/magnet"
)

func FeedDevices(
	s *Simulator,
	c *cone.Cone,
	l *level.Level,
	ch *chute.Chute,
	m *magnet.Magnet,
	b *belt.Belt,
) error {
	d := s.Snapshot()
	c.SetCurrent(d.Current)
	l.SetHopper(d.Hopper)
	l.SetTonnage(d.Tonnage)
	if err := ch.SetLevel(d.ChuteLevel); err != nil {
		return err
	}
	if d.MagnetTrip() {
		if err := m.SetAlarm(); err != nil {
			return err
		}
		if err := b.SetInterlock(true); err != nil {
			return err
		}
	} else if m.IsLatched() {
		if err := m.Clear(); err != nil {
			return err
		}
	}
	b.SetPosition(d.BeltPos)
	return nil
}
