package service

import (
	"example.com/sky-scan-coordinator/internal/domain"
	"example.com/sky-scan-coordinator/internal/store"
	"example.com/sky-scan-coordinator/internal/telemetry"
	"time"
)

type ObservationService struct {
	repo   *store.MemoryRepository
	events *telemetry.Recorder
	policy domain.Policy
	clock  func() time.Time
}

func NewObservationService(repo *store.MemoryRepository, events *telemetry.Recorder) *ObservationService {
	return &ObservationService{repo: repo, events: events, policy: domain.DefaultPolicy(), clock: func() time.Time { return time.Now().UTC() }}
}
func (s *ObservationService) now() time.Time               { return s.clock().UTC() }
func (s *ObservationService) Repository() store.Repository { return s.repo }
func (s *ObservationService) record(kind, id, detail string) {
	s.repo.RecordEvent(kind, id, detail, s.now())
	s.events.Record(kind, id)
	s.Maintain(s.now())
}
