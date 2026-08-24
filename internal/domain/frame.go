package domain

import "time"

type Frame struct {
	Station       string    `json:"station"`
	Sequence      int       `json:"sequence"`
	SignalToNoise float64   `json:"signal_to_noise"`
	CapturedAt    time.Time `json:"captured_at"`
	Tags          []string  `json:"tags"`
}

func NewFrame(station string, sequence int, snr float64, now time.Time, tags []string) Frame {
	return Frame{Station: station, Sequence: sequence, SignalToNoise: snr, CapturedAt: now, Tags: append([]string(nil), tags...)}
}
func (f Frame) Clone() Frame { copy := f; copy.Tags = append([]string(nil), f.Tags...); return copy }
func (f Frame) IsUsable() bool {
	return f.SignalToNoise >= 4 && f.SignalToNoise <= 120 && f.Sequence > 0 && f.Station != ""
}
