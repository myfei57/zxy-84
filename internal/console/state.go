package console

import (
	"net/http"

	"crushplant/internal/audit"
	"crushplant/internal/control"
	"crushplant/internal/sim"
)

type simDevices struct {
	Current     float64 `json:"current"`
	Hopper      float64 `json:"hopper"`
	Tonnage     float64 `json:"tonnage"`
	ChuteLevel  float64 `json:"chute_level"`
	MagnetAlarm bool    `json:"magnet_alarm"`
	BeltPos     float64 `json:"belt_pos"`
}

func (d simDevices) devices() sim.Devices {
	return sim.Devices{
		Current:     d.Current,
		Hopper:      d.Hopper,
		Tonnage:     d.Tonnage,
		ChuteLevel:  d.ChuteLevel,
		MagnetAlarm: d.MagnetAlarm,
		BeltPos:     d.BeltPos,
	}
}

type statePayload struct {
	Line         control.Status  `json:"line"`
	Sim          sim.Devices   `json:"sim"`
	FeedRate     float64       `json:"feed_rate"`
	LevelRate    float64       `json:"level_rate"`
	ScaleLabel   string        `json:"scale_label"`
	ScaleTonnage float64       `json:"scale_tonnage"`
	AuditCounts  map[string]int `json:"audit_counts"`
	StoreCount   int           `json:"store_count"`
	LatestAudit  *audit.Record  `json:"latest_audit"`
	ChuteTrip    bool          `json:"chute_trip"`
}

func (s *Server) state(w http.ResponseWriter, r *http.Request) {
	label, tonnage, err := s.line.ScaleRead(s.sim.Snapshot().BeltPos)
	scaleLabel := ""
	if err == nil {
		scaleLabel = label
	}
	counts, err := s.audit.Statistics()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	latest, found, err := s.audit.Latest()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	var latestPtr *audit.Record
	if found {
		latestPtr = &latest
	}
	payload := statePayload{
		Line:         s.line.Status(),
		Sim:          s.sim.Snapshot(),
		FeedRate:     s.line.FeedRate(),
		LevelRate:    s.line.LevelRate(),
		ScaleLabel:   scaleLabel,
		ScaleTonnage: tonnage,
		AuditCounts:  counts,
		StoreCount:   s.store.Count(),
		LatestAudit:  latestPtr,
		ChuteTrip:    s.sim.Snapshot().ChuteTrip(),
	}
	writeJSON(w, http.StatusOK, payload)
}
