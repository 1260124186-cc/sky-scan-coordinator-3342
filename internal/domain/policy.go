package domain

import (
	"strings"
	"time"
)

type Policy struct {
	MinimumFrames        int
	MinimumSignalToNoise float64
	MinimumScore         float64
	ActivationSkew       time.Duration
	ReviewFreshness      time.Duration
}

func DefaultPolicy() Policy {
	return Policy{MinimumFrames: 3, MinimumSignalToNoise: 8, MinimumScore: 55, ActivationSkew: 15 * time.Minute, ReviewFreshness: 2 * time.Hour}
}
func (p Policy) ValidateObservation(id, target, band, operator string, window int) error {
	if len(strings.TrimSpace(id)) < 3 {
		return NewError("id", "observation id must contain at least three characters")
	}
	if strings.TrimSpace(target) == "" {
		return NewError("target", "target is required")
	}
	if strings.TrimSpace(band) == "" {
		return NewError("band", "band is required")
	}
	if strings.TrimSpace(operator) == "" {
		return NewError("operator", "operator is required")
	}
	if window < 30 || window > 86400 {
		return NewError("window", "window_seconds must be between 30 and 86400")
	}
	return nil
}
func (p Policy) ValidateFrame(o Observation, frame Frame, now time.Time) error {
	if !frame.IsUsable() {
		return NewError("frame", "frame values are outside allowed signal range")
	}
	if o.ActivatedAt == nil {
		return NewError("state", "observation has no activation time")
	}
	if frame.CapturedAt.Before(o.ActivatedAt.Add(-p.ActivationSkew)) || frame.CapturedAt.After(now.Add(p.ActivationSkew)) {
		return NewError("frame_time", "frame capture time is outside allowed skew")
	}
	return nil
}
func (p Policy) CanSeal(o Observation, now time.Time) error {
	if len(o.Frames) < p.MinimumFrames {
		return NewError("evidence", "at least %d frames are required", p.MinimumFrames)
	}
	if AcceptedReviewCount(o.Reviews) == 0 {
		return NewError("review", "an accepted review is required")
	}
	latest, ok := LatestReview(o.Reviews)
	if !ok || !latest.Accepted || !latest.IsRecent(now, p.ReviewFreshness) {
		return NewError("review", "a recent accepted review is required")
	}
	if o.Summary.Score < p.MinimumScore {
		return NewError("quality", "quality score %.2f is below %.2f", o.Summary.Score, p.MinimumScore)
	}
	return nil
}
