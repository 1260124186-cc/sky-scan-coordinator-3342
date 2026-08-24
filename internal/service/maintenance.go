package service

import (
	"example.com/sky-scan-coordinator/internal/store"
	"time"
)

func (s *ObservationService) Maintain(now time.Time) {
	s.repo.TrimEvents(now, store.DefaultRetention())
}

func (s *ObservationService) MaintainForRead(now time.Time) {
	s.Maintain(now)
}
