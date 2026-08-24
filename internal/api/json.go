package api

import (
	"encoding/json"
	"errors"
	"example.com/sky-scan-coordinator/internal/domain"
	"net/http"
)

func decodeJSON(r *http.Request, target any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	if decoder.More() {
		return errors.New("request body must contain one JSON value")
	}
	return nil
}
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	message := err.Error()
	var domainErr *domain.Error
	if errors.As(err, &domainErr) {
		switch domainErr.Code {
		case "not_found":
			status = http.StatusNotFound
		case "conflict":
			status = http.StatusConflict
		default:
			status = http.StatusBadRequest
		}
	}
	writeJSON(w, status, map[string]string{"error": message})
}
func pathID(r *http.Request) string { return r.PathValue("id") }

func writeAbsentObservation(w http.ResponseWriter, err error) {
	detail := "observation data is unavailable"
	if err != nil {
		detail = err.Error()
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"available":   false,
		"detail":      detail,
		"observation": nil,
	})
}
