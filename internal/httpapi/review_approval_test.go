package httpapi

import (
    "bytes"
    "encoding/json"
    "example.com/wildlifeatlas/internal/catalog"
    "example.com/wildlifeatlas/internal/domain"
    "example.com/wildlifeatlas/internal/observability"
    "example.com/wildlifeatlas/internal/storage"
    "net/http"
    "net/http/httptest"
    "testing"
    "time"
)

func TestReviewApprovalPublishesObservation(t *testing.T) {
    service := catalog.NewService(storage.NewMemoryStore())
    handler := NewServer(service, observability.NewLogger(), &observability.Metrics{}).Handler()
    body := map[string]any{"species":"Parus major","common_name":"大山雀","station":"cedar-ridge","observed_at":time.Now().UTC().Add(-time.Hour).Format(time.RFC3339),"count":2,"summary":"A clear observation beside the cedar ridge","evidence":[]string{"field-note-1"}}
    raw, _ := json.Marshal(body)
    req := httptest.NewRequest(http.MethodPost, "/observations", bytes.NewReader(raw)); rec := httptest.NewRecorder(); handler.ServeHTTP(rec, req)
    if rec.Code != http.StatusCreated { t.Fatalf("create status=%d body=%s", rec.Code, rec.Body.String()) }
    var created domain.Observation; _ = json.Unmarshal(rec.Body.Bytes(), &created)
    req = httptest.NewRequest(http.MethodPost, "/observations/"+created.ID+"/submit", nil); rec = httptest.NewRecorder(); handler.ServeHTTP(rec, req)
    if rec.Code != http.StatusOK { t.Fatalf("submit status=%d body=%s", rec.Code, rec.Body.String()) }
    review, _ := json.Marshal(map[string]any{"decision":"approve","reviewer":"ranger"})
    req = httptest.NewRequest(http.MethodPost, "/observations/"+created.ID+"/review", bytes.NewReader(review)); rec = httptest.NewRecorder(); handler.ServeHTTP(rec, req)
    if rec.Code != http.StatusOK { t.Fatalf("review status=%d body=%s", rec.Code, rec.Body.String()) }
    req = httptest.NewRequest(http.MethodGet, "/observations/"+created.ID+"/export", nil); rec = httptest.NewRecorder(); handler.ServeHTTP(rec, req)
    if rec.Code != http.StatusOK { t.Fatalf("export status=%d body=%s", rec.Code, rec.Body.String()) }
    var got domain.Observation; _ = json.Unmarshal(rec.Body.Bytes(), &got)
    if got.Status != domain.StatusPublished { t.Fatalf("expected published status, got %q", got.Status) }
}
