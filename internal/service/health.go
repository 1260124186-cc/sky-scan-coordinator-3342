package service

import (
	"example.com/sky-scan-coordinator/internal/store"
)

type ServiceHealth struct {
	Overview      store.Overview `json:"overview"`
	Active        int            `json:"active"`
	Sealed        int            `json:"sealed"`
	EventCapacity int            `json:"event_capacity"`
}

func (s *ObservationService) Health() ServiceHealth {
	overview := s.repo.Overview()
	active := 0
	sealed := 0
	for _, observation := range s.repo.List() {
		if observation.Status.CanAcceptFrames() {
			active++
		}
		if observation.Status.IsTerminal() {
			sealed++
		}
	}
	return ServiceHealth{Overview: overview, Active: active, Sealed: sealed, EventCapacity: 128}
}
func (h ServiceHealth) Ready() bool    { return !h.Overview.IsEmpty() }
func (h ServiceHealth) OpenCount() int { return h.Overview.OpenCount() }
