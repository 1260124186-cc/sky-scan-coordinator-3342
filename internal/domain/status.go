package domain

type Status string

const (
	StatusDraft     Status = "draft"
	StatusActive    Status = "active"
	StatusReviewing Status = "reviewing"
	StatusSealed    Status = "sealed"
)

func (s Status) CanAcceptFrames() bool  { return s == StatusActive || s == StatusReviewing }
func (s Status) CanAcceptReviews() bool { return s == StatusActive || s == StatusReviewing }
func (s Status) IsTerminal() bool       { return s == StatusSealed }
