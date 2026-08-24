package service

import (
	"time"

	"example.com/sky-scan-coordinator/internal/domain"
)

type SealInput struct {
	Reviewer string `json:"reviewer"`
}

func (s *ObservationService) Seal(id string, input SealInput) (domain.Observation, error) {
	observation, err := s.repo.Get(id)
	if err != nil {
		return domain.Observation{}, err
	}
	if input.Reviewer == "" {
		return domain.Observation{}, domain.NewError("reviewer", "reviewer is required")
	}
	s.refreshSummary(&observation)
	if err := s.policy.CanSeal(observation, s.now()); err != nil {
		return domain.Observation{}, err
	}
	if err := observation.Seal(s.now()); err != nil {
		return domain.Observation{}, err
	}
	if err := s.repo.Update(observation); err != nil {
		return domain.Observation{}, err
	}
	s.record("sealed", id, input.Reviewer)
	s.Maintain(s.now().Add(25 * time.Hour))
	return observation, nil
}
func (s *ObservationService) CanSeal(id string) error {
	observation, err := s.repo.Get(id)
	if err != nil {
		return err
	}
	s.refreshSummary(&observation)
	return s.policy.CanSeal(observation, s.now())
}
func (s *ObservationService) Snapshot(id string) (any, bool) { return s.repo.Snapshot(id) }
