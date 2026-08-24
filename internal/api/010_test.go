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

func TestRejectedRequestsDoNotCreateAuditHistory(t *testing.T) {
    cases:=[]struct{name,method,path string; body any; id string}{
        {"invalid_create",http.MethodPost,"/observations",map[string]any{"id":"x","target":"","band":"S","operator":"","window_seconds":1},"x"},
        {"missing_activate",http.MethodPost,"/observations/missing/activate",nil,"missing"},
        {"missing_frame",http.MethodPost,"/observations/missing/frames",map[string]any{"station":"north","sequence":1,"signal_to_noise":20},"missing"},
        {"missing_review",http.MethodPost,"/observations/missing/reviews",map[string]any{"reviewer":"science","accepted":true,"note":"accepted coverage"},"missing"},
        {"missing_seal",http.MethodPost,"/observations/missing/seal",map[string]any{"reviewer":"science"},"missing"},
    }
    for _,tc:=range cases { t.Run(tc.name,func(t *testing.T) { env:=newBatchEnvironment(); r:=batchRequest(t,env.handler,tc.method,tc.path,tc.body); if r.Code < 400 { t.Fatalf("rejected request returned %d: %s",r.Code,r.Body.String()) }; if n:=len(env.repo.Events(tc.id)); n != 0 { t.Fatalf("rejected request left %d audit events",n) } }) }
}
