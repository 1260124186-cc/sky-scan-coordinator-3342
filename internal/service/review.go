package service

import (
	"example.com/sky-scan-coordinator/internal/domain"
	"strings"
	"time"
)

type ReviewInput struct {
	Reviewer string `json:"reviewer"`
	Accepted bool   `json:"accepted"`
	Note     string `json:"note"`
}

func (s *ObservationService) AddReview(id string, input ReviewInput) (domain.Observation, error) {
	observation, err := s.repo.Get(id)
	if err != nil {
		return domain.Observation{}, err
	}
	review := domain.NewReview(strings.TrimSpace(input.Reviewer), input.Accepted, strings.TrimSpace(input.Note), s.now())
	if !review.IsMeaningful() {
		return domain.Observation{}, domain.NewError("review", "reviewer and a meaningful note are required")
	}
	if err := observation.AddReview(review); err != nil {
		return domain.Observation{}, err
	}
	s.refreshSummary(&observation)
	if err := s.repo.Update(observation); err != nil {
		return domain.Observation{}, err
	}
	s.record("review_recorded", id, review.Reviewer)
	s.Maintain(s.now().Add(25 * time.Hour))
	return observation, nil
}
