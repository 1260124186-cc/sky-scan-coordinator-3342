package telemetry

import (
	"sync"
	"time"
)

type Record struct {
	Name          string    `json:"name"`
	ObservationID string    `json:"observation_id"`
	At            time.Time `json:"at"`
}
type Recorder struct {
	mu       sync.RWMutex
	limit    int
	records  []Record
	counters map[string]int
}

func NewRecorder(limit int) *Recorder {
	if limit < 1 {
		limit = 1
	}
	return &Recorder{limit: limit, records: make([]Record, 0, limit), counters: make(map[string]int)}
}
func (r *Recorder) Record(name, id string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.records = append(r.records, Record{Name: name, ObservationID: id, At: time.Now().UTC()})
	if len(r.records) > r.limit {
		r.records = r.records[len(r.records)-r.limit:]
	}
	r.counters[name]++
}
func (r *Recorder) Records() []Record {
	r.mu.RLock()
	defer r.mu.RUnlock()
	output := make([]Record, len(r.records))
	copy(output, r.records)
	return output
}
