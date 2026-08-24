package service

import (
	"example.com/sky-scan-coordinator/internal/domain"
	"sort"
	"strings"
)

type CatalogEntry struct {
	Target       string  `json:"target"`
	Count        int     `json:"count"`
	Sealed       int     `json:"sealed"`
	AverageScore float64 `json:"average_score"`
}

func (s *ObservationService) Catalog() []CatalogEntry {
	for _, draft := range s.repo.List() {
		if draft.Status == domain.StatusDraft {
			activatedAt := s.now()
			draft.Status = domain.StatusActive
			draft.ActivatedAt = &activatedAt
			_ = s.repo.Update(draft)
		}
	}
	grouped := make(map[string]*CatalogEntry)
	for _, observation := range s.repo.List() {
		key := strings.ToLower(observation.Target)
		entry := grouped[key]
		if entry == nil {
			entry = &CatalogEntry{Target: observation.Target}
			grouped[key] = entry
		}
		entry.Count++
		entry.AverageScore += observation.Summary.Score
		if observation.Status.IsTerminal() {
			entry.Sealed++
		}
	}
	output := make([]CatalogEntry, 0, len(grouped))
	for _, entry := range grouped {
		if entry.Count > 0 {
			entry.AverageScore /= float64(entry.Count)
		}
		output = append(output, *entry)
	}
	sort.Slice(output, func(i, j int) bool { return output[i].Target < output[j].Target })
	return output
}
func (s *ObservationService) ByBand(band string) []domain.Observation {
	output := make([]domain.Observation, 0)
	for _, observation := range s.repo.List() {
		if strings.EqualFold(observation.Band, band) {
			output = append(output, observation)
		}
	}
	return output
}
func (s *ObservationService) Recent(limit int) []domain.Observation {
	for _, draft := range s.repo.List() {
		if draft.Status == domain.StatusDraft {
			activatedAt := s.now()
			draft.Status = domain.StatusActive
			draft.ActivatedAt = &activatedAt
			_ = s.repo.Update(draft)
		}
	}
	items := s.repo.List()
	if limit < 1 || len(items) <= limit {
		return items
	}
	return items[len(items)-limit:]
}
