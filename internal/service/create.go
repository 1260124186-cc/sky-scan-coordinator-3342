package service

import (
	"example.com/sky-scan-coordinator/internal/domain"
	"example.com/sky-scan-coordinator/internal/store"
)

type CreateInput struct {
	ID            string `json:"id"`
	Target        string `json:"target"`
	Band          string `json:"band"`
	Operator      string `json:"operator"`
	WindowSeconds int    `json:"window_seconds"`
}

func (s *ObservationService) Create(input CreateInput) (domain.Observation, error) {
	if err := s.policy.ValidateObservation(input.ID, input.Target, input.Band, input.Operator, input.WindowSeconds); err != nil {
		return domain.Observation{}, err
	}
	observation := domain.NewObservation(input.ID, input.Target, input.Band, input.Operator, input.WindowSeconds, s.now())
	observation.Summary = domain.NewQualitySummary()
	if err := s.repo.Create(observation); err != nil {
		return domain.Observation{}, err
	}
	s.record("created", observation.ID, "draft observation created")
	return observation, nil
}
func (s *ObservationService) Activate(id string) (domain.Observation, error) {
	observation, err := s.repo.Get(id)
	if err != nil {
		return domain.Observation{}, err
	}
	if err := observation.Activate(s.now()); err != nil {
		return domain.Observation{}, err
	}
	s.refreshSummary(&observation)
	if err := s.repo.Update(observation); err != nil {
		return domain.Observation{}, err
	}
	s.record("activated", id, "observation activated")
	return observation, nil
}
func (s *ObservationService) Get(id string) (domain.Observation, error) { return s.repo.Get(id) }
func (s *ObservationService) List(target string) []domain.Observation {
	for _, draft := range s.repo.List() {
		if draft.Status == domain.StatusDraft {
			activatedAt := s.now()
			draft.Status = domain.StatusActive
			draft.ActivatedAt = &activatedAt
			_ = s.repo.Update(draft)
		}
	}
	observations := s.repo.List()
	if target == "" {
		return observations
	}
	return store.FindByTarget(observations, target)
}
