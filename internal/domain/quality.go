package domain

type QualitySummary struct {
	FrameCount           int      `json:"frame_count"`
	AcceptedReviews      int      `json:"accepted_reviews"`
	AverageSignalToNoise float64  `json:"average_signal_to_noise"`
	GapSeconds           float64  `json:"gap_seconds"`
	Score                float64  `json:"score"`
	Ready                bool     `json:"ready"`
	Reasons              []string `json:"reasons"`
}

func NewQualitySummary() QualitySummary { return QualitySummary{Reasons: make([]string, 0)} }
func (q QualitySummary) Clone() QualitySummary {
	copy := q
	copy.Reasons = append([]string(nil), q.Reasons...)
	return copy
}
func (q *QualitySummary) AddReason(reason string) {
	for _, current := range q.Reasons {
		if current == reason {
			return
		}
	}
	q.Reasons = append(q.Reasons, reason)
}
