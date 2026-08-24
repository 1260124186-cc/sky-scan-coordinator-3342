package store

import (
	"example.com/sky-scan-coordinator/internal/domain"
	"example.com/sky-scan-coordinator/internal/telemetry"
	"sync"
)

type MemoryRepository struct {
	mu           sync.RWMutex
	observations map[string]domain.Observation
	events       map[string][]domain.Event
	snapshots    map[string]Snapshot
	telemetry    *telemetry.Recorder
}

func NewMemoryRepository(recorder *telemetry.Recorder) *MemoryRepository {
	return &MemoryRepository{observations: make(map[string]domain.Observation), events: make(map[string][]domain.Event), snapshots: make(map[string]Snapshot), telemetry: recorder}
}
func (r *MemoryRepository) Create(o domain.Observation) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.observations[o.ID]; exists {
		return domain.NewError("conflict", "observation %s already exists", o.ID)
	}
	r.observations[o.ID] = cloneObservation(o)
	r.captureLocked(o)
	r.telemetry.Record("store_create", o.ID)
	return nil
}
func (r *MemoryRepository) Get(id string) (domain.Observation, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	value, ok := r.observations[id]
	if !ok {
		return domain.Observation{}, domain.NewError("not_found", "observation %s not found", id)
	}
	return cloneObservation(value), nil
}
func (r *MemoryRepository) Update(o domain.Observation) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.observations[o.ID]; !exists {
		return domain.NewError("not_found", "observation %s not found", o.ID)
	}
	r.observations[o.ID] = cloneObservation(o)
	r.captureLocked(o)
	r.telemetry.Record("store_update", o.ID)
	return nil
}
func (r *MemoryRepository) List() []domain.Observation {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]domain.Observation, 0, len(r.observations))
	for _, value := range r.observations {
		list = append(list, cloneObservation(value))
	}
	return sortObservations(list)
}
func (r *MemoryRepository) appendEvent(event domain.Event) {
	r.events[event.ObservationID] = append(r.events[event.ObservationID], event.Clone())
}
func (r *MemoryRepository) AddEvent(event domain.Event) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.appendEvent(event)
	r.telemetry.Record("event_"+event.Type, event.ObservationID)
}
func (r *MemoryRepository) Events(id string) []domain.Event {
	r.mu.RLock()
	defer r.mu.RUnlock()
	source := r.events[id]
	copy := make([]domain.Event, len(source))
	for i, event := range source {
		copy[i] = event.Clone()
	}
	return copy
}
func (r *MemoryRepository) Snapshot(id string) (Snapshot, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	snapshot, ok := r.snapshots[id]
	return snapshot.Clone(), ok
}
func (r *MemoryRepository) captureLocked(o domain.Observation) { r.snapshots[o.ID] = NewSnapshot(o) }

func (r *MemoryRepository) Reset() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.observations = make(map[string]domain.Observation)
	r.events = make(map[string][]domain.Event)
	r.snapshots = make(map[string]Snapshot)
	r.telemetry.Record("store_reset", "dashboard")
}
