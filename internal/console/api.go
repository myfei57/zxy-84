package console

import (
	"encoding/json"
	"net/http"
	"strconv"
)

func (s *Server) feederStart(w http.ResponseWriter, r *http.Request) {
	if err := s.line.StartLine(); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"result": "line started"})
}

func (s *Server) feederResume(w http.ResponseWriter, r *http.Request) {
	if err := s.line.ResumeFeeder(); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"result": "feeder resumed"})
}

func (s *Server) beltStart(w http.ResponseWriter, r *http.Request) {
	if err := s.line.StartBelt(); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"result": "belt started"})
}

func (s *Server) screenStart(w http.ResponseWriter, r *http.Request) {
	if err := s.line.StartScreen(); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"result": "screen started"})
}

func (s *Server) magnetReset(w http.ResponseWriter, r *http.Request) {
	if err := s.line.MagnetReset(); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"result": "magnet reset"})
}

func (s *Server) chuteReset(w http.ResponseWriter, r *http.Request) {
	if err := s.line.ChuteReset(); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"result": "chute reset"})
}

func (s *Server) jawStart(w http.ResponseWriter, r *http.Request) {
	if err := s.line.JawStart(); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"result": "jaw started"})
}

func (s *Server) lineStop(w http.ResponseWriter, r *http.Request) {
	if err := s.line.StopLine(); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"result": "line stopped"})
}

func (s *Server) lineEmergency(w http.ResponseWriter, r *http.Request) {
	if err := s.line.EmergencyStop(); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"result": "emergency stop"})
}

func (s *Server) lineRestore(w http.ResponseWriter, r *http.Request) {
	if err := s.line.Restore(); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"result": "line restored"})
}

func (s *Server) lineSnapshot(w http.ResponseWriter, r *http.Request) {
	if err := s.line.Snapshot(); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"result": "snapshot saved"})
}

func (s *Server) levelRecalibrate(w http.ResponseWriter, r *http.Request) {
	value, ok := readFloat(r, "offset")
	if !ok {
		writeError(w, http.StatusBadRequest, errMissingParam("offset"))
		return
	}
	if err := s.line.LevelRecalibrate(value); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"result": "level recalibrated"})
}

func (s *Server) coneRecalibrate(w http.ResponseWriter, r *http.Request) {
	value, ok := readFloat(r, "base_current")
	if !ok {
		writeError(w, http.StatusBadRequest, errMissingParam("base_current"))
		return
	}
	if err := s.line.ConeRecalibrate(value); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"result": "cone recalibrated"})
}

func (s *Server) beltExtend(w http.ResponseWriter, r *http.Request) {
	value, ok := readFloat(r, "length")
	if !ok {
		writeError(w, http.StatusBadRequest, errMissingParam("length"))
		return
	}
	if err := s.line.BeltExtend(value); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"result": "belt extended"})
}

func (s *Server) chuteSet(w http.ResponseWriter, r *http.Request) {
	value, ok := readFloat(r, "level")
	if !ok {
		writeError(w, http.StatusBadRequest, errMissingParam("level"))
		return
	}
	if err := s.line.ChuteSetLevel(value); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"result": "chute level set"})
}

func (s *Server) simSet(w http.ResponseWriter, r *http.Request) {
	var d simDevices
	if err := json.NewDecoder(r.Body).Decode(&d); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.sim.Set(d.devices())
	writeJSON(w, http.StatusOK, s.sim.Snapshot())
}

func readFloat(r *http.Request, name string) (float64, bool) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return 0, false
	}
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0, false
	}
	return value, true
}
