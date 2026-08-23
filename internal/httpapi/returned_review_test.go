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

func TestReturnedReviewStaysPrivate(t *testing.T) {
    handler := NewServer(catalog.NewService(storage.NewMemoryStore()), observability.NewLogger(), &observability.Metrics{}).Handler()
    body, _ := json.Marshal(map[string]any{"species":"Parus major","common_name":"大山雀","station":"cedar-ridge","observed_at":time.Now().UTC().Add(-time.Hour).Format(time.RFC3339),"count":1,"summary":"Return workflow keeps the observation private","evidence":[]string{"field-note"}})
    req := httptest.NewRequest(http.MethodPost, "/observations", bytes.NewReader(body)); rec := httptest.NewRecorder(); handler.ServeHTTP(rec, req)
    if rec.Code != http.StatusCreated { t.Fatalf("create status=%d body=%s", rec.Code, rec.Body.String()) }
    var created domain.Observation; _ = json.Unmarshal(rec.Body.Bytes(), &created)
    req = httptest.NewRequest(http.MethodPost, "/observations/"+created.ID+"/submit", nil); rec = httptest.NewRecorder(); handler.ServeHTTP(rec, req)
    if rec.Code != http.StatusOK { t.Fatalf("submit status=%d body=%s", rec.Code, rec.Body.String()) }
    review, _ := json.Marshal(map[string]any{"decision":"return","reviewer":"ranger","note":"Please add a clearer field note"})
    req = httptest.NewRequest(http.MethodPost, "/observations/"+created.ID+"/review", bytes.NewReader(review)); rec = httptest.NewRecorder(); handler.ServeHTTP(rec, req)
    if rec.Code != http.StatusOK { t.Fatalf("review status=%d body=%s", rec.Code, rec.Body.String()) }
    req = httptest.NewRequest(http.MethodGet, "/collections/export", nil); rec = httptest.NewRecorder(); handler.ServeHTTP(rec, req)
    if rec.Code != http.StatusOK { t.Fatalf("export status=%d body=%s", rec.Code, rec.Body.String()) }
    var result struct{ Total int `json:"total"` }; _ = json.Unmarshal(rec.Body.Bytes(), &result)
    if result.Total != 0 { t.Fatalf("returned observation leaked into public collection: %s", rec.Body.String()) }
}
