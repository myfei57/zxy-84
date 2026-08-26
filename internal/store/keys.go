package store

const (
	KeyJawState      = "jaw.state"
	KeyFeederStopped = "feeder.stopped"
	KeyFeederLatch   = "feeder.latch"
	KeyScreenRunning = "screen.running"
	KeyMagnetReady   = "magnet.ready"
	KeyMagnetLatch   = "magnet.latch"
	KeyBeltRunning   = "belt.running"
	KeyBeltLocked    = "belt.locked"
	KeyBeltDrained   = "belt.drained"
	KeyBeltScaleMap  = "belt.scalemap"
	KeyChuteAlarm    = "chute.alarm"
	KeyLineSnapshot  = "line.snapshot"
	KeyAuditNextSeq  = "audit.seq"
	KeyAuditPrefix   = "audit.record."
)

func BoolString(v bool) string {
	if v {
		return "true"
	}
	return "false"
}

func ParseBool(raw string) bool {
	return raw == "true"
}
