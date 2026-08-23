package httpapi

import (
    "bytes"
    "context"
    "encoding/json"
    "example.com/wildlifeatlas/internal/catalog"
    "example.com/wildlifeatlas/internal/observability"
    "example.com/wildlifeatlas/internal/storage"
    "net/http"
    "net/http/httptest"
    "sync"
    "testing"
    "time"
)

func TestConcurrentCreatesNoRaceAndUniqueIDs(t *testing.T) {
    store := storage.NewMemoryStore()
    service := catalog.NewService(store)
    handler := NewServer(service, observability.NewLogger(), &observability.Metrics{}).Handler()
    const workers = 16
    ids := make(chan string, workers)
    var wg sync.WaitGroup
    for i := 0; i < workers; i++ { wg.Add(1); go func(i int) { defer wg.Done()
        body, _ := json.Marshal(map[string]any{"species":"Parus major","common_name":"大山雀","station":"cedar-ridge","observed_at":time.Now().UTC().Add(-time.Hour).Format(time.RFC3339),"count":i+1,"summary":"Concurrent field observation with evidence","evidence":[]string{"field-note"}})
        req := httptest.NewRequest(http.MethodPost, "/observations", bytes.NewReader(body)); rec := httptest.NewRecorder(); handler.ServeHTTP(rec, req)
        if rec.Code != http.StatusCreated { t.Errorf("worker %d status=%d body=%s", i, rec.Code, rec.Body.String()); return }
        var v struct{ ID string `json:"id"` }; _ = json.Unmarshal(rec.Body.Bytes(), &v); ids <- v.ID
    }(i) }
    wg.Wait(); close(ids)
    seen := map[string]bool{}; for id := range ids { if seen[id] { t.Fatalf("duplicate id %q", id) }; seen[id] = true }
    if len(seen) != workers { t.Fatalf("got %d ids", len(seen)) }
    if count, err := store.Count(context.Background()); err != nil || count != workers { t.Fatalf("stored=%d err=%v", count, err) }
}
