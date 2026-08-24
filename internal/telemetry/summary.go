package telemetry

type Summary struct {
	TotalRecords int            `json:"total_records"`
	Counters     map[string]int `json:"counters"`
}

func (r *Recorder) Summary() Summary {
	r.mu.RLock()
	defer r.mu.RUnlock()
	counters := make(map[string]int, len(r.counters))
	for name, count := range r.counters {
		counters[name] = count
	}
	return Summary{TotalRecords: len(r.records), Counters: counters}
}
func (s Summary) CountFor(name string) int { return s.Counters[name] }
