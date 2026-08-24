package api

import (
    "bytes"
    "encoding/json"
    "example.com/sky-scan-coordinator/internal/service"
    "example.com/sky-scan-coordinator/internal/store"
    "example.com/sky-scan-coordinator/internal/telemetry"
    "net/http"
    "net/http/httptest"
    "testing"
)

type testEnvironment struct {
    handler http.Handler
    repo    *store.MemoryRepository
}

func newTestEnvironment() testEnvironment {
    events := telemetry.NewRecorder(512)
    repo := store.NewMemoryRepository(events)
    svc := service.NewObservationService(repo, events)
    return testEnvironment{handler: NewServer(svc, events), repo: repo}
}

func jsonRequest(t *testing.T, handler http.Handler, method, path string, body any) *httptest.ResponseRecorder {
    t.Helper()
    var payload []byte
    if body != nil {
        var err error
        payload, err = json.Marshal(body)
        if err != nil { t.Fatal(err) }
    }
    request := httptest.NewRequest(method, path, bytes.NewReader(payload))
    request.Header.Set("Content-Type", "application/json")
    recorder := httptest.NewRecorder()
    handler.ServeHTTP(recorder, request)
    return recorder
}

func createObservationForTest(t *testing.T, handler http.Handler, id string) {
    t.Helper()
    response := jsonRequest(t, handler, http.MethodPost, "/observations", map[string]any{"id": id, "target": "Vega", "band": "S", "operator": "tester", "window_seconds": 120})
    if response.Code != http.StatusCreated { t.Fatalf("create status = %d: %s", response.Code, response.Body.String()) }
}

func activateObservationForTest(t *testing.T, handler http.Handler, id string) {
    t.Helper()
    response := jsonRequest(t, handler, http.MethodPost, "/observations/"+id+"/activate", nil)
    if response.Code != http.StatusOK { t.Fatalf("activate status = %d: %s", response.Code, response.Body.String()) }
}

func TestDashboardReadsDoNotDiscardLiveSessions(t *testing.T) {
    paths:=[]string{"/catalog","/recent","/service-health","/telemetry"}
    for index,path:=range paths { t.Run(path,func(t *testing.T) { env:=newTestEnvironment(); id:="dashboard-session-"+string(rune('a'+index)); createObservationForTest(t,env.handler,id); dashboard:=jsonRequest(t,env.handler,http.MethodGet,path,nil); if dashboard.Code!=http.StatusOK { t.Fatalf("dashboard status=%d: %s",dashboard.Code,dashboard.Body.String()) }; lookup:=jsonRequest(t,env.handler,http.MethodGet,"/observations/"+id,nil); if lookup.Code!=http.StatusOK { t.Fatalf("dashboard read discarded %s: HTTP %d: %s",id,lookup.Code,lookup.Body.String()) } }) }
}
