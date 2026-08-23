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
    "testing"
    "time"
)

func TestCancelledCreateDoesNotPersist(t *testing.T) {
    store := storage.NewMemoryStore()
    service := catalog.NewService(store)
    handler := NewServer(service, observability.NewLogger(), &observability.Metrics{}).Handler()
    body, _ := json.Marshal(map[string]any{"species":"Parus major","common_name":"大山雀","station":"cedar-ridge","observed_at":time.Now().UTC().Add(-time.Hour).Format(time.RFC3339),"count":2,"summary":"A cancelled observation request must not be stored","evidence":[]string{"field-note-1"}})
    ctx, cancel := context.WithCancel(context.Background()); cancel()
    req := httptest.NewRequest(http.MethodPost, "/observations", bytes.NewReader(body)).WithContext(ctx)
    rec := httptest.NewRecorder(); handler.ServeHTTP(rec, req)
    if got, _ := store.Count(context.Background()); got != 0 { t.Fatalf("cancelled request persisted %d observations", got) }
}
