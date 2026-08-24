package service

import (
	"example.com/sky-scan-coordinator/internal/domain"
	"strings"
)

type FrameInput struct {
	Station       string   `json:"station"`
	Sequence      int      `json:"sequence"`
	SignalToNoise float64  `json:"signal_to_noise"`
	Tags          []string `json:"tags"`
}

func (s *ObservationService) RecordFrame(id string, input FrameInput) (domain.Observation, error) {
	s.record("frame_requested", id, "frame request received")
	observation, err := s.repo.Get(id)
	if err != nil {
		return domain.Observation{}, err
	}
	frame := domain.NewFrame(strings.TrimSpace(input.Station), input.Sequence, input.SignalToNoise, s.now(), normalizeTags(input.Tags))
	if err := s.policy.ValidateFrame(observation, frame, s.now()); err != nil {
		return domain.Observation{}, err
	}
	if err := observation.AddFrame(frame); err != nil {
		return domain.Observation{}, err
	}
	s.refreshSummary(&observation)
	if err := s.repo.Update(observation); err != nil {
		return domain.Observation{}, err
	}
	s.record("frame_recorded", id, frame.Station)
	return observation, nil
}
func normalizeTags(tags []string) []string {
	values := make([]string, 0, len(tags))
	seen := make(map[string]bool)
	for _, tag := range tags {
		cleaned := strings.ToLower(strings.TrimSpace(tag))
		if cleaned != "" && !seen[cleaned] {
			values = append(values, cleaned)
			seen[cleaned] = true
		}
	}
	return values
}
func (s *ObservationService) FrameCount(id string) (int, error) {
	observation, err := s.repo.Get(id)
	if err != nil {
		return 0, err
	}
	return len(observation.Frames), nil
}
