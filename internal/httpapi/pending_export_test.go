package httpapi

import (
 "bytes"; "encoding/json"; "example.com/wildlifeatlas/internal/catalog"; "example.com/wildlifeatlas/internal/observability"; "example.com/wildlifeatlas/internal/storage"; "net/http"; "net/http/httptest"; "testing"; "time"
)
func TestPendingObservationCannotBeExported(t *testing.T) {
 h:=NewServer(catalog.NewService(storage.NewMemoryStore()),observability.NewLogger(),&observability.Metrics{}).Handler(); b,_:=json.Marshal(map[string]any{"species":"Parus major","common_name":"大山雀","station":"cedar-ridge","observed_at":time.Now().UTC().Add(-time.Hour).Format(time.RFC3339),"count":2,"summary":"Pending records remain private until approved","evidence":[]string{"field-note"}}); rr:=httptest.NewRecorder(); h.ServeHTTP(rr,httptest.NewRequest(http.MethodPost,"/observations",bytes.NewReader(b))); var created map[string]any; _=json.Unmarshal(rr.Body.Bytes(),&created); id:=created["id"].(string); rr=httptest.NewRecorder(); h.ServeHTTP(rr,httptest.NewRequest(http.MethodPost,"/observations/"+id+"/submit",nil)); if rr.Code!=200 {t.Fatalf("submit=%d",rr.Code)}; rr=httptest.NewRecorder(); h.ServeHTTP(rr,httptest.NewRequest(http.MethodGet,"/observations/"+id+"/export",nil)); if rr.Code==200 {t.Fatalf("pending observation was exported: %s",rr.Body.String())}
}
