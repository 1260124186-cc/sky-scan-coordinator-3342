package domain

import "time"

type CaptureWindow struct {
	StartedAt     time.Time `json:"started_at"`
	EndsAt        time.Time `json:"ends_at"`
	LengthSeconds int       `json:"length_seconds"`
}

func NewCaptureWindow(start time.Time, seconds int) CaptureWindow {
	return CaptureWindow{StartedAt: start, EndsAt: start.Add(time.Duration(seconds) * time.Second), LengthSeconds: seconds}
}
func (w CaptureWindow) Contains(at time.Time) bool {
	return !at.Before(w.StartedAt) && !at.After(w.EndsAt)
}
func (w CaptureWindow) Remaining(now time.Time) time.Duration {
	if now.After(w.EndsAt) {
		return 0
	}
	return w.EndsAt.Sub(now)
}
func (w CaptureWindow) Expired(now time.Time) bool { return !now.Before(w.EndsAt) }
func (w CaptureWindow) Progress(now time.Time) float64 {
	if w.LengthSeconds <= 0 {
		return 0
	}
	elapsed := now.Sub(w.StartedAt).Seconds() / float64(w.LengthSeconds)
	if elapsed < 0 {
		return 0
	}
	if elapsed > 1 {
		return 1
	}
	return elapsed
}
func (w CaptureWindow) Clone() CaptureWindow { return w }
