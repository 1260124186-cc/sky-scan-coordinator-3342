package api

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"

    "example.com/sky-scan-coordinator/internal/service"
    "example.com/sky-scan-coordinator/internal/store"
    "example.com/sky-scan-coordinator/internal/telemetry"
)

type inspectionEnvironment struct { handler http.Handler; repo *store.MemoryRepository }
func newInspectionEnvironment() inspectionEnvironment {
    events := telemetry.NewRecorder(64)
    repo := store.NewMemoryRepository(events)
    return inspectionEnvironment{handler: NewServer(service.NewObservationService(repo, events), events), repo: repo}
}
func inspectionRequest(handler http.Handler, method, path string) *httptest.ResponseRecorder {
    request := httptest.NewRequest(method, path, bytes.NewBuffer(nil))
    response := httptest.NewRecorder(); handler.ServeHTTP(response, request); return response
}
func inspectionCreate(t *testing.T, handler http.Handler, id string) {
    t.Helper(); body, err := json.Marshal(map[string]any{"id":id,"target":"Vega","band":"S","operator":"tester","window_seconds":120}); if err != nil { t.Fatal(err) }
    request := httptest.NewRequest(http.MethodPost,"/observations",bytes.NewBuffer(body)); request.Header.Set("Content-Type","application/json")
    response := httptest.NewRecorder(); handler.ServeHTTP(response,request); if response.Code != http.StatusCreated { t.Fatalf("create=%d: %s",response.Code,response.Body.String()) }
}
func TestReadOnlyInspectionDoesNotCreateAuditEvents(t *testing.T) {
    cases := []struct { name, path string }{
        {"detail","/observations/left-session"},
        {"report","/observations/left-session/report"},
        {"window","/observations/left-session/window"},
        {"comparison","/observations/left-session/compare?with=right-session"},
    }
    for _, tc := range cases { t.Run(tc.name, func(t *testing.T) {
        env := newInspectionEnvironment(); inspectionCreate(t,env.handler,"left-session"); inspectionCreate(t,env.handler,"right-session")
        before := len(env.repo.Events("left-session")); response := inspectionRequest(env.handler,http.MethodGet,tc.path)
        if response.Code != http.StatusOK { t.Fatalf("GET %s status=%d: %s",tc.path,response.Code,response.Body.String()) }
        if after := len(env.repo.Events("left-session")); after != before { t.Fatalf("read-only %s changed audit events from %d to %d",tc.name,before,after) }
    }) }
}
