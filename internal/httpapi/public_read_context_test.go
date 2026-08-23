package httpapi

import (
	"context"
	"example.com/wildlifeatlas/internal/catalog"
	"example.com/wildlifeatlas/internal/domain"
	"example.com/wildlifeatlas/internal/observability"
	"example.com/wildlifeatlas/internal/storage"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCancelledContextStopsBothPublicReadEndpoints(t *testing.T) {
	store := storage.NewMemoryStore()
	now := time.Now().UTC()
	item := domain.Observation{ID: "published-001", Species: "Corvus corone", CommonName: "乌鸦", Station: "north-meadow", ObservedAt: now.Add(-time.Hour), Count: 2, Summary: "Published record used by public read checks", Evidence: []string{"field-note"}, Status: domain.StatusPublished, CreatedAt: now, UpdatedAt: now}
	if err := store.Save(context.Background(), item); err != nil { t.Fatal(err) }
	handler := NewServer(catalog.NewService(store), observability.NewLogger(), &observability.Metrics{}).Handler()
	for _, path := range []string{"/observations", "/collections/export"} {
		t.Run(path, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			req := httptest.NewRequest(http.MethodGet, path, nil).WithContext(ctx)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code == http.StatusOK { t.Fatalf("cancelled public read %s returned %d: %s", path, rec.Code, rec.Body.String()) }
		})
	}
}
