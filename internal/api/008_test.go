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

func lifecycleHandler() http.Handler {
    events := telemetry.NewRecorder(64)
    repo := store.NewMemoryRepository(events)
    return NewServer(service.NewObservationService(repo, events), events)
}
func lifecycleRequest(handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
    request := httptest.NewRequest(method, path, bytes.NewBufferString(body))
    request.Header.Set("Content-Type", "application/json")
    response := httptest.NewRecorder()
    handler.ServeHTTP(response, request)
    return response
}
func lifecycleCreate(t *testing.T, handler http.Handler, id string) {
    t.Helper()
    body, err := json.Marshal(map[string]any{"id": id, "target": "Vega", "band": "S", "operator": "tester", "window_seconds": 120})
    if err != nil { t.Fatal(err) }
    response := lifecycleRequest(handler, http.MethodPost, "/observations", string(body))
    if response.Code != http.StatusCreated { t.Fatalf("create status=%d: %s", response.Code, response.Body.String()) }
}

func TestLifecycleRejectionsAreNotAcknowledged(t *testing.T) {
    cases := []struct { name string; prepare func(t *testing.T, handler http.Handler); method, path, body string }{
        {"activate_twice", func(t *testing.T, h http.Handler) { lifecycleCreate(t,h,"activate-case"); if r:=lifecycleRequest(h,http.MethodPost,"/observations/activate-case/activate",""); r.Code!=http.StatusOK { t.Fatalf("initial activate=%d",r.Code) } }, http.MethodPost, "/observations/activate-case/activate", ""},
        {"frame_before_activation", func(t *testing.T, h http.Handler) { lifecycleCreate(t,h,"frame-case") }, http.MethodPost, "/observations/frame-case/frames", `{"station":"north","sequence":1,"signal_to_noise":20}`},
        {"review_before_activation", func(t *testing.T, h http.Handler) { lifecycleCreate(t,h,"review-case") }, http.MethodPost, "/observations/review-case/reviews", `{"reviewer":"science","accepted":true,"note":"accepted coverage"}`},
        {"seal_without_evidence", func(t *testing.T, h http.Handler) { lifecycleCreate(t,h,"seal-case") }, http.MethodPost, "/observations/seal-case/seal", `{"reviewer":"science"}`},
    }
    for _, tc := range cases { t.Run(tc.name, func(t *testing.T) {
        handler := lifecycleHandler(); tc.prepare(t, handler)
        response := lifecycleRequest(handler, tc.method, tc.path, tc.body)
        if response.Code < 400 { t.Fatalf("lifecycle rejection returned HTTP %d: %s", response.Code, response.Body.String()) }
    }) }
}
