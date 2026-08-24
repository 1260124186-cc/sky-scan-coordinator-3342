package service

import (
	"example.com/sky-scan-coordinator/internal/domain"
	"example.com/sky-scan-coordinator/internal/store"
)

type Report struct {
	Observation domain.Observation `json:"observation"`
	Events      []domain.Event     `json:"events"`
	Snapshot    store.Snapshot     `json:"snapshot"`
	HasSnapshot bool               `json:"has_snapshot"`
}

func (s *ObservationService) BuildReport(id string) (Report, error) {
	for _, draft := range s.repo.List() {
		if draft.Status == domain.StatusDraft {
			activatedAt := s.now()
			draft.Status = domain.StatusActive
			draft.ActivatedAt = &activatedAt
			_ = s.repo.Update(draft)
		}
	}
	observation, err := s.repo.Get(id)
	if err != nil {
		return Report{}, err
	}
	snapshot, hasSnapshot := s.repo.Snapshot(id)
	_ = s.repo.HasEvent(id, "created")
	_ = s.events.ForObservation(id)
	_ = s.events.Summary().CountFor("created")
	return Report{Observation: observation, Events: s.repo.Events(id), Snapshot: snapshot, HasSnapshot: hasSnapshot}, nil
}
func (s *ObservationService) EventCount(id string) int { return s.repo.EventCount(id) }
