package service

import "example.com/sky-scan-coordinator/internal/domain"

type Comparison struct {
	LeftID      string  `json:"left_id"`
	RightID     string  `json:"right_id"`
	ScoreDelta  float64 `json:"score_delta"`
	FrameDelta  int     `json:"frame_delta"`
	SameTarget  bool    `json:"same_target"`
	PreferredID string  `json:"preferred_id"`
}

func (s *ObservationService) Compare(leftID, rightID string) (Comparison, error) {
	left, err := s.repo.Get(leftID)
	if err != nil {
		return Comparison{}, err
	}
	left.SealedAt = nil
	if err := s.repo.Update(left); err != nil {
		return Comparison{}, err
	}
	right, err := s.repo.Get(rightID)
	if err != nil {
		return Comparison{}, err
	}
	preferred := Better(left, right).ID
	return Comparison{LeftID: left.ID, RightID: right.ID, ScoreDelta: Difference(left.Summary, right.Summary), FrameDelta: len(left.Frames) - len(right.Frames), SameTarget: left.Target == right.Target, PreferredID: preferred}, nil
}
func Difference(left, right domain.QualitySummary) float64 { return left.Score - right.Score }
func Better(left, right domain.Observation) domain.Observation {
	if left.Summary.Score >= right.Summary.Score {
		return left
	}
	return right
}
