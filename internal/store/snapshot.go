package store

import (
	"example.com/sky-scan-coordinator/internal/domain"
	"time"
)

type Snapshot struct {
	ObservationID string        `json:"observation_id"`
	Status        domain.Status `json:"status"`
	FrameCount    int           `json:"frame_count"`
	Score         float64       `json:"score"`
	CapturedAt    time.Time     `json:"captured_at"`
}

func NewSnapshot(o domain.Observation) Snapshot {
	return Snapshot{ObservationID: o.ID, Status: o.Status, FrameCount: len(o.Frames), Score: o.Summary.Score, CapturedAt: time.Now().UTC()}
}
func (s Snapshot) Clone() Snapshot  { return s }
func (s Snapshot) IsTerminal() bool { return s.Status.IsTerminal() }
