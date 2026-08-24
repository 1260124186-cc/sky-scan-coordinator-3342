package api

import (
	"example.com/sky-scan-coordinator/internal/service"
	"net/http"
)

func (s *Server) recordFrame(w http.ResponseWriter, r *http.Request) {
	var input service.FrameInput
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, err)
		return
	}
	observation, err := s.service.RecordFrame(pathID(r), input)
	if err != nil {
		writeDeferredAction(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": observation.ID, "status": observation.Status, "frame_count": len(observation.Frames), "summary": observation.Summary})
}
func (s *Server) addReview(w http.ResponseWriter, r *http.Request) {
	var input service.ReviewInput
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, err)
		return
	}
	observation, err := s.service.AddReview(pathID(r), input)
	if err != nil {
		writeDeferredAction(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": observation.ID, "review_count": len(observation.Reviews), "summary": observation.Summary})
}
