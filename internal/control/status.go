package control

import (
	"crushplant/internal/belt"
	"crushplant/internal/chute"
	"crushplant/internal/cone"
	"crushplant/internal/feeder"
	"crushplant/internal/jaw"
	"crushplant/internal/level"
	"crushplant/internal/magnet"
	"crushplant/internal/screen"
)

type Status struct {
	Feeder feeder.Status   `json:"feeder"`
	Jaw    jaw.Status      `json:"jaw"`
	Belt   belt.Status     `json:"belt"`
	Magnet magnet.Status   `json:"magnet"`
	Screen screen.Status   `json:"screen"`
	Chute  chute.Status    `json:"chute"`
	Cone   cone.Status     `json:"cone"`
	Level  level.Status    `json:"level"`
	Stall  bool            `json:"stall"`
}

func (l *Line) Status() Status {
	return Status{
		Feeder: l.feeder.Status(),
		Jaw:    l.jaw.Status(),
		Belt:   l.belt.Status(),
		Magnet: l.magnet.Status(),
		Screen: l.screen.Status(),
		Chute:  l.chute.Status(),
		Cone:   l.cone.Status(),
		Level:  l.level.Status(),
		Stall:  l.jaw.Stall(l.cone, l.cone.Current()),
	}
}
