package domain

import "time"

type Observation struct {
	ID            string         `json:"id"`
	Target        string         `json:"target"`
	Band          string         `json:"band"`
	Operator      string         `json:"operator"`
	WindowSeconds int            `json:"window_seconds"`
	Status        Status         `json:"status"`
	CreatedAt     time.Time      `json:"created_at"`
	ActivatedAt   *time.Time     `json:"activated_at,omitempty"`
	SealedAt      *time.Time     `json:"sealed_at,omitempty"`
	Frames        []Frame        `json:"frames"`
	Reviews       []Review       `json:"reviews"`
	Summary       QualitySummary `json:"summary"`
}

func NewObservation(id, target, band, operator string, window int, now time.Time) Observation {
	return Observation{ID: id, Target: target, Band: band, Operator: operator, WindowSeconds: window, Status: StatusDraft, CreatedAt: now, Frames: make([]Frame, 0), Reviews: make([]Review, 0)}
}
func (o *Observation) Activate(now time.Time) error {
	if o.Status != StatusDraft {
		return NewError("invalid_state", "observation %s cannot activate from %s", o.ID, o.Status)
	}
	o.Status = StatusActive
	o.ActivatedAt = &now
	return nil
}
func (o *Observation) AddFrame(frame Frame) error {
	if !o.Status.CanAcceptFrames() {
		return NewError("invalid_state", "observation %s does not accept frames", o.ID)
	}
	if len(o.Frames) > 0 && frame.Sequence <= o.Frames[len(o.Frames)-1].Sequence {
		return NewError("sequence", "frame sequence must increase")
	}
	o.Frames = append(o.Frames, frame)
	if o.Status == StatusActive {
		o.Status = StatusReviewing
	}
	return nil
}
func (o *Observation) AddReview(review Review) error {
	if !o.Status.CanAcceptReviews() {
		return NewError("invalid_state", "observation %s does not accept reviews", o.ID)
	}
	o.Reviews = append(o.Reviews, review)
	return nil
}
func (o *Observation) Seal(now time.Time) error {
	if o.Status.IsTerminal() {
		return NewError("invalid_state", "observation %s already sealed", o.ID)
	}
	o.Status = StatusSealed
	o.SealedAt = &now
	return nil
}
func (o Observation) Clone() Observation {
	copy := o
	copy.Frames = append([]Frame(nil), o.Frames...)
	copy.Reviews = append([]Review(nil), o.Reviews...)
	return copy
}
