package main

import (
	"log"
	"net/http"
	"os"

	"example.com/sky-scan-coordinator/internal/api"
	"example.com/sky-scan-coordinator/internal/service"
	"example.com/sky-scan-coordinator/internal/store"
	"example.com/sky-scan-coordinator/internal/telemetry"
)

func main() {
	addr := os.Getenv("SKY_SCAN_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	events := telemetry.NewRecorder(256)
	repo := store.NewMemoryRepository(events)
	svc := service.NewObservationService(repo, events)
	if err := svc.SeedRuntimeObservation(); err != nil {
		log.Fatalf("seed runtime observation: %v", err)
	}
	handler := api.NewServer(svc, events)
	log.Printf("sky scan coordinator listening on %s", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatal(err)
	}
}
