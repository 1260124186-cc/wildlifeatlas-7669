package httpapi

import (
    "bytes"
    "encoding/json"
    "example.com/wildlifeatlas/internal/catalog"
    "example.com/wildlifeatlas/internal/observability"
    "example.com/wildlifeatlas/internal/storage"
    "net/http"
    "net/http/httptest"
    "testing"
    "time"
)

func TestInvalidApprovalDoesNotPublishOrSucceed(t *testing.T) {
    service := catalog.NewService(storage.NewMemoryStore())
    handler := NewServer(service, observability.NewLogger(), &observability.Metrics{}).Handler()
    create := func(method, path, body string) *httptest.ResponseRecorder {
        rec := httptest.NewRecorder()
        req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
        handler.ServeHTTP(rec, req)
        return rec
    }
    observed := time.Now().UTC().Add(-time.Hour).Format(time.RFC3339)
    created := create(http.MethodPost, "/observations", `{"species":"Corvus corone","common_name":"乌鸦","station":"north-meadow","observed_at":"`+observed+`","count":2,"summary":"Approval validation must not publish this record","evidence":["field-note"]}`)
    if created.Code != http.StatusCreated { t.Fatalf("create status=%d body=%s", created.Code, created.Body.String()) }
    var item struct{ ID string `json:"id"` }
    if err := json.Unmarshal(created.Body.Bytes(), &item); err != nil { t.Fatal(err) }
    submitted := create(http.MethodPost, "/observations/"+item.ID+"/submit", "")
    if submitted.Code != http.StatusOK { t.Fatalf("submit status=%d body=%s", submitted.Code, submitted.Body.String()) }

    invalid := create(http.MethodPost, "/observations/"+item.ID+"/review", `{"decision":"approve"}`)
    if invalid.Code != http.StatusBadRequest { t.Fatalf("invalid approval status=%d body=%s", invalid.Code, invalid.Body.String()) }
    exported := create(http.MethodGet, "/observations/"+item.ID+"/export", "")
    if exported.Code == http.StatusOK { t.Fatalf("invalid approval leaked a published observation: %s", exported.Body.String()) }
}
