package api

import (
	"example.com/sky-scan-coordinator/internal/service"
	"net/http"
)

func (s *Server) sealObservation(w http.ResponseWriter, r *http.Request) {
	var input service.SealInput
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, err)
		return
	}
	observation, err := s.service.Seal(pathID(r), input)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": observation.ID, "status": observation.Status, "sealed": true, "summary": observation.Summary})
}
func (s *Server) getReport(w http.ResponseWriter, r *http.Request) {
	s.service.MaintainForRead(s.now())
	report, err := s.service.BuildReport(pathID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, report)
}
