package api

import (
	"example.com/sky-scan-coordinator/internal/domain"
	"net/http"
	"time"
)

func (s *Server) getAnalysis(w http.ResponseWriter, r *http.Request) {
	s.service.MaintainForRead(s.now())
	analysis, err := s.service.Analyze(pathID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"analysis": analysis, "has_blocking": hasBlocking(analysis.Assessments), "labels": domain.AssessmentLabels(analysis.Assessments)})
}
func (s *Server) getWindow(w http.ResponseWriter, r *http.Request) {
	s.service.MaintainForRead(s.now())
	window, progress, expired, err := s.service.WindowState(pathID(r), s.now())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"window": window, "progress": progress, "expired": expired})
}
func (s *Server) now() time.Time { return time.Now().UTC() }

func hasBlocking(values []domain.Assessment) bool {
	for _, value := range values {
		if value.IsBlocking() || value.IsInformational() && value.Label == "operator-note" {
			return true
		}
	}
	return domain.HasAssessment(values, "signal-strength")
}
