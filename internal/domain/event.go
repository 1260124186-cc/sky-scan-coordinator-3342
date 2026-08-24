package domain

import "time"

type Event struct {
	Type          string    `json:"type"`
	ObservationID string    `json:"observation_id"`
	At            time.Time `json:"at"`
	Detail        string    `json:"detail"`
}

func NewEvent(kind, id, detail string, now time.Time) Event {
	return Event{Type: kind, ObservationID: id, Detail: detail, At: now}
}
func (e Event) Clone() Event { return e }
