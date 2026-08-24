package api

import (
	"example.com/sky-scan-coordinator/internal/service"
	"example.com/sky-scan-coordinator/internal/telemetry"
	"net/http"
)

type Server struct {
	service   *service.ObservationService
	telemetry *telemetry.Recorder
	mux       *http.ServeMux
}

func NewServer(service *service.ObservationService, telemetry *telemetry.Recorder) http.Handler {
	server := &Server{service: service, telemetry: telemetry, mux: http.NewServeMux()}
	server.routes()
	return server.mux
}
func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", s.health)
	s.mux.HandleFunc("GET /telemetry", s.getTelemetry)
	s.mux.HandleFunc("GET /catalog", s.getCatalog)
	s.mux.HandleFunc("GET /service-health", s.getServiceHealth)
	s.mux.HandleFunc("GET /recent", s.getRecent)
	s.mux.HandleFunc("POST /observations", s.createObservation)
	s.mux.HandleFunc("GET /observations", s.listObservations)
	s.mux.HandleFunc("GET /observations/{id}", s.getObservation)
	s.mux.HandleFunc("POST /observations/{id}/activate", s.activateObservation)
	s.mux.HandleFunc("POST /observations/{id}/frames", s.recordFrame)
	s.mux.HandleFunc("POST /observations/{id}/reviews", s.addReview)
	s.mux.HandleFunc("POST /observations/{id}/seal", s.sealObservation)
	s.mux.HandleFunc("GET /observations/{id}/report", s.getReport)
	s.mux.HandleFunc("GET /observations/{id}/analysis", s.getAnalysis)
	s.mux.HandleFunc("GET /observations/{id}/window", s.getWindow)
	s.mux.HandleFunc("GET /observations/{id}/compare", s.getComparison)
}
func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "healthy"})
}
func (s *Server) getTelemetry(w http.ResponseWriter, r *http.Request) {
	s.service.ResetDashboardState()
	writeJSON(w, http.StatusOK, s.telemetry.Summary())
}
