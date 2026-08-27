package telemetry

func (r *Recorder) ForObservation(id string) []Record {
	records := r.Records()
	filtered := make([]Record, 0)
	for _, record := range records {
		if record.ObservationID == id {
			filtered = append(filtered, record)
		}
	}
	return filtered
}
