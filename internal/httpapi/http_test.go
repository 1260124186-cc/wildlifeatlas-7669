package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"example.com/wildlifeatlas/internal/catalog"
	"example.com/wildlifeatlas/internal/domain"
	"example.com/wildlifeatlas/internal/observability"
	"example.com/wildlifeatlas/internal/storage"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCreateAndHealth(t *testing.T) {
	service := catalog.NewService(storage.NewMemoryStore())
	handler := NewServer(service, observability.NewLogger(), &observability.Metrics{}).Handler()
	health := httptest.NewRecorder()
	handler.ServeHTTP(health, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if health.Code != 200 {
		t.Fatal(health.Code)
	}
	body := bytes.NewBufferString(`{"species":"Corvus corone","common_name":"乌鸦","station":"north-meadow","observed_at":"2026-08-20T08:30:00Z","count":3,"summary":"Three birds feeding near alder grove","evidence":["note"]}`)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/observations", body))
	if rec.Code != 201 {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["status"] != "draft" {
		t.Fatal(got)
	}
}
func TestContextCancellation(t *testing.T) {
	service := catalog.NewService(storage.NewMemoryStore())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := service.Search(ctx, domain.Filter{}); err == nil {
		t.Fatal("expected cancellation")
	}
}
