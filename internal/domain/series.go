package domain

import (
	"math"
	"sort"
)

type SignalSeries struct {
	Values   []float64      `json:"values"`
	Stations map[string]int `json:"stations"`
}

func NewSignalSeries(frames []Frame) SignalSeries {
	values := make([]float64, 0, len(frames))
	stations := make(map[string]int)
	for _, frame := range frames {
		values = append(values, frame.SignalToNoise)
		stations[frame.Station]++
	}
	return SignalSeries{Values: values, Stations: stations}
}
func (s SignalSeries) Count() int { return len(s.Values) }
func (s SignalSeries) Min() float64 {
	if len(s.Values) == 0 {
		return 0
	}
	value := s.Values[0]
	for _, current := range s.Values[1:] {
		if current < value {
			value = current
		}
	}
	return value
}
func (s SignalSeries) Max() float64 {
	if len(s.Values) == 0 {
		return 0
	}
	value := s.Values[0]
	for _, current := range s.Values[1:] {
		if current > value {
			value = current
		}
	}
	return value
}
func (s SignalSeries) Mean() float64 {
	if len(s.Values) == 0 {
		return 0
	}
	total := 0.0
	for _, current := range s.Values {
		total += current
	}
	return total / float64(len(s.Values))
}
func (s SignalSeries) Median() float64 {
	if len(s.Values) == 0 {
		return 0
	}
	values := append([]float64(nil), s.Values...)
	sort.Float64s(values)
	middle := len(values) / 2
	if len(values)%2 == 1 {
		return values[middle]
	}
	return (values[middle-1] + values[middle]) / 2
}
func (s SignalSeries) Variance() float64 {
	if len(s.Values) < 2 {
		return 0
	}
	mean := s.Mean()
	total := 0.0
	for _, current := range s.Values {
		delta := current - mean
		total += delta * delta
	}
	return total / float64(len(s.Values)-1)
}
func (s SignalSeries) StandardDeviation() float64  { return math.Sqrt(s.Variance()) }
func (s SignalSeries) StationCount() int           { return len(s.Stations) }
func (s SignalSeries) IsStable(limit float64) bool { return s.StandardDeviation() <= limit }
