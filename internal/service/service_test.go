package service_test

import (
	"example.com/sky-scan-coordinator/internal/service"
	"example.com/sky-scan-coordinator/internal/store"
	"example.com/sky-scan-coordinator/internal/telemetry"
	"testing"
)

func TestObservationCanBeSealedAfterEvidenceAndReview(t *testing.T) {
	events := telemetry.NewRecorder(32)
	svc := service.NewObservationService(store.NewMemoryRepository(events), events)
	observation, err := svc.Create(service.CreateInput{ID: "test-observation", Target: "Vega", Band: "S", Operator: "tester", WindowSeconds: 120})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = svc.Activate(observation.ID); err != nil {
		t.Fatal(err)
	}
	for sequence := 1; sequence <= 3; sequence++ {
		if _, err = svc.RecordFrame(observation.ID, service.FrameInput{Station: "station", Sequence: sequence, SignalToNoise: 20}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = svc.AddReview(observation.ID, service.ReviewInput{Reviewer: "reviewer", Accepted: true, Note: "signal coverage accepted"}); err != nil {
		t.Fatal(err)
	}
	sealed, err := svc.Seal(observation.ID, service.SealInput{Reviewer: "reviewer"})
	if err != nil {
		t.Fatal(err)
	}
	if !sealed.Status.IsTerminal() {
		t.Fatalf("expected terminal status, got %s", sealed.Status)
	}
}
