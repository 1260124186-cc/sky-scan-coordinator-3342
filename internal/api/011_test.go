package api

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"

    "example.com/sky-scan-coordinator/internal/domain"
    "example.com/sky-scan-coordinator/internal/service"
    "example.com/sky-scan-coordinator/internal/store"
    "example.com/sky-scan-coordinator/internal/telemetry"
)

type batchEnvironment struct { handler http.Handler; repo *store.MemoryRepository }
func newBatchEnvironment() batchEnvironment { events:=telemetry.NewRecorder(512); repo:=store.NewMemoryRepository(events); return batchEnvironment{handler:NewServer(service.NewObservationService(repo,events),events),repo:repo} }
func batchRequest(t *testing.T, handler http.Handler, method,path string, body any) *httptest.ResponseRecorder { t.Helper(); var payload []byte; if body != nil { var err error; payload,err=json.Marshal(body); if err != nil { t.Fatal(err) } }; request:=httptest.NewRequest(method,path,bytes.NewReader(payload)); request.Header.Set("Content-Type","application/json"); response:=httptest.NewRecorder(); handler.ServeHTTP(response,request); return response }
func batchCreate(t *testing.T,h http.Handler,id string) { t.Helper(); r:=batchRequest(t,h,http.MethodPost,"/observations",map[string]any{"id":id,"target":"Vega","band":"S","operator":"tester","window_seconds":120}); if r.Code != http.StatusCreated { t.Fatalf("create=%d: %s",r.Code,r.Body.String()) } }
func batchActivate(t *testing.T,h http.Handler,id string) { t.Helper(); r:=batchRequest(t,h,http.MethodPost,"/observations/"+id+"/activate",nil); if r.Code != http.StatusOK { t.Fatalf("activate=%d: %s",r.Code,r.Body.String()) } }
func batchFrame(t *testing.T,h http.Handler,id string, sequence int) { t.Helper(); r:=batchRequest(t,h,http.MethodPost,"/observations/"+id+"/frames",map[string]any{"station":"north","sequence":sequence,"signal_to_noise":20,"tags":[]string{"science"}}); if r.Code != http.StatusOK { t.Fatalf("frame=%d: %s",r.Code,r.Body.String()) } }
func batchSeal(t *testing.T,h http.Handler,id string) { t.Helper(); for i:=1;i<=3;i++ { batchFrame(t,h,id,i) }; r:=batchRequest(t,h,http.MethodPost,"/observations/"+id+"/reviews",map[string]any{"reviewer":"science","accepted":true,"note":"accepted coverage"}); if r.Code != http.StatusOK { t.Fatalf("review=%d: %s",r.Code,r.Body.String()) }; r=batchRequest(t,h,http.MethodPost,"/observations/"+id+"/seal",map[string]any{"reviewer":"science"}); if r.Code != http.StatusOK { t.Fatalf("seal=%d: %s",r.Code,r.Body.String()) } }
var _ = domain.StatusDraft

func TestSuccessfulLifecycleActionsPreserveAuditHistory(t *testing.T) {
    t.Run("create",func(t *testing.T){ env:=newBatchEnvironment(); batchCreate(t,env.handler,"create-history"); if n:=len(env.repo.Events("create-history")); n==0 { t.Fatal("create erased its own audit event") } })
    t.Run("activate",func(t *testing.T){ env:=newBatchEnvironment(); batchCreate(t,env.handler,"activate-history"); batchActivate(t,env.handler,"activate-history"); if n:=len(env.repo.Events("activate-history")); n==0 { t.Fatal("activation erased audit history") } })
    t.Run("frame",func(t *testing.T){ env:=newBatchEnvironment(); batchCreate(t,env.handler,"frame-history"); batchActivate(t,env.handler,"frame-history"); batchFrame(t,env.handler,"frame-history",1); if n:=len(env.repo.Events("frame-history")); n==0 { t.Fatal("frame intake erased audit history") } })
    t.Run("review",func(t *testing.T){ env:=newBatchEnvironment(); batchCreate(t,env.handler,"review-history"); batchActivate(t,env.handler,"review-history"); r:=batchRequest(t,env.handler,http.MethodPost,"/observations/review-history/reviews",map[string]any{"reviewer":"science","accepted":true,"note":"accepted coverage"}); if r.Code != http.StatusOK { t.Fatal(r.Body.String()) }; if n:=len(env.repo.Events("review-history")); n==0 { t.Fatal("review erased audit history") } })
    t.Run("seal",func(t *testing.T){ env:=newBatchEnvironment(); batchCreate(t,env.handler,"seal-history"); batchActivate(t,env.handler,"seal-history"); batchSeal(t,env.handler,"seal-history"); if n:=len(env.repo.Events("seal-history")); n==0 { t.Fatal("seal erased audit history") } })
}
