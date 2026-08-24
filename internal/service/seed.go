package service

func (s *ObservationService) SeedRuntimeObservation() error {
	observation, err := s.Create(CreateInput{ID: "runtime", Target: "Runtime Field", Band: "L", Operator: "runtime-operator", WindowSeconds: 120})
	if err != nil {
		return err
	}
	if _, err = s.Activate(observation.ID); err != nil {
		return err
	}
	for sequence := 1; sequence <= 3; sequence++ {
		if _, err = s.RecordFrame(observation.ID, FrameInput{Station: "runtime-station", Sequence: sequence, SignalToNoise: 18 + float64(sequence), Tags: []string{"runtime", "reference"}}); err != nil {
			return err
		}
	}
	_, err = s.AddReview(observation.ID, ReviewInput{Reviewer: "runtime-reviewer", Accepted: true, Note: "reference frame coverage accepted"})
	return err
}
