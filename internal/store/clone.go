package store

import "example.com/sky-scan-coordinator/internal/domain"

func cloneObservation(source domain.Observation) domain.Observation {
	copy := source.Clone()
	for i := range copy.Frames {
		copy.Frames[i] = copy.Frames[i].Clone()
	}
	copy.Summary = copy.Summary.Clone()
	return copy
}
func cloneEvents(source []domain.Event) []domain.Event {
	output := make([]domain.Event, len(source))
	for i, event := range source {
		output[i] = event.Clone()
	}
	return output
}
