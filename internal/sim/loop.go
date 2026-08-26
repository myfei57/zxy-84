package sim

import (
	"context"
	"time"

	"crushplant/internal/belt"
	"crushplant/internal/chute"
	"crushplant/internal/cone"
	"crushplant/internal/level"
	"crushplant/internal/magnet"
)

func ScanLoop(
	ctx context.Context,
	s *Simulator,
	c *cone.Cone,
	l *level.Level,
	ch *chute.Chute,
	m *magnet.Magnet,
	b *belt.Belt,
	interval time.Duration,
) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.Step()
			_ = FeedDevices(s, c, l, ch, m, b)
		}
	}
}
