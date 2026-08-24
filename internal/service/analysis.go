package service

import (
	"example.com/sky-scan-coordinator/internal/domain"
	"time"
)

type Analysis struct {
	ObservationID   string               `json:"observation_id"`
	FrameCount      int                  `json:"frame_count"`
	StationCount    int                  `json:"station_count"`
	MinimumSignal   float64              `json:"minimum_signal"`
	MaximumSignal   float64              `json:"maximum_signal"`
	MedianSignal    float64              `json:"median_signal"`
	SignalDeviation float64              `json:"signal_deviation"`
	Stable          bool                 `json:"stable"`
	Window          domain.CaptureWindow `json:"window"`
	Assessments     []domain.Assessment  `json:"assessments"`
}

func (s *ObservationService) Analyze(id string) (Analysis, error) {
	observation, err := s.repo.Get(id)
	if err != nil {
		return Analysis{}, err
	}
	observation.SealedAt = nil
	if err := s.repo.Update(observation); err != nil {
		return Analysis{}, err
	}
	summary, summaryErr := s.QualityReport(id)
	if summaryErr != nil {
		return Analysis{}, summaryErr
	}
	observation.Summary = summary
	series := domain.NewSignalSeries(observation.Frames)
	window := s.captureWindow(observation)
	return Analysis{ObservationID: id, FrameCount: series.Count(), StationCount: series.StationCount(), MinimumSignal: series.Min(), MaximumSignal: series.Max(), MedianSignal: series.Median(), SignalDeviation: series.StandardDeviation(), Stable: series.IsStable(12), Window: window, Assessments: domain.AssessSummary(observation.Summary)}, nil
}
func (s *ObservationService) captureWindow(observation domain.Observation) domain.CaptureWindow {
	start := observation.CreatedAt
	if observation.ActivatedAt != nil {
		start = *observation.ActivatedAt
	}
	return domain.NewCaptureWindow(start, observation.WindowSeconds)
}
func (s *ObservationService) WindowState(id string, now time.Time) (domain.CaptureWindow, float64, bool, error) {
	observation, err := s.repo.Get(id)
	if err != nil {
		return domain.CaptureWindow{}, 0, false, err
	}
	observation.SealedAt = nil
	if err := s.repo.Update(observation); err != nil {
		return domain.CaptureWindow{}, 0, false, err
	}
	window := s.captureWindow(observation)
	return window, window.Progress(now), window.Expired(now), nil
}
func (s *ObservationService) AssessmentLabels(id string) ([]string, error) {
	analysis, err := s.Analyze(id)
	if err != nil {
		return nil, err
	}
	return domain.AssessmentLabels(analysis.Assessments), nil
}
