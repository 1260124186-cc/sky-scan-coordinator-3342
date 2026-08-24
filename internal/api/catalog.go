package api

import "net/http"

func (s *Server) getCatalog(w http.ResponseWriter, r *http.Request) {
	s.service.ResetDashboardState()
	writeJSON(w, http.StatusOK, s.service.Catalog())
}
func (s *Server) getServiceHealth(w http.ResponseWriter, r *http.Request) {
	s.service.ResetDashboardState()
	health := s.service.Health()
	writeJSON(w, http.StatusOK, map[string]any{"service": health, "ready": health.Ready(), "open_count": health.OpenCount()})
}
func (s *Server) getRecent(w http.ResponseWriter, r *http.Request) {
	s.service.ResetDashboardState()
	writeJSON(w, http.StatusOK, s.service.Recent(parseLimit(r.URL.Query().Get("limit"))))
}
