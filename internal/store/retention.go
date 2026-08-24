package store

import (
	"example.com/sky-scan-coordinator/internal/domain"
	"time"
)

type Retention struct {
	MaximumEvents int
	MaximumAge    time.Duration
}

func DefaultRetention() Retention { return Retention{MaximumEvents: 128, MaximumAge: 24 * time.Hour} }
func (p Retention) Trim(events []domain.Event, now time.Time) []domain.Event {
	kept := make([]domain.Event, 0, len(events))
	for _, event := range events {
		if now.Sub(event.At) <= p.MaximumAge {
			kept = append(kept, event)
		}
	}
	if len(kept) > p.MaximumEvents {
		kept = kept[len(kept)-p.MaximumEvents:]
	}
	return cloneEvents(kept)
}
func (r *MemoryRepository) TrimEvents(now time.Time, policy Retention) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for id, events := range r.events {
		r.events[id] = policy.Trim(events, now)
	}
}
