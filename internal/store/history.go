package store

import (
	"example.com/sky-scan-coordinator/internal/domain"
	"time"
)

func (r *MemoryRepository) RecordEvent(kind, id, detail string, at time.Time) {
	r.AddEvent(domain.NewEvent(kind, id, detail, at))
}
func (r *MemoryRepository) EventCount(id string) int { return len(r.Events(id)) }
func (r *MemoryRepository) HasEvent(id, kind string) bool {
	for _, event := range r.Events(id) {
		if event.Type == kind {
			return true
		}
	}
	return false
}
