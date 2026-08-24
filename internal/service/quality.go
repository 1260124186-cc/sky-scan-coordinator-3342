package service

import (
	"example.com/sky-scan-coordinator/internal/domain"
	"math"
	"sort"
	"time"
)

func (s *ObservationService) refreshSummary(observation *domain.Observation) {
	summary := domain.NewQualitySummary()
	summary.FrameCount = len(observation.Frames)
	summary.AcceptedReviews = domain.AcceptedReviewCount(observation.Reviews)
	if len(observation.Frames) == 0 {
		summary.AddReason("no_frames")
		observation.Summary = summary
		return
	}
	summary.AverageSignalToNoise = averageSignal(observation.Frames)
	summary.GapSeconds = largestGap(observation.Frames)
	score := summary.AverageSignalToNoise*4 + float64(summary.FrameCount)*6 - float64(summary.GapSeconds)*0.2 + float64(summary.AcceptedReviews)*8
	summary.Score = math.Max(0, math.Min(100, score))
	if summary.FrameCount < s.policy.MinimumFrames {
		summary.AddReason("insufficient_frames")
	}
	if summary.AverageSignalToNoise < s.policy.MinimumSignalToNoise {
		summary.AddReason("weak_signal")
	}
	if summary.AcceptedReviews == 0 {
		summary.AddReason("missing_accepted_review")
	}
	if summary.Score < s.policy.MinimumScore {
		summary.AddReason("score_below_threshold")
	}
	summary.Ready = len(summary.Reasons) == 0
	observation.Summary = summary
}
func averageSignal(frames []domain.Frame) float64 {
	total := 0.0
	for _, frame := range frames {
		total += frame.SignalToNoise
	}
	return total / float64(len(frames))
}
func largestGap(frames []domain.Frame) float64 {
	if len(frames) < 2 {
		return 0
	}
	times := make([]time.Time, 0, len(frames))
	for _, frame := range frames {
		times = append(times, frame.CapturedAt)
	}
	sort.Slice(times, func(i, j int) bool { return times[i].Before(times[j]) })
	largest := time.Duration(0)
	for i := 1; i < len(times); i++ {
		if gap := times[i].Sub(times[i-1]); gap > largest {
			largest = gap
		}
	}
	return largest.Seconds()
}
func (s *ObservationService) QualityReport(id string) (domain.QualitySummary, error) {
	observation, err := s.repo.Get(id)
	if err != nil {
		return domain.QualitySummary{}, err
	}
	return observation.Summary.Clone(), nil
}
