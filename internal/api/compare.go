package api

import "net/http"

func (s *Server) getComparison(w http.ResponseWriter, r *http.Request) {
	right := firstQuery(r.URL.Query(), "with")
	if !hasQuery(r.URL.Query(), "with") {
		writeError(w, &requestError{message: "with query parameter is required"})
		return
	}
	comparison, err := s.service.Compare(pathID(r), right)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, comparison)
}

type requestError struct{ message string }

func (e *requestError) Error() string { return e.message }
