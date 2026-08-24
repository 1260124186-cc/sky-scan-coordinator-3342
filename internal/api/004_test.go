package api

import (
    "bytes"
    "encoding/json"
    "example.com/sky-scan-coordinator/internal/service"
    "example.com/sky-scan-coordinator/internal/store"
    "example.com/sky-scan-coordinator/internal/telemetry"
    "fmt"
    "net/http"
    "net/http/httptest"
    "testing"
    "time"
)

type testEnvironment struct { handler http.Handler; repo *store.MemoryRepository }
func newTestEnvironment() testEnvironment { events:=telemetry.NewRecorder(512); repo:=store.NewMemoryRepository(events); svc:=service.NewObservationService(repo,events); return testEnvironment{handler:NewServer(svc,events),repo:repo} }
func jsonRequest(t *testing.T, handler http.Handler, method,path string, body any) *httptest.ResponseRecorder { t.Helper(); var payload []byte; if body!=nil { var err error; payload,err=json.Marshal(body); if err!=nil {t.Fatal(err)} }; request:=httptest.NewRequest(method,path,bytes.NewReader(payload)); request.Header.Set("Content-Type","application/json"); recorder:=httptest.NewRecorder(); handler.ServeHTTP(recorder,request); return recorder }
func createObservationForTest(t *testing.T, handler http.Handler,id string) { t.Helper(); response:=jsonRequest(t,handler,http.MethodPost,"/observations",map[string]any{"id":id,"target":"Vega","band":"S","operator":"tester","window_seconds":120}); if response.Code!=http.StatusCreated { t.Fatalf("create status=%d: %s",response.Code,response.Body.String()) } }
func addAuditHistory(repo *store.MemoryRepository,id string) { for index:=0; index<140; index++ { repo.RecordEvent("operator_note",id,fmt.Sprintf("note-%d",index),time.Now().UTC()) } }
func TestReadOnlyQueriesDoNotTrimAuditHistory(t *testing.T) {
    paths:=[]string{"/observations/history-session","/observations/history-session/report","/observations/history-session/analysis","/observations/history-session/window"}
    for _,path:=range paths { t.Run(path,func(t *testing.T) { env:=newTestEnvironment(); createObservationForTest(t,env.handler,"history-session"); addAuditHistory(env.repo,"history-session"); before:=len(env.repo.Events("history-session")); if before<140 { t.Fatalf("seeded only %d events",before) }; response:=jsonRequest(t,env.handler,http.MethodGet,path,nil); if response.Code!=http.StatusOK { t.Fatalf("query status=%d: %s",response.Code,response.Body.String()) }; if got:=len(env.repo.Events("history-session")); got!=before { t.Fatalf("read-only query trimmed history from %d to %d events",before,got) } }) }
}
