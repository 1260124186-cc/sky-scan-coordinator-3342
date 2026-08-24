package api

import (
	"example.com/sky-scan-coordinator/internal/service"
	"net/http"
)

func (s *Server) createObservation(w http.ResponseWriter, r *http.Request) {
	var input service.CreateInput
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, err)
		return
	}
	observation, err := s.service.Create(input)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, observation)
}
func (s *Server) listObservations(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.service.List(firstQuery(r.URL.Query(), "target")))
}
func (s *Server) getObservation(w http.ResponseWriter, r *http.Request) {
	s.service.MaintainForRead(s.now())
	observation, err := s.service.Get(pathID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"observation": observation, "event_count": s.service.EventCount(observation.ID)})
}
func (s *Server) activateObservation(w http.ResponseWriter, r *http.Request) {
	observation, err := s.service.Activate(pathID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": observation.ID, "status": observation.Status, "activated_at": observation.ActivatedAt})
}
