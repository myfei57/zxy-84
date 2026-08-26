package console

import (
	"net/http"
	"strconv"
)

func (s *Server) auditList(w http.ResponseWriter, r *http.Request) {
	module := r.URL.Query().Get("module")
	afterRaw := r.URL.Query().Get("after")
	if afterRaw == "" {
		records, err := s.audit.List(module)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, records)
		return
	}
	after, err := strconv.ParseInt(afterRaw, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	records, err := s.audit.Query(after, module, "")
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, records)
}
