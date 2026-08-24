package store

import "example.com/sky-scan-coordinator/internal/domain"

type Repository interface {
	Create(domain.Observation) error
	Get(string) (domain.Observation, error)
	Update(domain.Observation) error
	List() []domain.Observation
	Events(string) []domain.Event
	Snapshot(string) (Snapshot, bool)
}
