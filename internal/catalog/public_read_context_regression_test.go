package catalog

import (
	"context"
	"example.com/wildlifeatlas/internal/domain"
	"example.com/wildlifeatlas/internal/storage"
	"testing"
	"time"
)

func TestPublicSearchKeepsCancellationAtRepositoryBoundary(t *testing.T) {
	store := storage.NewMemoryStore()
	now := time.Now().UTC()
	if err := store.Save(context.Background(), domain.Observation{ID: "published-002", Species: "Parus major", CommonName: "大山雀", Station: "cedar-ridge", ObservedAt: now.Add(-time.Hour), Count: 1, Summary: "Published record for cancellation regression", Evidence: []string{"field-note"}, Status: domain.StatusPublished, CreatedAt: now, UpdatedAt: now}); err != nil { t.Fatal(err) }
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := NewService(store).PublicSearch(ctx, domain.Filter{}); err == nil { t.Fatal("cancelled public search reached a successful repository read") }
}
